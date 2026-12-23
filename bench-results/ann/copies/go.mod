module copies

go 1.26.0

toolchain go1.27.3

require (
	golang.org/x/sys v0.48.0
	x/after v0.0.0
	x/before v0.0.0
)

replace (
	x/after => ./after
	x/before => ./before
)
