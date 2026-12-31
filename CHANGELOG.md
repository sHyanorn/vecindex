# Changelog

All notable changes to this project are listed here, in the form of [Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions follow [Semantic Versioning](https://semver.org/). Each line names its commits.

## [Unreleased]

Changes since 0.14.0. An index or a store in float32 stays as it is: the graphs, files and hits are those of 0.14.0 to the byte, and both versions open each other's. Earlier versions refuse the files of an index or a store in bytes.

**What to do.** `Search` and `SearchFiltered` of `hnsw`'s `Index` and `Mutable` return an error too, so each call needs one more variable. `store` stays as it is.

```go
hits := ix.Search(q, 10, 100, nil)      // before
hits, err := ix.Search(q, 10, 100, nil) // now
```

If you check queries before a search, or recover from its panic, you can stop doing so. Rows are another matter: `InnerProduct` and `L2` take rows longer than 1e18, and these can still score infinite or NaN.

### Changed

- `Search` and `SearchFiltered` of `hnsw` return an error for a query of another length than the index's, on which they panicked, and for one with a NaN or an infinite value, whose hits had the score NaN or an infinite one. Allowed IDs that do not increase or are no nodes are an error in place of a panic. So is a query longer than 1e18, and by `Cosine` one of zeros or shorter than 1e-18, as in a store. Of these only queries longer than 1e18, and by `Cosine` those shorter than 1e-18 but not of zeros, had hits with a score before. An empty index, which took every query, refuses the same ones. The hits of all other queries are those of 0.14.0 to the bit. A search takes 0.996 to 1.011 times as long, and one within 10 allowed rows 1.02 to 1.07 times ([record](bench-results/ann/query-check)) (D086, D087; 37d9e54, c5b712e)
- A `Search` of a store refuses the same queries as before, in other words: the message says what was wrong and what the store takes (D087; 37d9e54)

### Added

- `hnsw.WriteFile(path, m.WriteTo)` saves an index so that a crash leaves the old file or the new one, whole. It takes `x.WriteAligned` too (D088; 6cb57d8, 6dcb7d1)
- Examples to copy: a new store each night that a service takes without a stop, a search for one of several categories, and vectors from Ollama ([reference](docs/REFERENCE.md#in-a-service))
- `store.OpenBytes` and `hnsw.Config.Bytes` keep vectors in one byte a value and no float32. It is for vectors that do not fit in memory otherwise: a process with a store of 200,000 documents of 768 values and no texts has 504 MB in use, where it is 1,518 MB. Measure on your own vectors first. On nine of eleven sets by cosine and `L2` a search finds 0.002 to 0.016 less of the ten nearest, on those of OpenAI's ada-002 0.975 for 0.998 and on those of CLIP 0.876 for 0.915. At recall 0.98 searches run 1.46 to 2.55 times as fast on one Xeon. On arm64 it is 1.70 to 1.95 times with 768 values, and 0.76 to 1.07 with 128. `Get` and `Vector` return rounded values (D072, D073, D075; 1aa9a37, 8124c66, 99ab41a)
- `DotBytes` and `DotBytesRows` of `vec` are the inner product of rows of int8, in assembly on amd64 and arm64 (D074; b672fae)

## [0.14.0]

Changes since 0.13.0. After the same calls of `hnsw` the graphs and files are those of 0.13.0 to the byte, whatever the rows are, once a repair under way has ended, and unless an insert came amid one (D077). A store gets another graph once documents are replaced or deleted. Both versions open each other's files and stores.

The times are from one machine with 4 cores of an Intel Xeon at 2.1 GHz (family 6, model 207), on which this version and the code of 0.13.0 (bf5d56d) took turns, beside two goroutines that searched without pause ([write-wait](bench-results/ann/write-wait/times.md)). Those of 0.13.0 below are from other machines and do not compare with them.

**What to do.** Nothing.

### Changed

- No write of a store waits for a whole repair. Once a tenth of the rows is deleted every eighth `Delete` does a part of it, and other writes and searches run between. With 1,000,000 documents of 128 values the longest `Put` of one took 18 ms, where it was 8.7 s, and the longest of 1,000 documents 0.60 s, where it was 10.8 s, both without what grows with the store as before: a `Put` that gives the index more slots takes 0.5 to 0.6 s there, one that begins a save 0.3 to 0.4 s, and a sync of the log up to 0.2 s. What it costs: 99.9% of the `Put`s of one take up to 4.9 ms, where it was 3.2, and the slots of deleted rows are free later, by about a fifteenth as many deletes as there are slots. `Repair` still does all of it at once, and so does an insert into a `Mutable` without a free slot, which 1.25 slots for each live row avoid, and 1.5 where the links lead to hardly any row, as among one-hot rows. A store gets more slots by itself (D076, D077; 3e59dbb, 95749e9, 24cbbf4, 49ba5df, 53aedec, c2449e2)
- After a repair that inserts came into the graph is another than in 0.13.0. After 20 rounds that delete a tenth and insert it again recall@10 at `ef` 50 and 200 is at most 0.0012 lower on five sets. At `ef` 10 it is 0.0035 lower on rows that differ in length by a factor of 10, and at most 0.0022 on the others. The later graph of an index that was saved amid a repair and loaded is not that of the index that went on (D076, D077; 2a35a17)
- If deletes stop amid a repair it stands still. Searches of such an index go along the ring until more deletes, `Repair` or a load (D077)
- Documents that replace others go in faster while searches run, which ends the known limit of 0.13.0. A `Put` waits for the searches under way once for up to 128 of them, where it waited for each. All of 100,000 documents, 1,000 at a time, were replaced in 28 s, where it was 65 s, and in a store of 1,000,000 4.9 times as many a second. Searches find up to 128 new documents at once (D078; 3657aab)
- `Delete` of a `Mutable` no longer waits for searches, unless the row has copies. A search that runs meanwhile can still return the label (D077; 3e59dbb)
- `Grow` keeps the table that finds equal rows, and `ReadMutable` makes it, so that the next insert does not have to: 0.4 s at 1,000,000 rows of 128 values. A `Mutable` takes 7 bytes more a slot (D077, D079; 95749e9, 038072c)

### Known limits

- A row that was deleted twice before a save, and is inserted again after the load, is in a few cases not found by a search for itself if the save came while a repair made its new lists. With M 8 and `ef` 50 it was 4 of 54,000 such rows, and 7 where 0.12.0 opened the files ([versions](bench-results/ann/write-wait/versions.txt)). Of 1,000 in files saved while no repair ran none was missed (D077)
- By `InnerProduct`, among rows that differ in length by a factor of 10, deletes and inserts leave a few more rows that a search for themselves does not return: about 100 more of 30,000 after 20 rounds that replaced a tenth, with each of three seeds. With repairs at once it was about 3,160. For 8,230 others no search returns them, however exact, since ten longer rows come first. On the sets by `L2` and `Cosine` the difference is no more than chance (D076)

## [0.13.0]

Changes since 0.12.0. After the same calls of `hnsw` the graphs and files are those of 0.12.0 to the byte, whatever the rows are. A store gets another graph where a `Put` has several documents, with the same recall. Both versions open each other's files and stores.

**What to do.** Nothing. An index or a store that 0.12.0 or earlier built can lack rows that no search finds, and finds them once this version opens it. If you called `Repair` or built an index again for that alone, you need not any more.

### Added

- `Mutable.InsertAll(labels, rows)` inserts many rows on several goroutines. The graph is the same for any number of them and about as good as that of an `Insert` per row, but not the same. If one of the rows is refused, none is in the index (D067, D069; 2f9e665, f98d628)

### Fixed

- Every row is in reach of a search. Pruning could remove the last link to a row, and then no search through the graph returned it, whatever `ef`. In most sets that was at most a few in 10,000. Of 49,900 rows with 100 groups of 300 nearly equal ones, such as one text with many dates, it was 7,935 to 9,798, and after ten rounds that deleted a tenth of the rows and inserted them again 21,588. By `InnerProduct` rows much shorter than the others were lost, 7,322 of 20,000 whose lengths span a factor of 10, and of 3,000 one-hot rows `L2` lost 2,943. Now all nodes are on a ring beside the graph, along which searches go where its links may not lead to every row. A search with `ef` at the number of rows finds each of them, and so does one with a filter that leaves fewer rows than `ef`. With a usual `ef` a row can still be missed where more rows than `ef` are nearly equal to it (D053 to D060; 32a778c, 36e8f78, 2111796, 6925df0, ffefa31, b1694db, 2f98593, 5fdcd51, bb69d7e, 17e1aba, e4bd885, 1a377bd)
- With a filter that takes one row of each group of nearly equal ones, as where each belongs to another customer, 26% to 32% of the searches for such a row missed it. Now none of 1,000 does after a build, and at most 2 do after ten rounds of deletes and inserts (D056)

### Changed

- Searches and builds are faster on arm64, such as Apple's M chips and Graviton, and graphs, files and hits stay the same to the bit. On a Neoverse-N2, over 1,000,000 rows of sift, one thread answers 3.75 to 3.80 times as many queries as with the Go code that ran there until now, and builds the index in 296 s, where it was 988 s. `Dot`, `Dot32`, `L2Sq32`, `Dot32Rows`, `L2Sq32Rows` and `DotInt8` of `vec` have assembly in NEON. `GODEBUG=cpu.asimd=off` turns it off (D061 to D063; 94efd95, 061a87f)
- A `Put` of many documents inserts them on all cores. 200,000 rows of sift go into a new store in 17 to 18 s on 4 cores, 1,000 at a time, and beside 200,000 others in 23 to 26 s. One core took 54 to 60 s and 76 to 80 s in the same run. 100,000 documents of 384 values, many of them nearly equal, take 24 to 27 s, where 0.12.0 takes 44 to 47 s. A `Put` of one document takes as long as before. `Open` after a kill makes a large `Put` again in the same way: with one of 20,000 beside 200,000 others it takes 2.7 s, and took 7.9 s on one core. While a store is filled searches have fewer cores (D066, D068, D069; b1aeb81, b118f67)
- Searches of an index that lacked rows return other hits, since they come to these too. Beside groups of 300 nearly equal rows a search for something else finds up to 0.013 less at the same number of distances, as the rows of the group take places. Where the links lose less than 1% of the rows a search takes up to 1.032 times as long, and where they lose 4.8% of 100,000 random rows 1.07 to 1.10 times. Among 4,000 one-hot rows, of which they lose nearly all, a search at `ef` 100 takes 2.3 ms, where it was 0.025 ms. Hits and speed of an index that lacked none stay the same (D056, D060)
- An `Insert` into an index whose links do not lead to every row takes longer, since it searches a place on the ring. On 31 inputs, most of them such, the `Insert` in the middle costs 0.91 to 2.17 times as much as in 0.12.0, and the one that costs most 0.96 to 1.82 times. With a small M and `EfConstruction` it is more: with 4 and 10 the one in the middle takes up to 4.95 times as long, 0.21 ms for 0.04, among 30,000 rows of 1,536 values around one. A `Mutable` takes 4 bytes more a slot, and an `Index` whose links do not suffice 4 bytes more a row (D056, D057, D060)
- `ReadMutable`, `Read` and `View` make the ring, since no file holds it. On 42 inputs that takes up to 0.52 µs a row where the links lead to all, and up to 4.26 µs where they do not. On one more, 50,000 rows of 3,072 values around one, it takes 4.5 µs, and 5.1 to 5.9 on another machine. For 1,000,000 rows of sift `View` takes 0.8 s, where it was 0.3 s, and `ReadMutable` 1.6 s, where it was 1.1 s. For 499,000 rows of which 0.12.0 loses every sixth it is 0.6 s and 0.9 s, where it was 0.05 s and 0.3 s (D058, D060)
- A repair with a tenth of the rows deleted takes up to 1.10 times as long where few rows are cut off, and up to 3.53 times where many are: 0.38 s for 100,000 rows around one, where it was 0.11 s. With a single row deleted it takes 1.4 to 6.4 times as long on the inputs of 20,000 rows and more, since it makes the whole ring: 0.62 s for 1,000,000 rows of sift, where it was 0.10 s. Writes wait meanwhile (D058, D060)
- A `Mutable` whose links do not lead to every row can return other hits for a small `ef` after a save and a load than before (D056)
- `Reachable` and `StronglyConnected` tell what searches come to along the ring as well, so they mark all nodes and return true for every index that this version builds or reads (D056)

### Known limits

- Documents that replace others go in hardly faster while searches run, since each waits for those that run at that moment. Beside two goroutines that searched without pause 100,000 documents with new vectors, 1,000 in each `Put`, took 61 to 65 s, and 68 to 71 s on one core. Without searches it was 17 s and 39 to 40 s (D068)

## [0.12.0] - 2026-12-31

Changes since 0.11.1. The graphs, files and hits are those of 0.11.1 to the bit, and both versions open each other's files and stores.

### Changed

- Searches of large sets run up to 1.5 times as fast on amd64 CPUs with AVX-512, Intel's from Ice Lake and AMD's from Zen 4 on, and graphs, files and hits stay the same to the bit. On one Xeon with AVX-512, over 297 to 800 MB of rows, 1.32 to 1.50 times as many queries ran in the same time as with 0.11.0, and with AVX2 alone 1.23 to 1.39 times. Over synthetic sets of 320 MB it was 1.34 to 1.52 times on AMD EPYC 9V74 and 9V45 (Zen 4 and 5), 1.05 to 1.35 on five Xeons, and 0.99 to 1.00 on EPYC 7763 (Zen 3), which has no AVX-512. Where the rows fit in a cache the speed stays about the same, 0.93 to 1.07 times ([Xeon](bench-results/ann/avx512), [AMD and others](bench-results/ann/avx512-amd)). Two changes make this:
  - `Dot32`, `L2Sq32`, `Dot32Rows`, `L2Sq32Rows` and `DotInt8` of `vec` run on AVX-512 on Intel's CPUs from Ice Lake on and AMD's from Zen 4 on. Older CPUs with AVX-512 stay on AVX2. `GODEBUG=cpu.avx512f=off` turns it off (D045; e5b4341, 3438037)
  - `Dot32Rows` and `L2Sq32Rows` ask the memory for rows up to 6 KB before they need them, by the size of the data, where they asked for the next row only. For ids that follow each other they still ask for the next one only, and a `Mutable` counts the slots in use and not the free ones (D046; dc80c25, b39b133, 5c214c3, a1dc9aa, a1692cb, 4433537)

### Known limits

- `Dot32Rows` over all rows of 200 values in order is slower than in 0.11.0 on AMD EPYC 9V45 (Zen 5), at 0.80 times the speed over 100 MB and 0.86 over 320 MB. The cause is AVX-512, which `GODEBUG=cpu.avx512f=off` turns off. With 768 values it is 0.99 (D045)
- Searches of small sets can be slower than in 0.11.0 on some Xeons, also by AVX-512. Over 5 MB they ran at 0.93 and 0.97 times the speed by L2 in two runs on an 8370C (Ice Lake), and at 0.97 by inner product in two on a 6973P-C (D045)
- Since 0.11.1 `Open` of `store` fails if a file in the directory, such as `save`, is a symbolic link that leads out of it. 0.11.0 opened such a store, and the changelog of 0.11.1 does not say so. Move the file into the directory. The directory itself can be a link (D052)

## [0.11.1] - 2026-12-24

Changes since 0.11.0. The graphs, files and hits are those of 0.11.0 to the bit, and both versions open each other's stores.

**What to do if you ran `examples/service` of 0.10.0 or earlier.** Its documents are in the files `log` and `index` of its directory, by default the one it was started in. 0.11.0 promised to refuse them and did so only if there was `index`, which comes with the first save, at 10,000 writes. Otherwise it started without the documents, and with its new default directory `data` it did so in every case. They are still in the old files. 0.11.1 refuses to start on them, and with the default directory also beside them. These steps move the documents, also into a store that 0.11.0 has written to, and take the place of those under 0.11.0:

1. Stop the service. In the directory it was started in, `mkdir old`, and move `log`, and `index` if there is one, from the old service's directory into `old`.
2. Run both services, each in a terminal. For vectors of other than 384 values give both `-dim`:

   ```bash
   go run github.com/sHyanorn/vecindex/examples/service@v0.10.0 -dir old -addr localhost:8080 -save-every 1
   go run github.com/sHyanorn/vecindex/examples/service@v0.11.1 -dir data -addr localhost:8081
   ```

3. Copy each document whose ID the new store does not have, with `jq`. A document that you deleted from the new store since comes back:

   ```bash
   curl localhost:8080/write -d '{"id": "no such document", "delete": true}'   # makes the old one save
   head -n 1 old/index | cut -c 9- | jq -c 'keys[] | {id: .}' | while read -r id; do
   	curl -sf localhost:8081/read -d "$id" > /dev/null ||
   		curl -s localhost:8080/read -d "$id" | curl -s localhost:8081/write --data-binary @-
   done
   ```

**If you have a copy of `examples/service` of 0.11.0**, take over what `handle` answers and drop the `log.Fatal` in `write`. Otherwise it still exits when the disk is full.

### Fixed

- `examples/service` refuses the files of 0.10.0 and earlier also when there is only `log`, and with the default directory also in the current one. It names the absolute path of its directory when it starts, beside the number of documents (cf327b6)
- A write to a `store` that finds the disk or a quota full no longer ends all writes until the directory is opened again. It is cut from the log, its error is `syscall.ENOSPC` to `errors.Is`, and the store takes writes again once there is space, as after a save that filled the disk itself and failed. After an I/O error the store still takes none (D050; e8f1687)
- A `store` writes only to the directory that it opened. In 0.11.0, the first version with `store`, a save replaced another store if the directory was moved and that one put in its place, or if the store was opened by a relative path and the process changed its own directory. The documents of the program are then all in that other directory, and those that were there are gone. A program that stays with 0.11.0 should open its store by an absolute path and close it before the directory is moved (D052; d07461c)
- `examples/service` goes on when the disk refuses a write, where it exited. It answers 507 if the disk is full and 500 after another error of the disk, which it logs. While it stops it answers 503, where a write got 400 and a read could get 404 for a document that is there (3800719)
- The warning of `store.Open` about a log that ended early says how many writes the log kept, as `writes_kept`. The reference told to judge by the number of bytes, which does not show confirmed writes that are gone, and now tells what to look for (3884146)
- README's install command names a package. The one of 0.11.0, `go get github.com/sHyanorn/vecindex@latest`, left the examples unbuildable, with a missing go.sum entry for `golang.org/x/sys` (7eea88f)

### Added

- The reference tells how to back up a store without closing it, how a Go program gets the vector of a query, and what many changes do to recall (D051; 2166b63, 2a3a632)

## [0.11.0] - 2026-12-23

Changes since 0.10.0. The graphs, files and hits of `hnsw` are those of 0.10.0 to the bit.

**What to do with the files of `examples/service`.** The new service does not open those of 0.10.0 or earlier, and says so. To move the documents, run both services at once, the old one on a copy of its directory. With `jq`, for vectors of 384 values:

```bash
go run github.com/sHyanorn/vecindex/examples/service@v0.10.0 -dir old -addr localhost:8080 -save-every 1
go run github.com/sHyanorn/vecindex/examples/service@v0.11.0 -dir data -addr localhost:8081
curl localhost:8080/write -d '{"id": "no such document", "delete": true}'   # makes the old one save
head -n 1 old/index | cut -c 9- | jq -c 'keys[] | {id: .}' | while read -r id; do
	curl -s localhost:8080/read -d "$id" | curl -s localhost:8081/write --data-binary @-
done
```

### Added

- Package `store` keeps documents on disk: string IDs, texts, several fields to filter by, and vectors, by each metric. A write that returned nil is there after a kill at any moment. `Put` takes many documents with one sync, replaces those with the same IDs, and a search meanwhile finds the old or the new one. Saves run in the background. Another dimension or metric, a second process on the directory, a damaged file, files that do not fit together, a vector of zeros by `Cosine` and a NaN are errors. On 100,000 documents of 384 values a search takes 1.2 to 1.5 ms, where chromem-go v0.7.0 takes 55 to 83 ms, and putting them 70 to 83 s, where that takes 2.7 to 4.7 s (D039, D040, D041; a32c6b4, e86afc8)

### Changed

- `Mutable.WriteTo` copies the links of the index and no longer the rows. For 125,000 slots of 384 values a save allocates 18 MB where it allocated 210 MB, and inserts and deletes wait 3 to 20 ms for it where they waited 25 to 227 ms. The longest search beside a save took 8.5 ms where it took 214 ms. The files are the same to the byte (D025; 2a67750)
- `examples/service` is HTTP around a `store`, in 149 lines where it had 403. It takes and returns the same JSON, and closes the store when it is interrupted or terminated. Its default directory is `data`, `-save-every` is gone, and a write no longer waits for a save (D039; a32c6b4, 853792a)

## [0.10.0] - 2026-12-23

Changes since 0.9.0. Over rows of which no two are equal, the graph that `Build` makes on one goroutine, its files and its hits are those of 0.9.0 to the bit. By `Cosine` rows count as equal too if their values at length one differ by no more than 5e-7 of their size, as some of 3,000 random rows of 2 values do. Both versions read each other's files.

**What to do with an index of 0.9.0 or earlier.** It keeps its graph. If one of its rows occurs more than `M` times (templates, empty texts, rows loaded twice), searches can miss other rows by far. If you do not know your rows, do this anyway: without equal rows `Repair` only removes deleted ones. For a `Mutable`:

1. Back up its file.
2. Load it with `ReadMutable`.
3. Call `Repair`. If it finds equal rows side by side it inserts all rows again, which took 19 s for 50,000 rows of 384 values. Searches go on meanwhile and writes wait.
4. Save it with `WriteTo`, to a new file that you rename over the old one. Otherwise the next load has the old graph. 0.9.0 reads the saved file.

For an `Index`, call `Build` again over its rows and save it. Do steps 3 and 4 also for a `Mutable` of this version that 0.9.0 has changed.

### Changed

- Equal rows no longer hide others. On 50,000 consumer complaints, of which 42,679 differ and one occurs 286 times, by `Cosine` at `ef` 100, 9,918 of 10,000 hits are right, where 9,605 were and 9,911 are without the copies, and no query of 1,000 finds nothing right, where 21 did at any `ef`. Searches with a filter return k hits where they returned fewer or none. Every copy of a row is found. This holds for `Build`, for a `Mutable` through inserts, deletes, repairs and `Grow`, and under each metric; by `Cosine` rows that differ in length only are equal. Rows of which no two are equal are built and searched in the time of before, within 1%. Over rows with copies a search at the same `ef` goes through more different rows and takes longer, 1.16 times as long on the complaints (D036; d29e557, ed2b697, a58018e, d68082e, 1865b1a)
- `Delete` of a row that has copies frees a slot at once, and `Deleted` does not count it (D036; d29e557)
- A row deleted and inserted again dozens of times without a repair between could make searches near it return fewer than k hits. From the second deleted node with its values on, the row takes the place of one (D036; d29e557, 206a830)
- `Repair` inserts every row into a new graph if the index comes from 0.9.0 or earlier and holds two equal rows side by side (D036; d29e557)
- `Reachable` marks, and `Unreachable` counts, by what some search can return. Both started from the entry point on layer 0 alone, and reported 49,967 of the 50,000 rows above as lost where about 1,900 were (D037; 3e860d9)
- `examples/service` refuses a field it does not know, where `"delet": true` put a document, a search or a document without a customer, a body that goes on after its JSON document, of which the rest was dropped, and a second process on its directory, where confirmed writes were lost (D038; a58c882, ba212f0)

### Added

- `examples/service` keeps a `text` with each document, which hits return, and returns a document by its ID from `/read` (D038; a58c882)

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
