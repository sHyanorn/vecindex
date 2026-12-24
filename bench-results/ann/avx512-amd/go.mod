// Keeps duel, far and four out of the main module: setup.sh copies this file
// and them to a folder of its own and makes the package amd/lib there.
module amd

go 1.26.0

toolchain go1.27.3

require golang.org/x/sys v0.48.0
