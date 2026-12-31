package codes

import "golang.org/x/sys/cpu"

// They are variables for the tests and the benchmarks, which run each kernel.
var (
	useAVX2 = cpu.X86.HasAVX2
	useVNNI = useAVX2 && cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL && cpu.X86.HasAVX512VNNI
)

//go:noescape
func dotAVX2(a, b []int8) int32

//go:noescape
func dotVNNI(a, b []int8) int32

//go:noescape
func dotRowsAVX2(q, rows []int8, ids, out []int32, ahead int)

//go:noescape
func dotRowsVNNI(q, rows []int8, ids, out []int32, ahead int)
