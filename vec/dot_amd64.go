package vec

import "golang.org/x/sys/cpu"

var useAVX2 = cpu.X86.HasAVX2 && cpu.X86.HasFMA

// useAVX512 says that the CPU has the instructions of avx512_amd64.s, F, BW
// and VL, and the operating system saves their registers, which cpu reads
// with XGETBV. No kernel needs VBMI2. It came with Intel's Ice Lake and AMD's
// Zen 4 and keeps out Skylake and Cascade Lake, whose clock falls on 512 bits,
// and on which nobody has measured these kernels. GODEBUG=cpu.avx512f=off
// turns AVX-512 off, and cpu.avx2=off this and AVX2 (D045).
var useAVX512 = useAVX2 && cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL && cpu.X86.HasAVX512VBMI2

// dotAVX2 is dotGo in AVX2 and FMA; len(b) == len(a).
//
//go:noescape
func dotAVX2(a, b []float32) float64

// dot32AVX2 is dot32Go in AVX; len(b) == len(a).
//
//go:noescape
func dot32AVX2(a, b []float32) float32

// dot32RowsAVX2 is dot32RowsGo in AVX, with each row prefetched before it is
// needed; Dot32Rows has checked its arguments.
//
//go:noescape
func dot32RowsAVX2(q, data []float32, ids []int32, out []float32, ahead int)

// dotInt8AVX2 is dotInt8Go in AVX2; len(v) == len(c).
//
//go:noescape
func dotInt8AVX2(c []int8, v []int16) int32

// dotBytesAVX2 is dotBytesGo in AVX2; len(b) == len(a).
//
//go:noescape
func dotBytesAVX2(a, b []int8) int32

// dotBytesRowsAVX2 is dotBytesRowsGo in AVX2, with each row prefetched before
// it is needed; DotBytesRows has checked its arguments.
//
//go:noescape
func dotBytesRowsAVX2(q, data []int8, ids, out []int32, ahead int)

// l2Sq32AVX2 is l2Sq32Go in AVX; len(b) == len(a).
//
//go:noescape
func l2Sq32AVX2(a, b []float32) float32

// l2Sq32RowsAVX2 is l2Sq32RowsGo in AVX, with each row prefetched before it
// is needed; L2Sq32Rows has checked its arguments.
//
//go:noescape
func l2Sq32RowsAVX2(q, data []float32, ids []int32, out []float32, ahead int)

// The kernels of avx512_amd64.s return what those above do, to the bit.

//go:noescape
func dot32AVX512(a, b []float32) float32

//go:noescape
func dot32RowsAVX512(q, data []float32, ids []int32, out []float32, ahead int)

//go:noescape
func dotInt8AVX512(c []int8, v []int16) int32

//go:noescape
func l2Sq32AVX512(a, b []float32) float32

//go:noescape
func l2Sq32RowsAVX512(q, data []float32, ids []int32, out []float32, ahead int)
