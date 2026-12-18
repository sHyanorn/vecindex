# Changelog

All notable changes to this project are listed here, in the form of [Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions follow [Semantic Versioning](https://semver.org/). Each line names its commits.

## [Unreleased]

### Added

- `Mutable.WriteTo` and `ReadMutable` save a `Mutable` with its rows and every slot's state under a CRC-32, and load it back (D025; 7b8d846).
- Fuzz targets for `Read`, `View` and `ReadMutable`, which `go test` runs on their seed files; README's example saves with `WriteAligned` and loads with `View`, which checks the rows (ccdf77e).
- README shows how to replace a saved file: write a temporary file in the same directory, sync it, close it and rename it over the old one (`ExampleMutable_WriteTo`).

### Changed

- A repair computes its new lists while searches and saves run, and holds them only while it writes the lists: beside a repair of 100,000 rows that took 2.6 to 4.6 s, no search took more than 52 ms, where before a search waited for the whole repair (D026; 3ea0815).
- `Build`, `Read`, `View`, `Mutable.Insert` and `ReadMutable` return an error for a row with a NaN or infinite value, naming the row, the dimension and the value (D027; 88f30b9).
- `WriteTo`, `WriteAligned` and `Mutable.WriteTo` encode their arrays a chunk at a time, into the same bytes: a `Mutable` of 100,000 rows of 100 values at M 16 allocates 51.7 MiB to save its 54.7 MB file, the copy it takes under the read lock, where it allocated 103.6 MiB, and an `Index` no longer copies its graph to save it (ba76640).

### Fixed

- A repair wrote a node twice into a list when a distance was NaN, from a NaN row or from finite rows whose inner product overflows float32, and `ReadMutable` then refused the saved file; it compares its candidates by node (D027; 88f30b9).
