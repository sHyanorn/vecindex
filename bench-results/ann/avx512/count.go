//go:build count

package main

import "x/lib/hnsw"

func init() { distances, counting = func() int { return int(hnsw.Distances.Load()) }, true }
