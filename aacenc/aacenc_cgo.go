//go:build !ignore

// Package aacenc provides AAC encoder functionality.
// This file contains platform-specific CGO configurations to ensure
// proper compilation and execution across different architectures.
//
// 32-bit ARM (linux,arm / linux,armv7hf) is built in plain C, with no
// assembly objects linked. History:
//   - v0.0.1 built with -DARMV7Neon -mfpu=neon and linked the NEON objects;
//     that crashed on ARMv7HF SoCs such as Axis Artpec-7.
//   - v0.0.2 dropped -DARMV7Neon/-mfpu=neon but still linked the NEON
//     objects (PrePostMDCT_v7.o, R4R8First_v7.o, Radix4FFT_v7.o, ...).
//     aac_rom.c then builds its tables in the ARMV5E (non-NEON) layout while
//     the NEON assembly reads them in the ARMV7Neon layout, so the FFT/MDCT
//     is wrong and every encoded frame is full-scale white noise (ET-411).
//
// Using the same flags as other platforms keeps the C tables and the C
// transform consistent. The .o/.s files are left in the tree unused.
package aacenc

/*
#cgo linux,arm CFLAGS: -std=gnu99 -Iexternal/aacenc/include -DUSE_DEFAULT_MEM -Wall
#cgo linux,armv7hf CFLAGS: -std=gnu99 -Iexternal/aacenc/include -DUSE_DEFAULT_MEM -Wall
#cgo linux,!arm CFLAGS: -std=gnu99 -Iexternal/aacenc/include -DUSE_DEFAULT_MEM -Wall
#cgo darwin CFLAGS: -std=gnu99 -Iexternal/aacenc/include -DUSE_DEFAULT_MEM -Wall
#include "external/aacenc/src/cmnMemory.c"
#include "external/aacenc/src/basicop2.c"
#include "external/aacenc/src/oper_32b.c"
#include "external/aacenc/src/aac_rom.c"
#include "external/aacenc/src/aacenc.c"
#include "external/aacenc/src/aacenc_core.c"
#include "external/aacenc/src/adj_thr.c"
#include "external/aacenc/src/band_nrg.c"
#include "external/aacenc/src/bit_cnt.c"
#include "external/aacenc/src/bitbuffer.c"
#include "external/aacenc/src/bitenc.c"
#include "external/aacenc/src/block_switch.c"
#include "external/aacenc/src/channel_map.c"
#include "external/aacenc/src/dyn_bits.c"
#include "external/aacenc/src/grp_data.c"
#include "external/aacenc/src/interface.c"
#include "external/aacenc/src/line_pe.c"
#include "external/aacenc/src/memalign.c"
#include "external/aacenc/src/ms_stereo.c"
#include "external/aacenc/src/pre_echo_control.c"
#include "external/aacenc/src/psy_configuration.c"
#include "external/aacenc/src/psy_main.c"
#include "external/aacenc/src/qc_main.c"
#include "external/aacenc/src/quantize.c"
#include "external/aacenc/src/sf_estim.c"
#include "external/aacenc/src/spreading.c"
#include "external/aacenc/src/stat_bits.c"
#include "external/aacenc/src/tns.c"
#include "external/aacenc/src/transform.c"
*/
import "C"
