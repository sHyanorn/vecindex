module pair

go 1.26.0

toolchain go1.27.3

require (
	x/a v0.0.0
	x/b v0.0.0
)

require golang.org/x/sys v0.48.0 // indirect

replace x/a => ./a

replace x/b => ./b
