package vec

import "golang.org/x/sys/cpu"

// useNEON is true on every arm64 CPU. GODEBUG=cpu.asimd=off turns the kernels
// of neon_arm64.s off (D062).
var useNEON = cpu.ARM64.HasASIMD

// l2Sq32NEON is l2Sq32Go in NEON; len(b) == len(a).
//
//go:noescape
func l2Sq32NEON(a, b []float32) float32

// l2Sq32RowsNEON is l2Sq32RowsGo in NEON, with each row prefetched before it
// is needed; L2Sq32Rows has checked its arguments.
//
//go:noescape
func l2Sq32RowsNEON(q, data []float32, ids []int32, out []float32, ahead int)
