package vec

import "golang.org/x/sys/cpu"

var useAVX2 = cpu.X86.HasAVX2 && cpu.X86.HasFMA

// dotAVX2 is dotGo in AVX2 and FMA; len(b) == len(a).
//
//go:noescape
func dotAVX2(a, b []float32) float64

// dot32AVX2 is dot32Go in AVX; len(b) == len(a).
//
//go:noescape
func dot32AVX2(a, b []float32) float32

// dot32RowsAVX2 is dot32RowsGo in AVX, with each row prefetched while the
// one before it is computed; Dot32Rows has checked its arguments.
//
//go:noescape
func dot32RowsAVX2(q, data []float32, ids []int32, out []float32)

// dotInt8AVX2 is dotInt8Go in AVX2; len(v) == len(c).
//
//go:noescape
func dotInt8AVX2(c []int8, v []int16) int32

// l2Sq32AVX2 is l2Sq32Go in AVX; len(b) == len(a).
//
//go:noescape
func l2Sq32AVX2(a, b []float32) float32

// l2Sq32RowsAVX2 is l2Sq32RowsGo in AVX, with each row prefetched while the
// one before it is computed; L2Sq32Rows has checked its arguments.
//
//go:noescape
func l2Sq32RowsAVX2(q, data []float32, ids []int32, out []float32)
