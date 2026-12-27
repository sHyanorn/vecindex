//go:build !amd64

package codes

var useAVX2, useVNNI = false, false

func dotAVX2(a, b []int8) int32                               { panic("codes: no AVX2") }
func dotVNNI(a, b []int8) int32                               { panic("codes: no VNNI") }
func dotRowsAVX2(q, rows []int8, ids, out []int32, ahead int) { panic("codes: no AVX2") }
func dotRowsVNNI(q, rows []int8, ids, out []int32, ahead int) { panic("codes: no VNNI") }
