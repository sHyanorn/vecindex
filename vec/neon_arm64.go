package vec

import "golang.org/x/sys/cpu"

// useNEON is true on every arm64 CPU. GODEBUG=cpu.asimd=off turns the kernels
// of neon_arm64.s off (D062).
var useNEON = cpu.ARM64.HasASIMD

// dotNEON is dotGo in NEON; len(b) == len(a).
//
//go:noescape
func dotNEON(a, b []float32) float64

// dot32NEON is dot32Go in NEON; len(b) == len(a).
//
//go:noescape
func dot32NEON(a, b []float32) float32

// dot32RowsNEON is dot32RowsGo in NEON, with each row prefetched before it is
// needed; Dot32Rows has checked its arguments.
//
//go:noescape
func dot32RowsNEON(q, data []float32, ids []int32, out []float32, ahead int)

// dotInt8NEON is dotInt8Go in NEON; len(v) == len(c).
//
//go:noescape
func dotInt8NEON(c []int8, v []int16) int32

// dotBytesNEON is dotBytesGo in NEON; len(b) == len(a).
//
//go:noescape
func dotBytesNEON(a, b []int8) int32

// dotBytesRowsNEON is dotBytesRowsGo in NEON, with each row prefetched before
// it is needed; DotBytesRows has checked its arguments.
//
//go:noescape
func dotBytesRowsNEON(q, data []int8, ids, out []int32, ahead int)

// l2Sq32NEON is l2Sq32Go in NEON; len(b) == len(a).
//
//go:noescape
func l2Sq32NEON(a, b []float32) float32

// l2Sq32RowsNEON is l2Sq32RowsGo in NEON, with each row prefetched before it
// is needed; L2Sq32Rows has checked its arguments.
//
//go:noescape
func l2Sq32RowsNEON(q, data []float32, ids []int32, out []float32, ahead int)
