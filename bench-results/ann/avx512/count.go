//go:build count

package main

import "x/lib/hnsw"

func init() { distances = func() int { return hnsw.Distances } }
