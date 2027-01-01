module gobench

go 1.27.5

require (
	github.com/hupe1980/vecgo v0.5.0
	github.com/sHyanorn/vecindex v0.12.1-0.20270101021405-e04b438fd0f4
	github.com/zvec-ai/zvec-go v0.0.0-00010101000000-000000000000
)

require (
	github.com/ebitengine/purego v0.10.1 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/time v0.16.0 // indirect
)

replace github.com/zvec-ai/zvec-go => ../src/zvec-go-src
