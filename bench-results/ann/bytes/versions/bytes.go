//go:build bytes

package main

import "github.com/sHyanorn/vecindex/store"

func writeBytes(dir string) {
	cfg := config
	cfg.Bytes = true
	write(dir, "bytes", cfg, store.OpenBytes)
}
