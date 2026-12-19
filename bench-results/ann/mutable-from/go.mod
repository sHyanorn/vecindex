module mfrommeasure

go 1.27.3

require (
	github.com/sHyanorn/vecindex v0.0.0
	github.com/sHyanorn/vecindex/bench v0.0.0
)

require (
	github.com/chewxy/math32 v1.10.1 // indirect
	github.com/coder/hnsw v0.6.2-0.20260622133054-36cab6028fed // indirect
	github.com/google/renameio v1.0.1 // indirect
	github.com/viterin/partial v1.1.0 // indirect
	github.com/viterin/vek v0.4.2 // indirect
	golang.org/x/exp v0.0.0-20240506185415-9bf2ced13842 // indirect
	golang.org/x/sys v0.48.0 // indirect
)

replace github.com/sHyanorn/vecindex => ../../..

replace github.com/sHyanorn/vecindex/bench => ../../../bench
