//go:build !amd64

package vec

const useAVX2 = false

func dotAVX2(a, b []float32) float64 { return dotGo(a, b) }

func dot32AVX2(a, b []float32) float32 { return dot32Go(a, b) }

func dotInt8AVX2(c []int8, v []int16) int32 { return dotInt8Go(c, v) }
