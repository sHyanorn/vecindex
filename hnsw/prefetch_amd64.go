package hnsw

// prefetch asks the CPU to load every cache line of s into its caches and
// returns without waiting for them (D017).
//
//go:noescape
func prefetch(s []int32)
