module avx512

go 1.26.0

toolchain go1.27.3

require (
	golang.org/x/sys v0.48.0 // indirect
	x/lib v0.0.0
)

replace x/lib => ./lib
