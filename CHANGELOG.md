# Changelog

All notable changes to this project are listed here, in the form of [Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions follow [Semantic Versioning](https://semver.org/). Each line names its commits.

## [Unreleased]

### Added

- `Config.Metric`: `L2` links and searches a graph by Euclidean distance, and each hit scores minus its squared distance, so the nearest row comes first; the zero value, `InnerProduct`, searches and saves as before (D029).
- `vec.L2Sq32(a, b)` and `vec.L2Sq32Rows(q, data, ids, out)`, the squared Euclidean distance in float32 summed in `Dot32`'s order, in Go and in AVX2 assembly with the same result to the bit (D029).
- `WriteAligned` saves an L2 graph as `vecindex-hnsw-4` and `Mutable.WriteTo` an L2 index as `vecindex-mutable-2`, each with the metric; `View` and `ReadMutable` read them back, refusing one whose header names another metric, and v0.9.0 and earlier refuse them. `WriteTo` returns an error for an L2 graph, since its pinned format has no room for the metric (D029).
- `bench/` takes euclidean datasets: `annbench fetch` knows sift-128-euclidean, `py/convert.py` keeps a euclidean file's rows as they are, the truth and the recall use the Euclidean distance in float64, hnswlib gets its space `l2`, and CI requires the recall on a synthetic euclidean set, `bench-results/ann/ci-recall-l2.tsv`; the streaming and cycle runs, which score by inner product, refuse a euclidean set (D029).
- `NewMutableFrom(idx, capacity, cfg)` makes a `Mutable` from a built index by copying its graph and rows, row i under label i, so that an index built on several goroutines takes inserts and deletes without an `Insert` per row: 0.07 to 0.13 s for 100,000 rows of 100 values, where the inserts took 53 to 70 s (D031).
- `Mutable.Grow(capacity)` gives an index more slots, keeping every slot and drawing each new slot's level as `NewMutable` draws it from the seed, so the grown index equals the one made with that capacity from the start that ran the same inserts, deletes and repairs, including a repair that an insert into the full index ran; searches and saves run while it copies (D032).
- `Mutable.Vector(label)` returns a copy of a live label's row and `Mutable.Labels()` the live labels in increasing order; a deleted or unknown label is an error, as in `Delete`.
- `Index.Dim`, `Index.Metric`, `Mutable.Dim` and `Mutable.Metric` return the row length a query must have and the metric, also of an index read back with `View` or `ReadMutable`, so a service can check a client's query before it searches, where a query of the wrong dimension panics.
- `TestViewRejects` views files in which a list links to its own node, repeats a link, holds more links than its capacity or links to a node not on its layer, which `Check` rejects, and `TestMutableCheckCatches` checks an index with a node's version left odd.
- `TestInsertLinksItsListsBeforeOthersLinkToIt` parks the inserts of a row of level 1 and of a row of level 2 or more on each layer above 0, once the nodes that link to the row on that layer have linked, and requires a search for the row, its label skipped, to return k hits at each park.
- `hnsw/readme_test.go` checks that each Go block of README.md has the code and output of its function in `hnsw/example_test.go`, so a README example that drifts fails the tests.
- The release workflow also runs by hand from GitHub's Actions page: on main it releases the version of CHANGELOG.md's newest section and makes the tag with the release page, once CI is green on that commit; on another branch it runs the same checks and publishes nothing (D033).
- `examples/service`, a program to copy that keeps string IDs and each document's customer beside a `Mutable`: it inserts, replaces and deletes documents, searches within one customer with `SearchFiltered`, saves by a temporary file, a sync and a rename, and logs each write before it confirms it, so that a restart replays the writes after the last save, with a CRC-32 on all it writes. Its tests kill it amid writes and find every confirmed document, start it twice, let a save and a write of the log fail, and change bytes of its files and find it refusing to start (D034).
- `TestInsertIntoFreedEntrySlot` requires an insert into a freed slot that becomes the entry point to select more than M neighbors on layer 0, which no test did (D021).

### Changed

- `Mutable.Insert` links its row while searches run and takes the write lock only for a row that becomes the entry point: it increments each node's version before and after changing the node's lists, and a search copies a list again until it reads the same even version around the copy. In six runs on an index that started with 100,000 rows of 128 values, a goroutine inserting without pause into the searched index left three searching goroutines 0.67 to 1.07 of their searches per second with no writer, where the write lock left them 0.29 to 0.35; with no writer the versions cost the searches 1.3 to 1.6% of their rate, and they take 4 bytes per slot. README says that searches wait for an insert only when its row becomes the entry point, for a delete while it marks its node and for a repair while it swaps its new lists in (D026; fa3104f, 0054f81, 37ef1d3).
- README shows `ExampleMutable`, which inserts four rows, deletes one and searches, where it only listed `Mutable`'s methods; the example moved into `hnsw/example_test.go`, so `hnsw/readme_test.go` fails when the README's block drifts from it.
- README lists `Mutable`'s functions and methods one a line, where one paragraph named 13 of them, and `hnsw/readme_test.go` fails when an exported method of `Mutable` has no line there.
- README's limits give the searches beside an `Insert`, the memory and growth of a `Mutable`, its labels and its file one item each, the searches first, where one item held them all with the searches last.
- README splits four long items one topic an item, with the same sentences: what `View` needs of a buffer and what it checks, the insert tests and `TestInsertLinksItsListsBeforeOthersLinkToIt`, the L2 tests, and the repair's limits, where the recall lost by deleting rows and inserting them again is an item of its own.
- README's section on what the tests pin is a list with an item per area, where it was one paragraph, and gives the cases that `TestInsertLinksItsListsBeforeOthersLinkToIt`, `TestViewRejects` and `TestMutableCheckCatches` add.
- CI's test job runs on macOS on arm64 and Windows on amd64 too, with the race tests, where it ran on Linux only, and gives them a timeout of 30 minutes, since macOS's took up to 595 s of go test's default 600; `.gitattributes` stores text files with LF line endings and checks them out with LF, on Windows too, so gofmt and the README test see the files as committed and an edit with CRLF line endings is stored with LF, all but `bench-results/ann/run-list.txt`, which keeps its CRLF. `TestReadMutableRejects` expects the error of a 32-bit int where a file's slots hold more values than one counts, so it passes with `GOARCH=386`.
- The module needs Go 1.26 or later, where it needed 1.27.3: go.mod's go line is 1.26.0 and its toolchain line go1.27.3, and CI tests with both (D005).
- `ReadMutable` allocates each array once when it reads an `*os.File` of a regular file or a `*bytes.Reader`, whose length shows that it holds the array; other readers, and counts beyond the file's end, grow the arrays as before. A file of 168 MB, 100,000 rows of 384 values, loads in 0.18 to 0.23 s with a peak of 179 MB, where it took 0.75 to 1.01 s and 435 to 441 MB (D025). A file cut anywhere in its arrays gives `io.ErrUnexpectedEOF`, where one cut at the end of a read gave `io.EOF`.
- README's first example and the `Mutable` example scale rows of different lengths and the query with `vec.Normalize`, without which their output changes, and the text beside the first says when to scale, when to leave rows as a model trained for the dot product gives them and when to use `L2`, where the examples had unit rows and did not mention it.
- README's `Mutable` example sets `Workers`, and the item on `Delete` says how long the one that starts a repair holds all writes with it unset and with 4.
- README says that writes after the last save are lost in a crash unless the caller logs them, and points to `examples/service`; `save` is no longer printed there and stays in `hnsw/example_test.go`.

### Fixed

- The package comment of `hnsw` and the comments of `Index.SearchFiltered` and `Mutable.SearchFiltered` hold for both metrics, where they said that the graph is searched by inner product. `Index.SearchFunc`'s comment gives the distance with which it returns what `Search` returns for each metric, `-vec.Dot32` for `InnerProduct` and `vec.L2Sq32` for `L2`, where it gave `-vec.Dot32` for both; `TestSearchFuncEqualsSearchByMetric` checks the two.
- README's install line is `go get github.com/sHyanorn/vecindex/hnsw@latest`: `go get github.com/sHyanorn/vecindex` added the module to a new module's go.mod but not the go.sum entry of `golang.org/x/sys`, so the build failed.
- Deleting rows and inserting them again lost recall with repairs: 20 rounds of 5% on 20,000 synthetic rows ended at 0.8626 at ef 40 against 0.8799 after the inserts, and 60 rounds at 0.8354. A repair fills a list up to the length it had, where a list filled up to its capacity made the next insert that linked to the node select the list again and drop links, and an insert into a freed slot selects up to 2M neighbors on layer 0, where with M the graph lost links each round. After 20 rounds recall is now 0.9196, within 0.006 of the rows inserted once at the same count of distances on two seeds, a search at ef 40 computes 19% more distances, and on 50,000 rows the inserts of the rounds ran 4% to 17% slower and the deletes with their repairs 12% to 30% slower; Deleting rows without inserting them again now leaves fewer links after a repair: after 2,000 of 20,000 rows are deleted recall at ef 40 is 0.8819 where it was 0.9070, and 0.013 to 0.033 higher than before at the same count of distances. `TestCycle` bounds the 5% cycle's loss at 0.005, where it allowed 0.025, and requires the cycles to end at least 0.038 and 0.03 above the build, which fails with either change undone (D021).

## [0.9.0] - 2026-12-19

### Upgrading from v0.8.0

- `Build`, `Mutable.Insert` and `ReadMutable` return an error for a row with a NaN or infinite value, where v0.8.0's `Build` and `Insert` accepted it. Files saved by v0.8.0 over such rows still load with `Read` and `View`, and searches that reach those rows score NaN or infinite, as before.
- No other change of behaviour besides the repair fix below: the API only gains `Mutable.WriteTo`, `ReadMutable` and `vec.Normalize`, and searches and the files of `WriteTo` and `WriteAligned` are as in v0.8.0.

### Added

- `Mutable.WriteTo` and `ReadMutable` save a `Mutable` with its rows and every slot's state under a CRC-32, and load it back (D025; 7b8d846).
- Fuzz targets for `Read`, `View` and `ReadMutable`, which `go test` runs on their seed files; README's example saves with `WriteAligned` and loads with `View`, which checks the rows (ccdf77e).
- README shows how to replace a saved file: write a temporary file in the same directory, sync it, close it and rename it over the old one (`ExampleMutable_WriteTo`; fe51c87).
- `vec.Normalize(rows, dim)` scales rows to unit length in place, each divided by its norm in float64, so that the inner product of two rows is their cosine; a zero row is an error that names it and leaves every row unchanged (D028; 0f02d56).

### Changed

- A repair computes its new lists while searches and saves run, writes them into copies of the graph's link arrays, and holds the write lock, which searches and saves wait for, only to swap the copies in: in ten repairs at the share 0.1 on 100,000 rows of 100 values at M 16 it held the lock under 1 µs and allocated 13.4 MiB. With two goroutines searching, the longest search during a repair took 24 to 52 ms while the lists were still written under the lock (3ea0815), and 32 to 84 ms with the swap on a machine under a heavier load from other work, where before it waited for the whole repair, 1.5 to 2.6 s. The repair shares the CPU with the searches and took 2.6 to 4.6 s beside them, and inserts and deletes wait for all of it (D026; 3ea0815, acd99ab, 2f7ffeb).
- `Build`, `Mutable.Insert` and `ReadMutable` return an error for a row with a NaN or infinite value, naming the row (for `Insert`, its label), the dimension and the value; `Read` and `View` still accept such rows (D027; 88f30b9, 0c27aa0).
- `WriteTo`, `WriteAligned` and `Mutable.WriteTo` encode their arrays a chunk at a time, into the same bytes: a `Mutable` of 100,000 rows of 100 values at M 16 allocates 51.7 MiB to save its 54.7 MB file, the copy it takes under the read lock, where it allocated 103.6 MiB, and an `Index` no longer copies its graph to save it (ba76640).

### Fixed

- A repair wrote a node twice into a list when a distance was NaN, from a row with a NaN or infinite value or from finite rows whose inner product overflows float32, so `Check` failed and `ReadMutable` refused the saved file; it compares its candidates by node (D027; 88f30b9).
