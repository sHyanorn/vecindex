# Changelog

All notable changes to this project are listed here, in the form of [Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions follow [Semantic Versioning](https://semver.org/). Each line names its commits.

## [0.10.0] - 2026-12-23

Changes since 0.9.0. The graph that `Build` makes on one goroutine over rows that all differ, its files and its hits are those of 0.9.0 to the bit. Both versions read each other's files. If 0.9.0 has changed a `Mutable` of this version, call `Repair` after you open it here again.

**Who must build again:** an index that 0.9.0 or earlier built keeps its graph. If one of its rows occurs more than `M` times (templates, empty texts, rows loaded twice), searches can miss other rows by far. Build an `Index` again with `Build`, and call `Repair` on a `Mutable`, which inserts all its rows again: 19 s for 50,000 rows of 384 values. If you do not know your rows, `Unreachable`, or `Reachable` for an `Index`, tells the worst cases, rows that occur more than `2M` times: it counts more than a few in 10,000

### Changed

- Equal rows no longer hide others. On 50,000 consumer complaints, of which 42,679 differ and one occurs 286 times, by `Cosine` at `ef` 100, 9,918 of 10,000 hits are right, where 9,605 were and 9,911 are without the copies, and no query of 1,000 finds nothing right, where 21 did at any `ef`. Searches with a filter return k hits where they returned fewer or none. Every copy of a row is found. This holds for `Build`, for a `Mutable` through inserts, deletes, repairs and `Grow`, and under each metric; by `Cosine` rows that differ in length only are equal. Rows that all differ are built and searched in the time of before, within 1%. Over rows with copies a search at the same `ef` goes through more different rows and takes longer, 1.16 times as long on the complaints (D036; dc91b36, c4bdc68, 441ffff, fb99db6)
- `Delete` of a row that has copies frees a slot at once, and `Deleted` does not count it (D036; dc91b36)
- A row deleted and inserted again dozens of times without a repair between could make searches near it return fewer than k hits. From the second deleted node with its values on, the row takes the place of one (D036; dc91b36)
- `Repair` inserts every row into a new graph if the index comes from 0.9.0 or earlier and holds two equal rows side by side (D036; dc91b36)
- `Reachable` marks, and `Unreachable` counts, by what some search can return. Both started from the entry point on layer 0 alone, and reported 49,967 of the 50,000 rows above as lost where about 1,900 were (D037; 6c4590e)
- `examples/service` refuses a field it does not know, where `"delet": true` put a document, a search or a document without a customer, and a second process on its directory, where confirmed writes were lost (D038; f7ac5f7)

### Added

- `examples/service` keeps a `text` with each document, which hits return, and returns a document by its ID from `/read` (D038; f7ac5f7)

## [0.9.0] - 2026-12-23

Changes since 0.8.0. The graph that `Build` makes on one goroutine, its files and its hits are those of 0.8.0 to the bit, and files saved by earlier versions load. The first two entries can change what your program gets.

### Changed

- `Build` and `Mutable.Insert` return an error for a row with a NaN or infinite value, naming the row or its label, the dimension and the value, where 0.8.0 took it. Correct such rows or leave them out. Files saved over such rows still load with `Read` and `View`, and a search that reaches such a row scores it NaN or infinite, as before (D027; 88f30b9, 0c27aa0)
- A `Mutable` keeps its recall when rows are deleted and inserted again, and has another graph after a repair than in 0.8.0. After 20 rounds that delete 5% of 20,000 synthetic rows and insert them again, recall@10 at `ef` 40 is 0.9196, where it was 0.8626 and the rows inserted once give 0.8799. A search then computes 19% more distances, and the change makes the inserts of such rounds 4% to 17% slower and the deletes with their repairs 12% to 30% slower. If you delete without inserting again, a repair now leaves fewer links and recall at the same `ef` is lower: 0.8819 after 2,000 of those 20,000 rows are deleted, where it was 0.9070 with 21% more distances. Raise `ef` to get it back (D021; c5038d3)
- Searches of a `Mutable` run while a repair computes and while an insert links its row. They wait while a repair swaps its new lists in and for an insert whose row becomes the entry point. The longest search during a repair took 32 to 84 ms, on 100,000 rows of 100 values with two goroutines searching, where it waited for the whole repair, 1.5 to 2.6 s. Three goroutines searching beside one that inserts without pause kept 0.67 to 1.07 of their searches per second, where they kept 0.29 to 0.35. This takes 4 bytes per slot and, with no writer, 1.3% to 1.6% of the search rate. Inserts and deletes still wait for a repair, which takes longer beside searches (D026; 3ea0815, 2f7ffeb, fa3104f, e87d125)
- The module needs Go 1.26 or later, where it needed 1.27.3 (D005; 75072d0)
- `WriteTo` and `WriteAligned` write the same bytes without copying the graph first (ba76640)

### Added

- `Config.Metric` chooses what a graph links and searches by, for `Index` and `Mutable`. The zero value, `InnerProduct`, is what 0.8.0 did
- `Metric: Cosine` ranks rows of any length by their cosine with the query, which each hit scores. The rows stay as given, with 4 bytes a row beside them, and a row of zeros or of a length outside 1e-18 to 1e18 is an error. A search runs 4% slower than one by inner product over rows scaled to unit length, on 100,000 rows of 384 values (D035; 506becb)
- `Metric: L2` ranks rows by Euclidean distance. A hit scores minus its squared distance, so the nearest row comes first (D029; a234005)
- `WriteAligned` and `View` save and load a `Cosine` or `L2` index with its metric, in a format that 0.8.0 refuses. `WriteTo` returns an error for one, since its format has no room for the metric (D029, D035; ab55bb3, 506becb)
- `Mutable.WriteTo` saves a `Mutable` with its rows, and `ReadMutable` loads it, so a restarted program does not insert its rows again. A file that was cut, extended or changed is an error. A file of 168 MB, 100,000 rows of 384 values, loads in 0.18 to 0.23 s (D025; 7b8d846, 604f03d)
- `NewMutableFrom(idx, capacity, cfg)` makes a `Mutable` from a built index, row i under label i. For 100,000 rows of 100 values it took 0.07 to 0.13 s, where an `Insert` per row took 53 to 70 s (D031; 0585dbd)
- `Mutable.Grow(capacity)` adds slots to an index while searches run (D032; a06ef6b)
- `Mutable.Vector(label)` returns a copy of a live label's row, and `Mutable.Labels()` the live labels in increasing order, as `SearchFiltered` takes them (5f69c28)
- `Dim()` and `Metric()` of `Index` and `Mutable`, so that a service can check the length of a client's query, on which a search would panic (f460d72)
- `vec.Normalize(rows, dim)` scales rows to unit length in place, and returns an error for a row of zeros (D028; 0f02d56)
- `vec.L2Sq32` and `vec.L2Sq32Rows` compute squared Euclidean distances in float32, with the same result in Go and in assembly to the bit (D029; c01fbf3)
- `examples/service` is a program to copy: a `Mutable` behind HTTP with string IDs and a filter by customer, which saves by a rename and logs each write before it confirms it (D034; e08527e)
- `docs/REFERENCE.md` says what each method does beyond its doc comment, who waits for whom, what the files hold and what was measured (103be56)

### Fixed

- A repair wrote a node twice into a list when a distance was NaN, from a row with a NaN or infinite value or from finite rows whose inner product overflows float32, so `Check` failed (D027; 88f30b9)
