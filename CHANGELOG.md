# Changelog

All notable changes to this project are listed here, in the form of [Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions follow [Semantic Versioning](https://semver.org/). Each line names its commits.

## [Unreleased]

### Added

- `vec.Normalize(rows, dim)` scales rows to unit length in place, each divided by its norm in float64, so that the inner product of two rows is their cosine; a zero row is an error that names it and leaves every row unchanged (D028).

### Changed

- A repair writes its new lists into copies of the graph's link arrays and holds the write lock, which searches and saves wait for, only to swap the copies in: in ten repairs at the share 0.1 on 100,000 rows of 100 values at M 16 it held the lock under 1 µs, where writing the lists under it took 6 to 37 ms, and it allocated 13.4 MiB, where it allocated 78.9 MiB (D026; 2f7ffeb).

## [0.9.0] - 2026-12-18

### Upgrading from v0.8.0

- `Build`, `Mutable.Insert` and `ReadMutable` return an error for a row with a NaN or infinite value, where v0.8.0's `Build` and `Insert` accepted it. Files saved by v0.8.0 over such rows still load with `Read` and `View`, and searches that reach those rows score NaN or infinite, as before.
- No other change of behaviour besides the repair fix below: the API only gains `Mutable.WriteTo` and `ReadMutable`, and searches and the files of `WriteTo` and `WriteAligned` are as in v0.8.0.

### Added

- `Mutable.WriteTo` and `ReadMutable` save a `Mutable` with its rows and every slot's state under a CRC-32, and load it back (D025; 7b8d846).
- Fuzz targets for `Read`, `View` and `ReadMutable`, which `go test` runs on their seed files; README's example saves with `WriteAligned` and loads with `View`, which checks the rows (ccdf77e).
- README shows how to replace a saved file: write a temporary file in the same directory, sync it, close it and rename it over the old one (`ExampleMutable_WriteTo`; fe51c87).

### Changed

- A repair computes its new lists while searches and saves run, and holds them only while it writes the lists: in ten repairs at the share 0.1 on 100,000 rows of 100 values at M 16, with two goroutines searching, the longest search took 24 to 52 ms, where before it waited for the whole repair, 1.5 to 2.6 s. The repair shares the CPU with the searches and took 2.6 to 4.6 s beside them, and inserts and deletes wait for all of it (D026; 3ea0815, acd99ab).
- `Build`, `Mutable.Insert` and `ReadMutable` return an error for a row with a NaN or infinite value, naming the row (for `Insert`, its label), the dimension and the value; `Read` and `View` still accept such rows (D027; 88f30b9, 0c27aa0).
- `WriteTo`, `WriteAligned` and `Mutable.WriteTo` encode their arrays a chunk at a time, into the same bytes: a `Mutable` of 100,000 rows of 100 values at M 16 allocates 51.7 MiB to save its 54.7 MB file, the copy it takes under the read lock, where it allocated 103.6 MiB, and an `Index` no longer copies its graph to save it (ba76640).

### Fixed

- A repair wrote a node twice into a list when a distance was NaN, from a row with a NaN or infinite value or from finite rows whose inner product overflows float32, so `Check` failed and `ReadMutable` refused the saved file; it compares its candidates by node (D027; 88f30b9).
