package hnsw

import "math"

// filterLimit returns the most allowed nodes that a filtered search scores
// one by one, in a graph of n nodes with m links per node above layer 0
// searched with a layer-0 result list of ef: sqrt(n·ef·m), rounded down
// (D024). A search that skips the nodes not allowed computes about n·G/a
// inner products for a allowed nodes, G growing with ef and m, and a scan
// computes a; on D024's synthetic rows they meet between 0.67 and 1.22
// times this limit.
func filterLimit(n, ef, m int) int {
	return int(math.Sqrt(float64(n) * float64(ef) * float64(m)))
}
