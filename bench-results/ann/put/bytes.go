//go:build bytes

package main

import "github.com/sHyanorn/vecindex/store"

func init() { openBytes = store.OpenBytes }
