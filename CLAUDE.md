# CLAUDE.md

This repository is a Go module of three packages: `store`, documents kept on disk, `hnsw`, an HNSW graph over float32 vectors, which it searches, and `vec`, the vector kernels both run on. Other projects import it at pinned versions, so its results matter to the bit.

## Read before starting

1. `docs/DECISIONS.md`: decisions already made; do not overturn them on your own. To change one, explain why and get approval first
2. `README.md` and `docs/REFERENCE.md`: what the module does and guarantees

## Working practices

- Write a plan before starting a change
- Commit messages in English following Conventional Commits, with a short subject and at most a brief body
- Append new technical decisions to DECISIONS.md
- Everything committed (code, comments, docs, commit messages) is in English and concise: say what changed and why, not the step-by-step process

## Common commands

```bash
go test -race ./...                            # all tests
GODEBUG=cpu.avx2=off go test ./...             # vec's Go kernels in place of the amd64 assembly
go test -run '^$' -bench . -benchmem ./vec     # benchmarks
go test -fuzz=FuzzDot32 -fuzztime=30s ./vec    # a kernel against its definition
test -z "$(gofmt -l .)" && go vet ./...
```

The ANN benchmark is the nested module `bench/` (D012); `go test ./...` at the root skips it. In `bench/`, on Linux (coder/hnsw does not build on Windows):

```bash
go test ./... && go vet ./...                           # its tests
go run ./cmd/annbench ci -out ../bench-results/ann/ci-recall.tsv   # what CI compares
go run ./cmd/annbench ci -space euclidean -out ../bench-results/ann/ci-recall-l2.tsv   # and for L2
go run ./cmd/annbench                                   # the commands: synth, truth, check, build, search, report, fetch, machine
ANNBENCH=<annbench binary> OMP_NUM_THREADS=1 python -m pytest -q py   # the Python runner, in the env of py/conda-lock.txt
```

## Hard rules

- The float32 search and the file format stay bit for bit as in v0.1.0; new behavior is added beside the existing functions and formats. This holds the hits and the files; before 1.0 a signature may change with a decision of its own (D087)
- The hash tests in `hnsw/hash_test.go` are never updated to make a change pass
- A kernel in assembly equals its Go code to the bit, and its tests compare both with the definition written out element by element
- In Go code that must match assembly to the bit, a product that is not exact is converted explicitly, so that the compiler cannot fuse it with an addition (D004)
- Performance changes carry before and after benchmarks in `bench-results/`, with the machine they ran on
