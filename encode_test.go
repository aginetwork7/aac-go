//go:build !ignore

package aac_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/gen2brain/aac-go"
	"github.com/youpy/go-wav"
)

func TestEncode(t *testing.T) {
	file, err := os.Open(filepath.Join("testdata", "test.wav"))
	if err != nil {
		t.Fatal(err)
	}

	wr := wav.NewReader(file)
	f, err := wr.Format()
	if err != nil {
		t.Fatal(err)
	}

	buf := bytes.NewBuffer(make([]byte, 0))

	opts := &aac.Options{}
	opts.SampleRate = int(f.SampleRate)
	opts.NumChannels = int(f.NumChannels)

	enc, err := aac.NewEncoderV2(opts)
	if err != nil {
		t.Fatal(err)
	}

	data, err := enc.EncodeOneFrame(buf.Bytes())
	if err != nil {
		t.Error(err)
	}
	for _, frame := range data {
		buf.Write(frame)
	}

	err = enc.Close()
	if err != nil {
		t.Error(err)
	}

	err = os.WriteFile(filepath.Join(os.TempDir(), "test.aac"), buf.Bytes(), 0640)
	if err != nil {
		t.Error(err)
	}
}

// TestEncodeSineADTS encodes 1 s of an 8 kHz mono sine in 20 ms chunks (the
// G.711 -> AAC path) and checks the ADTS framing, the output bit rate and a
// golden hash of the encoded stream.
func TestEncodeSineADTS(t *testing.T) {
	const (
		sampleRate = 8000
		bitRate    = 48000
		chunk      = 160 // 20 ms
	)

	enc, err := aac.NewEncoderV2(&aac.Options{SampleRate: sampleRate, NumChannels: 1, BitRate: bitRate})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := enc.Close(); err != nil {
			t.Error(err)
		}
	}()

	pcm := make([]byte, 2*sampleRate)
	for i := 0; i < sampleRate; i++ {
		v := int16(8000 * math.Sin(2*math.Pi*440*float64(i)/sampleRate))
		binary.LittleEndian.PutUint16(pcm[2*i:], uint16(v))
	}

	var frames [][]byte
	for off := 0; off < len(pcm); off += 2 * chunk {
		out, err := enc.EncodeOneFrame(pcm[off : off+2*chunk])
		if err != nil {
			t.Fatal(err)
		}
		frames = append(frames, out...)
	}

	if want := sampleRate / 1024; len(frames) != want {
		t.Fatalf("got %d frames, want %d", len(frames), want)
	}

	total := 0
	for i, f := range frames {
		if len(f) < 7 || f[0] != 0xFF || f[1]&0xF0 != 0xF0 {
			t.Fatalf("frame %d: missing ADTS sync word", i)
		}
		if sfi := (f[2] >> 2) & 0x0F; sfi != 11 { // 11 = 8000 Hz
			t.Fatalf("frame %d: sampling_frequency_index = %d, want 11", i, sfi)
		}
		if ch := (f[2]&0x01)<<2 | f[3]>>6; ch != 1 {
			t.Fatalf("frame %d: channel_configuration = %d, want 1", i, ch)
		}
		if n := int(f[3]&0x03)<<11 | int(f[4])<<3 | int(f[5])>>5; n != len(f) {
			t.Fatalf("frame %d: ADTS frame_length = %d, buffer length = %d", i, n, len(f))
		}
		total += len(f)
	}

	// The encoder pads to a constant bit rate (exactly 48000 bps for this
	// input). This is only a loose sanity check; the hash below pins the
	// exact output.
	got := float64(total*8) * sampleRate / float64(len(frames)*1024)
	if got < 0.5*bitRate || got > 1.1*bitRate {
		t.Fatalf("output bit rate %.0f bps, want about %d", got, bitRate)
	}

	// The encoder is fixed-point, so its output is bit-exact across
	// platforms (checked on darwin/arm64 and linux amd64, arm64, armv7).
	// v0.0.2/v0.0.3 on 32-bit ARM produced noise here (ET-411).
	h := sha256.New()
	for _, f := range frames {
		h.Write(f)
	}
	const want = "b579acc4eaced97477a96b6b4a49ae9c8a3f76373b9c65f8dea0594485b31369"
	if sum := fmt.Sprintf("%x", h.Sum(nil)); sum != want {
		t.Fatalf("encoded stream sha256 = %s, want %s", sum, want)
	}
}
