# Reference

What each type and method of vecindex does beyond the signature: rules, waits, costs, file formats and measured limits. The doc comments hold each function's contract: [hnsw](https://pkg.go.dev/github.com/sHyanorn/vecindex@main/hnsw), [vec](https://pkg.go.dev/github.com/sHyanorn/vecindex@main/vec). [DECISIONS.md](DECISIONS.md) holds the reasons, under the D numbers given here.

- [In a service](#in-a-service)
- [Store](#store)
- [Metrics](#metrics)
- [One byte a value](#one-byte-a-value)
- [Equal rows](#equal-rows)
- [Rows never found](#rows-never-found)
- [Index](#index)
- [Mutable](#mutable)
- [Files](#files)
- [vec](#vec)
- [What stays the same to the bit](#what-stays-the-same-to-the-bit)
- [Measured](#measured)
- [Tests](#tests)

**New in v0.16.0:** `Search` and `SearchFiltered` of `hnsw` [return an error](#queries) where they panicked, and [`WriteFile`](#files) saves an index.

**New in v0.15.0:** `Config.Bytes` and `store.OpenBytes` keep vectors in [one byte a value](#one-byte-a-value).

**New in v0.14.0:** a store by `Cosine` or `L2` [keeps finding its documents](#what-a-search-finds) after many changes, no write of a store waits for a whole [repair](#repairs), and documents that replace others wait for running searches once for up to 128 of them ([Who waits in a store](#who-waits-in-a-store)).

**New in v0.13.0:** every row is in reach of a search, also in an old index or [store](#store) once it is opened ([Rows never found](#rows-never-found)). `InsertAll` of a [`Mutable`](#mutable) and a `Put` of many documents insert on all cores ([Filling a store](#writes-saves-and-files)). [vec](#vec) has assembly for arm64, with the same hits.

**New in v0.12.0:** searches of large sets run up to 1.5 times as fast on amd64 CPUs with AVX-512, with the same hits.

**New in v0.11.1:** a write that finds the disk full no longer ends the writes of a [store](#writes-saves-and-files), and an open store can be backed up.

**New in v0.11.0:** package [store](#store). `WriteTo` of `Mutable` no longer copies the rows.

**New in v0.10.0:** [equal rows](#equal-rows) cost nothing in recall and are all found; `Reachable` and `Unreachable` count the rows that no search returns.

**New in v0.9.0:** `Config.Metric` with `L2` and `Cosine`; `NewMutableFrom` and `ReadMutable`; `WriteTo`, `Grow`, `Vector`, `Labels`, `Dim` and `Metric` of `Mutable`; `Dim` and `Metric` of `Index`; `Normalize`, `L2Sq32` and `L2Sq32Rows` of `vec`. v0.8.0 and earlier need Go 1.27.3.

## In a service

The tests run these examples, but for Ollama's, which needs a server and is only compiled there. Copy what you need.

- [examples/service](../examples/service/main.go) puts a store behind HTTP. It answers 400 to every error of a `Search` that is not `os.ErrClosed`, since each is the fault of who made the search. That holds for no other method: a `Put` also fails when the disk does.
- **A new index each night**: [example_nightly_test.go](../store/example_nightly_test.go). One program fills a store in a new directory and renames that once it is whole. The service looks for a new night each minute, opens it, swaps a pointer and closes the old store, whose `Close` waits for the searches under way. A search that took the old pointer too late gets `os.ErrClosed` and tries again. `Get`, `Len` and `All` of a closed store find nothing and return no error, so they compare the pointer instead. A store without documents is not taken, since `Open` makes one where there is none. A store does not save its `ef`, so if you [set it](#what-a-search-finds), set it on each new one before the swap. Both stores are in memory while the new one is opened, and the old directory is yours to remove.
- **One of several categories**: [`ExampleStore_Search`](../store/example_test.go) searches once for each and merges the hits by `Score`. Ask each for as many hits as you want in all. Where the searches are exact, the result is that of one search for either.
- **Vectors from Ollama**: [example_ollama_test.go](../store/example_ollama_test.go) asks a server on the same machine, after `ollama pull all-minilm`.
- **Another model** makes other vectors, also where their length is the same, and no error tells. So give the directory of a store the name of its model.

## Store

Package `store` keeps documents in a directory: a string ID, a text, fields and a vector each (D039). It holds a `Mutable` with `M` 16 and efConstruction 200. The README has [an example](../README.md#search-documents).

- `Open(dir, dim, metric)` opens the store in dir and makes it if there is none. It is an error if dir is empty, if the store has another dimension or metric, if it is open already, in this process or another, if a file is damaged, if the files do not fit together ([what it notices](#writes-saves-and-files)), and if a later version of vecindex wrote it. The store keeps to this directory if it is moved, or if dir is relative and the process changes its own (D052). Messages go on naming the path that it had.
- `OpenBytes(dir, dim, metric)` is `Open` for a store that keeps its vectors in [one byte a value](#one-byte-a-value). Each of the two refuses the other's stores and names the one to use.
- `Put(docs...)` writes documents, each in place of the one with its ID. All of one call are on the disk after one sync, or none. A document is replaced as a whole, so with a new text goes the vector of that text. An empty ID, an ID given twice and a vector that the store does not take are errors that name the document, and nothing is written. The store copies the fields and the vector.
- `Delete(ids...)` removes documents, with one sync. An ID that the store does not have is no error.
- `Get(id)` returns a copy of a document, and false if there is none.
- `Search(q, k, where)` returns the k best of the documents that have every field of `where` with the same value. A document without the field does not match `""`. If `where` is nil or empty, all documents count. **A service that keeps several customers' documents must pass the customer in each search.** A misspelt field name matches nothing and is no error. It takes no context, so a search goes on to its end when the client is gone, which takes milliseconds ([the slowest](#what-a-search-finds)).
- `All(where)` yields a copy of each document that matches, in no particular order. It takes the IDs when the loop begins and reads each document when it comes to it. So the loop may write, and it leaves out what is gone or no longer matches. That is the way to count the documents with a field, to delete them ([example](https://pkg.go.dev/github.com/sHyanorn/vecindex@main/store#example-Store.All)) and to put all again with the vectors of another model.
- The vector of a query comes from the model that made those of the documents. A Go program asks a server for both, such as [Ollama](#in-a-service).
- `SetEf(ef)` sets `ef` for the searches after it, 200 unless set. A value below 1 stands for 200. The store does not save it. [When to set 1,000](#what-a-search-finds).
- `Len()` returns the number of documents.
- `Close()` waits for a save under way, makes one if more than a hundredth of the documents were written since the last, and closes the files. Later writes and searches return an error that `errors.Is` finds to be `os.ErrClosed`, `Get` and `All` return nothing, and another `Close` does nothing.

By `Cosine` a hit's `Score` is the cosine, by `InnerProduct` the inner product and by `L2` minus the squared distance. Vectors, also of queries, with a NaN, an infinite value or a Euclidean length above 1e18 are errors, and by `Cosine` so are those of zeros. A `Search` also refuses a `k` below 1. Its only other error is `os.ErrClosed`.

### What a search finds

- **Up to sqrt(n·max(ef, k)·16) matching documents**, about 18,000 of 100,000 at `ef` 200, a search scores each one and its result is exact. Without a filter that holds for a store of up to 16·max(ef, k) documents, 3,200. In a store of `OpenBytes` it is exact by the [scores of the bytes](#one-byte-a-value).
- **Above that** it searches the graph, and leaves out the documents that do not match. On 100,000 consumer complaints recall@10 is 0.9955 without a filter and 0.9967 with one that takes half of them. A search takes 0.9 to 1.0 ms. chromem-go v0.7.0, which compares the query with every document, takes 59 to 62 ms and finds all. It loads them in 1.8 to 1.9 s, `store` in 24 to 27 s and v0.12.0 in 44 to 47 s ([store](../bench-results/ann/store)).
- **A search can miss a document. If that matters to you, call `SetEf(1000)`.** It happens to documents without near copies too. Of 100,000 complaints a search for each by its own vector missed 23 that have no other above cosine 0.95 at `ef` 200, 1 at 1,000 and none at 4,000. A search takes 0.5, 2.0 and 6.3 ms there. Among 560,000 it missed 289, 33 and 5, in 0.9, 3.1 and 10.8 ms, so 1,000 leaves out more in a larger store. With `ef` at a sixteenth of the documents or more a search compares the query with all and misses none, in 12.6 ms among 100,000 ([put](../bench-results/ann/put), D093). In a store of [`OpenBytes`](#one-byte-a-value) the advice is the same: among 100,000 it missed 21, 1 and none, and recall@10 of other queries was 0.9886 at 200, where it is 0.9956 with float32 ([record](../bench-results/ann/put/0.15.0/tables.md), D096).
- **The slowest searches** have a filter that takes more than the limit, all far from the query: 48 to 49 ms, and 55 to 78 ms the longest, where the filter took the 30,000 documents of 100,000 that were the farthest ([store](../bench-results/ann/store)). A `Put` that replaces a document waits for them, and searches behind it.
- **After many changes** a store finds nearly what a new one of the same documents finds. By `Cosine` and `L2` a [repair](#repairs) keeps the links between rows that stay since 0.14.0 (D115). Two stores by `Cosine` took 1,265,260 and 1,250,260 made-up rows of 192 values, added, replaced and deleted, and held 136,938 and 131,986 documents at the end ([many-writes](../bench-results/ann/many-writes), counted with the code of 0.16.0):

  | | recall@10 at `ef` 20 | at 200, the default | at 1,000 | not found by their own vector at 200 |
  |---|---|---|---|---|
  | written to for long | 0.9807, 0.9722 | 0.9997, 0.9993 | 0.9998, 0.9998 | 31, 47 |
  | the same without this change | 0.9470, 0.9403 | 0.9997, 0.9972 | 0.9997, 0.9997 | 210, 206 |
  | a new store | 0.9880, 0.9843 | 1.0000, 0.9997 | 1.0000, 1.0000 | 15, 9 |

  - **Just go on writing.** There is nothing to repair or to call. A store that an earlier version wrote to for long gets better with the next writes, and not wholly: recall@10 at `ef` 20 went from 0.9470 to 0.9748 after 234,956 more rows, and was 0.9715 after 1,236,112, for 0.9735 in a new store.
  - **If a document must not be missed, or searches have a small `ef`,** call `SetEf(1000)`, which left 0 and 4 of them not found, or build the store anew. For that `Put` every document of `All(nil)` into a store in another directory. It pays once for a store that an earlier version wrote to for long.
  - 17 of the 47 are of one group of 278 near copies, more than `ef` 200, and their searches return others of that group.
  - **A search at the same `ef` takes a little longer** in such an index, since its lists keep more links. After 66,500 of 100,000 rows were replaced it was 346 µs for 319 at `ef` 200 on rows of 192 values, and 399 for 388 on GloVe ([cost.md](../bench-results/ann/many-writes/cost.md)).
  - **A store by `InnerProduct` does not get this.** On rows of different lengths it would find less. If your rows are of unit length, take `Cosine`: the hits come in the same order. How much a store by `InnerProduct` loses after as many writes was not counted. [How to change](#metrics).
  - A `Mutable` of 100,000 GloVe rows lost nothing in 20 rounds that deleted 5% of them and inserted them again, by `InnerProduct`: recall@10 at `ef` 100 went from 0.8760 to 0.8923 ([reinsert](../bench-results/ann/reinsert)).
- Each value of each field has a list of its documents, in memory. A `Put` appends to one list per field. A search with several fields intersects their lists, which takes 0.9 to 1.0 ms for lists of 60,000 and 70,000.

### Writes, saves and files

| File | Holds |
|---|---|
| `log.N` | the writes since `save`, a record for each `Put` or `Delete`, synced before it returns |
| `save` | the documents and the index as they were when `log.N` began |
| `lock` | nothing; the process that has the store open locks it and the directory. It stays when the store is closed. If `Open` says `cannot be locked`, deleting it does not help: close the store where it is open |

- **A save** starts after 1,000 writes since the last, or after a tenth as many as there are documents if that is more. It starts `log.N+1`, writes a new `save` in the background, renames it over the old one and removes `log.N`. A document put or an ID deleted is a write. A new store has `log.1` and a `save` of no documents.
- **Filling a store.** The documents of one `Put` go into the index on all cores, up to 128 at once (D068). 200,000 rows of 128 values took these times on 4 cores, the median of three runs, and in brackets that of one core ([fill](../bench-results/ann/fill)):

  | Documents in each `Put` | Into a new store | Beside 200,000 others |
  |---|---|---|
  | 100 | 20.2 s (60.0) | 28.4 s (78.2) |
  | 1,000 | 17.3 s (55.5) | 24.3 s (77.0) |
  | 200,000 | 16.0 s (56.4) | 23.8 s (78.1) |

  - One document at a time takes longer, since each is synced by itself and inserted on one core: the first 40,000 took 17.5 s.
  - A `Put` of one document takes 1.12 to 1.22 times as long as in v0.12.0 where the links of the index do not lead to every document, since it is given [a place on the ring](#rows-never-found): 1.12 ms for 0.94 among 100,000 complaints, and 1.35 for 1.12 among 560,000. A store does not show whether they do. Expect it from some ten thousand texts on; among 20,000 a `Put` took as long as before ([put](../bench-results/ann/put)). That is v0.13.0. With v0.14.0 it took 0.99 to 1.17 times as long as with that among 100,000 complaints, with single rounds from 0.88 to 1.22, and 0.89 and 0.96 times in two longer runs (D095). Into a store of `OpenBytes` it takes 0.64 to 0.71 times as long as into one in float32 ([record](../bench-results/ann/put/0.15.0/tables.md)).
  - On 2 cores 200,000 rows of 128 values take 0.56 times as long as with v0.12.0. Complaints take 0.75 times, 60,000 or 100,000 of them, and 560,000 0.80 times, for 1.10 to 1.17 times the CPU time ([put](../bench-results/ann/put)).
  - 200,000 rows of 768 values, 1,000 in each `Put`, take 66 to 75 s, and 138 to 150 s before D121. In one byte a value it is 32 to 38 s for 57 to 70, and for 128 values the times stay ([fill](../bench-results/ann/fill/times.md)).
  - Where the links of the index do not lead to every document, as with most long vectors and where many are nearly equal, each gets [a place on the ring](#rows-never-found). Since D121 that runs on all cores. With v0.13.0, on one core, 100,000 consumer complaints of 384 values took 24 to 27 s, where v0.12.0 took 44 to 47 s ([store](../bench-results/ann/store)).
  - The times of this point up to here are those of v0.13.0 where no other version is named, and the one core is that of 26489b8, before `InsertAll`. v0.14.0 fills a new store in 0.97 to 0.98 times the time ([put](../bench-results/ann/put/0.14.0/tables.md)).
  - Documents that replace others wait for the searches under way once for up to 128 of them, where in v0.13.0 each waited by itself (D078). 100,000 with new vectors, 1,000 in each `Put` beside two goroutines that searched without pause, took 0.43 times as long as with the code of v0.13.0: 28 s for 65, in turns on another machine of the same description ([write-wait](../bench-results/ann/write-wait/times.md)).
- **A missing file** is an error if it is `save`, the log after it or a log between two others. **If the newest of several logs is missing, `Open` does not notice**, and the writes in it are gone. There are two logs while a save runs and after a kill amid it, and two or more after saves that failed. A directory without `save` and logs is a new store.
- **After a kill** at any moment `Open` reads `save` and makes the writes in the logs after it again. That is an insert for each document. At 100,000 documents of 384 values it took 10 to 12 s for 10,000 on one machine, against 1 s after a `Close`. Documents of a large `Put` go in on all cores there too: with 20,000 rows of 128 values after a save of 200,000 `Open` of v0.13.0 took 2.6 to 2.8 s, and 7.5 to 8.1 s when one core did it ([fill](../bench-results/ann/fill)). There are up to 1,000 to insert, or a tenth as many as the store has if that is more. Those written while a save ran come on top, all of the last `Put`, however large, and after saves that failed all since the last good one. So put a few thousand at a time, and call `Close` when the process is asked to end, as [the service](../examples/service/main.go) does.
- **Damage.** A last record of the last log that ends early, or in zeros up to the end of the file, is what a kill or a power cut leaves of a write that was not confirmed. `Open` removes it and warns through `log/slog`: `byte` is where the record began, `removed_bytes` how much there was of it, and `writes_kept` how many writes the log has before it. A file that was cut later, or whose end was overwritten with zeros, gives the same warning, and then confirmed writes are gone. `removed_bytes` does not show how many: of a file cut within an old write only the rest of that one is removed. So look for the last write that your program knows to be confirmed. The writes are kept in their order, so if that one is there, none is missing. If it is not, the store has what was written before the last save began and the first `writes_kept` writes after that: make the later ones again, or restore a backup. A cut that falls between two records goes unnoticed. Any other damage is an error that names the file, and for a log the byte where the damaged record begins. In the last log, after its head, it also says that cutting the file at this byte (`truncate -s`) keeps the writes before it and drops those after it. Otherwise restore a backup.
- **A save that fails** loses nothing: the logs keep the writes. It is reported through `log/slog`, tried again after as many writes as between two saves, and `Close` returns the error if the last one failed. No method tells it before that, so a health page takes it from the handler of `slog.SetDefault`, as an error with the message `store: a save failed, and the log keeps the writes`. A later save that succeeds logs nothing, and leaves one `log.N` in the directory.
- **A full disk** or quota makes a `Put` or `Delete` return an error that `errors.Is` finds to be `syscall.ENOSPC`, on Windows too. Nothing of that write is left, and the store takes writes again once there is space (D050). A save can fill the disk itself: it needs room for another `save`, and gives it back when it fails.
- **A log that fails** otherwise, by an I/O error or because what a full disk took of a write cannot be cut off again, makes the `Put` return an error, and every write after it, until the directory is opened again. Searches go on. The failed write is there whole or not at all after that.
- **Size.** `save` has 266 MB for 100,000 documents with 384 values, a text of up to 500 characters and three fields, and a log about 3 KB for each write of such a document. While a save is made, the directory holds two of them and two logs.
- **Backup.** Close the store and copy the directory. Without a stop (D051):
  1. Copy the directory to a new place with `cp -r`, or another tool that lists the files first and fails if one of them is gone before its turn.
  2. If that succeeded, open the copy once with `Open` and close it.
  3. If either failed, delete the copy and begin again. A save that ended meanwhile is the usual reason.

  A copy that passed both has every write that was confirmed before the copying began, and maybe later ones. One that `cp` made with an error can open and lack writes: `Open` does not notice if the newest log is missing. If saves end more often than a copy does, as with a slow network, copy to a disk beside the store first.
- **Restore** a copy into an empty directory. Each log holds the length and the CRC-32 of the one before it, so `Open` refuses files of different moments that do not fit, as those laid over other files can be. The error says that a log does not follow the file before it, or that a log is missing. Files that fit give the documents of one moment, but not always that of the backup.
- **A power cut** can leave zeros for the end of the last write, which `Open` removes, or wrong bytes, which it reports as damage. If that is what happened, cutting the log at the byte it names drops this one write. Tests kill the process and write such files, and none cuts the power. On Windows the directory is not synced.
- `flock`, which locks the directory on Unix, does not hold on every network file system. On one that locks files and no directories, a store whose `lock` is deleted while it is open opens twice. The package builds on Windows and on the Unix systems that have it.
- Files are gobs, each with its length, a CRC-32 and a last byte that is not zero, and the index in the format of [`WriteTo`](#files). They have a format version, and `Open` refuses a later one.

### Who waits in a store

Writes run one at a time.

| Beside searches | What a search waits for | What a write waits for |
|---|---|---|
| a `Put` of new documents | nothing | the whole `Put` before it |
| a `Put` that replaces, a `Delete` | the searches that run when the documents are taken out, once for up to 128 of them | the same searches |
| a [repair](#repairs), once a tenth of the graph is deleted | as above, a few times | its part of the repair, about one for eight documents taken out |
| more slots for the index, a quarter more each time or as many as the new documents of a larger `Put` need | as above | the copy of the index |
| a save | nothing | a new log, a list of the documents and the copy of the links |

Two goroutines that searched those 100,000 documents had a median of 0.9 to 1.0 ms and a longest search of 16 ms without a writer. Beside one that replaced a document after the other, with saves, they had 1.2 to 1.9 ms and 38 ms, and a `Put` took 1.5 to 2.1 ms, the longest 143 ms ([store](../bench-results/ann/store)).

**Two pauses of a write grow with the store.** With 1,000,000 documents of 128 values ([write-wait](../bench-results/ann/write-wait/times.md)):

- The write that finds no slot left makes a quarter more, and copies the index: 0.5 to 0.6 s. So it comes once each time that the store has grown by a quarter, and once soon after it is first filled, since replaced documents keep their slots until a repair. It takes longer in proportion to the rows and to their values.
- The write by which a tenth of the documents were written since the last save begins the next one, and waits while the links are copied and the documents listed: 0.3 to 0.4 s. It takes longer in proportion to the rows.

All other writes of one document took at most 30 ms there in five runs of six, and 83 ms in the sixth, without the sync of the log and also while the index repairs itself. A write of 1,000 documents took 0.25 s in the median, and up to 0.7 s amid a repair.

Beside a `Put` of 1,000 documents after the other into a new store, up to 200,000 rows of 128 values, two goroutines that searched without pause had a longest search of 17 to 61 ms with v0.13.0, and a `Put` of one document waited up to 0.53 s. While all 200,000 came in one `Put`, that one waited for all of it, 28 s ([fill](../bench-results/ann/fill)). With rows of 768 values one search in 100 takes more than 11.5 ms there, where it was 9.1 before D121, since the fill keeps all cores busy for more of its time, and is over in 0.57 times the time. One in 1,000 takes more than 21.9 ms, for 21.6.

### Memory of a store

Texts, fields and vectors are held in memory. A process that has just opened the 100,000 documents above has 361 to 380 MB resident. **In use it has 700 to 780 MB**, and after a kill 630 to 720 MB from the start ([store](../bench-results/ann/store)). The live heap is 319 MB, 3.2 KB a document, of which the vector is 1.5 KB, and Go lets the heap grow to twice that before it collects garbage. [`GOGC` and `GOMEMLIMIT`](https://go.dev/doc/gc-guide) change it. While the index gets more slots it is there twice, and a save takes a copy of the links and a list of the documents, 25 MB by their sizes. There is a process per directory, and no way to read it from a second one.

With [one byte a value](#one-byte-a-value) 200,000 documents of 768 values without texts take 504 MB in use, where it is 1,518 MB with float32, and 261 MB for 828 once open. With 128 values it is 240 MB for 365, and 124 for 203 ([record](../bench-results/ann/bytes/release/fill.txt)).

## Metrics

A graph links and searches by its `Config.Metric`. That holds for `Index` and `Mutable`, for `SearchFiltered`, and for an index loaded from a file. The README says [when to take which](../README.md#which-metric).

- `InnerProduct`, the zero value, scores a row by `vec.Dot32`. For rows and queries of unit length that is their cosine. `vec.Normalize` scales them, and returns an error for a row of zeros (D028). If rows of unit length are replaced or deleted for long, take `Cosine`, by which [a repair keeps more links](#what-a-search-finds). A store or an index stays with its metric. To change it make a new one: `Put` every document of `All(nil)` into a store opened with `Cosine` in another directory, or insert what `Vector` returns for each of `Labels` into a new `Mutable`.
- `L2` links and searches by the squared distance, `vec.L2Sq32`. A hit scores minus its squared distance, so the nearest row comes first and an identical one scores 0 (D029).
- `Cosine` scores a row by its cosine with the query, whatever their lengths. The rows stay as given, with 4 bytes for each beside them. A row whose length is outside 1e-18 to 1e18, such as a row of zeros, is an error (D035).

`Example_l2` in [example_test.go](../hnsw/example_test.go):

```go
data := []float32{
	0, 0,
	3, 4,
	1, 1,
	10, 0,
}
ix, err := hnsw.Build(data, 2, hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: 1, Metric: hnsw.L2})
if err != nil {
	log.Fatal(err)
}
hits, err := ix.Search([]float32{2, 2}, 3, 100, nil)
if err != nil {
	log.Fatal(err)
}
for _, h := range hits {
	fmt.Printf("node %d, squared distance %.0f\n", h.ID, -h.Score)
}
// node 2, squared distance 2
// node 1, squared distance 5
// node 0, squared distance 8
```

By inner product node 3 would come first.

### A graph by inner product that misses

If a graph by `InnerProduct` finds much less than a scan on your queries, search the same rows by `L2` with one more value (D081):

- After each row x comes sqrt(max² - |x|²), where max is the largest length of all rows, and of those that you will insert. Compute it in float64. After each query comes 0.
- The order by `L2` is then that by the inner product, but for rounding, since all rows have one length. The score is another: the inner product is (max² + |q|² + `Score`) / 2 for a query q.
- **Do not add it where `InnerProduct` finds enough.** At the same `ef` it found less on the three sets of text and of a recommender that were measured: 0.927 for 0.976 on one of them at `ef` 200.
- **Keep such rows in float32.** With the value [one byte a value](#one-byte-a-value) loses more than without it. An exact search by the bytes finds 0.735 and 0.866 of the ten best of the two sets below, and by `InnerProduct` without the value 0.850 and 0.934 ([record](../bench-results/ann/bytes/release/added.txt), D096).

Over the attention keys of two language models a graph by `InnerProduct` finds 0.18 and 0.45 of the ten best at `ef` 2,560. With the value it finds 0.98 of them, at 4.4 and 3.5 times the queries a second of a scan ([record](../bench-results/ann/inner)).

## One byte a value

`Config.Bytes` makes an `Index` or a `Mutable` keep each row in one byte a value and no float32, and `store.OpenBytes` does so for a store (D075). It is for vectors that do not fit in memory otherwise.

| Set | Rows | Values | Memory of an `Index`: float32, bytes | Recall@10 at `ef` 200: float32, bytes | Queries at recall 0.98 over float32's |
|---|---|---|---|---|---|
| sift-128 | 1,000,000 | 128 | 664, 295 MB | 0.9961, 0.9879 | 1.46 |
| ccnews-nomic-768 | 495,328 | 768 | 1,610, 473 MB | 0.9947, 0.9862 | 2.14 |
| simplewiki-openai-1536 | 260,372 | 1,536 | 1,655, 457 MB | 0.9921, 0.9897 | 2.55 |
| ada-002-1536 | 114,386 | 1,536 | 736, 210 MB | 0.9984, 0.9751 | bytes do not reach it |
| laion-clip-512 | 1,000,448 | 512 | 2,212, 686 MB | 0.9152, 0.8759 | bytes do not reach it |

The speeds are of one Intel Xeon at 2.3 GHz, on one thread. On arm64 long vectors gain too, and short ones may lose, by the machine. Over 100,000 vectors of 768 values bytes answered 1.70 to 1.95 times float32's queries in three runs on Neoverse-N2. **Over sift-128 it was 0.76 to 1.07 times**: 0.76 and 0.81 on Neoverse-V3, and 0.89, 1.01 and 1.07 on N2. [Benchmarks](BENCHMARKS.md#one-byte-a-value) has all sets, the ranges, and FAISS beside them.

- **Measure on your own vectors before you choose.** How much the bytes lose hangs on how far apart the scores of the nearest vectors are beside the rounding, which a look at them does not tell. The example below measures it. Use all of your vectors, or as many as you can: few lose less. By inner product it finds 0.920 among the first 3,000 rows of llama-128, and 0.850 among all 256,921.
- **These lose much.** The first figure is of an exact search by the bytes, which tells what the rounding alone costs. The others are of a search at `ef` 200, that of a store.

| Vectors | Exact by the bytes | Search: float32, bytes | Search, 20 hits scored again |
|---|---|---|---|
| OpenAI's ada-002, 1,536 values | 0.976 | 0.998, 0.975 | 0.999 |
| CLIP, laion-clip-512 | 0.948 | 0.915, 0.876 | 0.911 |
| llama-128, by inner product | 0.850 | | |
| yi-128, by inner product | 0.934 | | |
| llama-128 with [the added value](#a-graph-by-inner-product-that-misses), by `L2` | 0.735 | | |
| yi-128 with the added value, by `L2` | 0.866 | | |
| Covertype by `L2`, a table with 10 columns of different units | 0.949 | | |
| The same with each column scaled to standard deviation 1 | 0.985 | | |

- **To get back what the rounding costs**, ask for 20 hits, score them again with your own vectors, and take the best ten. That gave recall@10 to within 0.005 of float32's at `ef` 200 on the eleven sets by cosine and `L2`, and 50 or 100 hits gave at most 0.0002 more. An exact search has 0.989 of the ten nearest of llama-128 among its first 20 and all among its first 50.
- **Scale the columns of a table whose units differ** before you put it in, and each query with the same means and standard deviations. If only the rows are scaled, the neighbors are wrong. If nothing is, the column with the largest numbers decides, with float32 too.
- One value far larger than the others is one cause. That of ada-002 with index 194 is 3.3 times as large as the next, in the median, and one of CLIP 2.5 times ([record](../bench-results/ann/bytes/release/largest.tsv)). The bytes of a vector are 255 steps from its smallest to its largest value, so that one leaves few steps to the rest. Where the first value of each ccnews vector is 5 times as large as the largest of its others, an exact search by the bytes finds 0.966 of the ten nearest by cosine and no longer 0.992. With 10 times it is 0.941, with 30 times 0.841 ([record](../bench-results/ann/bytes/release/outliers.txt)). It is not the only one: in llama-128 the largest is 1.5 times the next, and in agnews-mxbai-1024, which loses little, 2.1 times.
- **Keep your own vectors if you need them again.** The index and the store do not have them. `Vector`, `Get` and `All` return what the bytes stand for, each value within half a step of yours. It stays the same after a save and a load.
- A row takes its values rounded up to a multiple of 4, and 16 bytes more. The links, texts and fields take what they did.
- A score is that of the values that the bytes stand for, the same on every CPU, and a query is rounded in the same way. By `Cosine` a query is scaled to length one first and then rounded, and a row is rounded as you give it. So the cosine of a vector with itself can differ from 1 by a rounding, and by `L2` a hit with score 0 need not have the query's very values.
- A store of one kind is not turned into the other. Put the documents into a new one with their vectors.
- Rows have up to 133,144 values.

`ExampleOpenBytes` in [example_test.go](../store/example_test.go) fills a store of each kind and tells how many of the ten best are the same:

```go
const dim = 64
r := rand.New(rand.NewPCG(1, 1))
vector := func() []float32 { // in place of one of yours
	v := make([]float32, dim)
	for i := range v {
		v[i] = r.Float32() - 0.5
	}
	return v
}
docs := make([]store.Doc, 3000) // take all of yours, or as many as you can
for i := range docs {
	docs[i] = store.Doc{ID: fmt.Sprint(i), Vector: vector()}
}
floats, err := store.Open("floats", dim, hnsw.Cosine)
if err != nil {
	log.Fatal(err)
}
defer floats.Close()
bytes, err := store.OpenBytes("bytes", dim, hnsw.Cosine)
if err != nil {
	log.Fatal(err)
}
defer bytes.Close()
if err := errors.Join(floats.Put(docs...), bytes.Put(docs...)); err != nil {
	log.Fatal(err)
}
same := 0
for range 200 {
	q := vector() // and one of your queries
	want, err := floats.Search(q, 10, nil)
	got, berr := bytes.Search(q, 10, nil)
	if err := errors.Join(err, berr); err != nil {
		log.Fatal(err)
	}
	in := map[string]bool{}
	for _, h := range want {
		in[h.ID] = true
	}
	for _, h := range got {
		if in[h.ID] {
			same++
		}
	}
}
fmt.Printf("%.3f of the ten best are the same\n", float64(same)/2000)
// 0.987 of the ten best are the same
```

## Equal rows

Rows are equal if the metric sees no difference. By `InnerProduct` and `L2` they have the same values, 0 and -0 alike. By `Cosine` rows that differ in length only are equal. Scaling to length one rounds, so there each value may differ by 5e-7 of its size, and rows that are almost that close count as equal too.

One of the equal rows stands in the graph for all, and the others, its copies, are strung to it in a chain (D036). This holds for every way to build or change an index. The measurements are in [copies](../bench-results/ann/copies).

- **The other rows are found as if there were no copies.** In v0.9.0 and earlier copies could hide them at any `ef`.
- **Every copy is found** that belongs among the best k. If more copies tie than `max(ef, k)`, a search returns some of them.
- **At the same `ef` a search goes through more different rows** than in v0.9.0, where copies took places of `ef`. So it takes longer over rows with copies.
- **A search pays for the copies it returns.** It adds them after it has searched the others. For a row held 100,000 times that took 28 µs at k 10 and `ef` 100, against 17 µs without the copies.
- **A search pays for the copies that `skip` leaves out**, since it asks about one after the other until enough are taken. With a `skip` that takes only the last of those 100,000 and the other rows, a search took 0.9 ms. With one that takes the last copy and nothing else it took 5.2 ms, since it then goes through the whole graph.
- **An insert finds an equal row by its values**, in a table that the index keeps, without a search. So it finds one by `InnerProduct` too, where longer rows are nearer to a row than its copies are.
- A row gets a second node in the graph if its slot lives on more layers than the first. For `Cosine`, copies whose lengths are rounded may get a few more. Searches return the copies of each.
- **Deleting a row that has copies** frees a slot at once, and `Deleted` does not count it. The slot freed can be another than the row's own.
- **A row deleted and inserted again** gets a new node beside its deleted one. From the second deleted node on it takes the place of one of them.

**An index built by v0.9.0 or earlier keeps its graph**, in which searches can miss other rows if one row occurs more than M times. From more than 2M copies on, 32 at M 16, its links lead to some rows no more, and only [the ring](#rows-never-found) does.

- For a `Mutable` call `Repair` and then save it, or the next load has the old graph. You need not know whether rows are equal: `Repair` looks for equal ones side by side, inserts every row into a new graph if it finds any, and is an ordinary [repair](#repairs) if not. Searches go on meanwhile and writes wait. The [changelog](../CHANGELOG.md) lists the steps under 0.10.0.
- For an `Index` call `Build` and save it.

**v0.9.0 reads the files of this version**, with nearly the recall of this one. If it inserts, deletes or repairs, it links to copies as to any other row. This version then opens the file as an index without chains, with every label and row in place. `Repair` makes the chains again, and a save keeps them.

**Nearly equal rows are not copies**, such as one text with two dates or one product in ten sizes ([near-copies](../bench-results/ann/near-copies)).

- **With a filter that takes one row of a group, a search for that row finds it**, as where each belongs to another customer. At the worst 2 of 1,000 such searches missed it ([rounds.txt](../bench-results/ann/ring/rounds.txt)). In v0.12.0 and earlier 26% to 32% of such searches missed their row in groups of 300.
- **Without a filter a group larger than `ef` fills its places.** A search can then miss the rows beside the group, and some of its own. Where 100 groups had 300 rows each, searches with `ef` 100 for themselves missed 2,509 of 49,900 rows after a build, and 3,738 after ten rounds that deleted a tenth and inserted it again. In v0.12.0 it was 10,833 and 21,963. In groups of 100 it was 125 of 29,900, against 1,766. Let `ef` be larger than the largest group, or index one row for the group and keep the others beside.
- **More of a group takes more places.** Recall@10 of other queries beside the groups of 300 is up to 0.013 lower than in v0.12.0 at the same number of distances ([tables](../bench-results/ann/ring/tables.md)).

## Rows never found

Every row is in reach, whatever the rows are and whatever was inserted and deleted: a search with `ef` at the number of rows returns all of them, and one with a filter that leaves fewer rows than `ef` returns all of those (D056). With a usual `ef` a search can miss a row among many that are nearly equal to it, as in any index, and seldom one that has no such neighbors ([how many, and what helps](#what-a-search-finds)). In v0.12.0 and earlier pruning could remove every link to a row, and then no search through the graph returned it, whatever `ef`. hnswlib and faiss prune in the same way. This version makes the same graph, and has all nodes on a ring beside it. Where the links may not lead from each node to every other, searches go along the ring too.

- **An index or a [store](#store) of an earlier version finds these rows once it is opened.** It need not be repaired, built or saved. They are at most a few in 10,000 in most sets, a sixth to a fifth of all rows where 100 groups of 300 are nearly equal, and by `InnerProduct` more than a third of 20,000 rows whose lengths span a factor of 10. Of 3,000 one-hot rows `L2` lost 2,943 ([near-copies](../bench-results/ann/near-copies)).
- **With a usual `ef` most of them are found too**, for each has a place on the ring where a search for it passes by. Of those 3,000 one-hot rows a search with `ef` 100 for themselves missed 105 to 175, of 49,900 rows with 100 groups of 300 2,509, where v0.12.0 missed 10,833 ([tables](../bench-results/ann/ring/tables.md)).
- **Among more nearly equal rows than `ef` a search does not find a certain one.** Of one row and 10,000 near copies of it, with 384 values by `Cosine`, a search for themselves missed 96% at `ef` 100 and 78% at `ef` 2,000. In v0.12.0 it was 98% at both. With `ef` at the number of rows it missed none, where v0.12.0 still missed 98% ([copies.txt](../bench-results/ann/ring/copies.txt)). What such a search returns are other near copies. If you need the one, give it a field to filter by, or raise `ef` above the number of near copies.
- **By `InnerProduct` rows that are far shorter than those around them** can be missed with a usual `ef`: where only the ring leads to one, a search looks at it only while it has fewer than `ef` results. Such rows are seldom among the best, also for themselves.
- **Inserts and deletes since the last [repair](#repairs) can cut off rows that have no such place yet.** Searches with a large `ef` or a filter come to them, and others can miss them until the repair, which runs by itself after a tenth was deleted. In an index that only grows a save and a load finds them places: of 49,900 rows in groups a search for themselves missed 2,691 before, and 2,509 after.
- **While rows are inserted this does not hold for a search that runs meanwhile.** It can miss a row that was there before, in v0.12.0 too, since the links to it can move behind the search. Beside an insert that ran freely none of 758,000 to 938,000 searches did, for each of M 2, 3, 4, 8 and 16 ([beside.txt](../bench-results/ann/ring/beside.txt)). It was seen only where a test stopped a search and inserted several rows before it went on.
- **Scores that are NaN end a search early**, as in v0.12.0, and rows can be missed then. A finite row gives them only by `InnerProduct`, if it is so long, above about 1e19, that products overflow. A store takes no such row.
- **Where no row was cut off** nothing changes but amid a [repair](#repairs): searches go by the graph alone, with the hits and the speed of v0.12.0. So it is in most sets. Where fewer than 1% were, a search takes up to 1.032 times as long, and where 4.8% of 100,000 random rows were 1.07 to 1.10 times. Where all rows are at one distance it takes far longer: 2.3 ms among 4,000 one-hot rows at `ef` 100, where v0.12.0 took 0.025 ms and found nearly none of them ([costs.txt](../bench-results/ann/ring/costs.txt)).
- **The ring takes** 4 bytes a slot in a `Mutable`, and 4 bytes a row in an `Index` that needs it. No file holds it: a load makes it. On 42 inputs that takes up to 0.52 µs a row where the links lead to all, and up to 4.26 µs where they do not. On one more, 50,000 rows of 3,072 values around one, it took 4.5 µs, and 5.1 to 5.9 on another machine (D060). For 1,000,000 rows of sift `View` takes 0.8 s, for 499,000 rows of which the links lose every sixth 0.6 s ([costs.txt](../bench-results/ann/ring/costs.txt)). `NewMutableFrom` copies the ring of its `Index`.
- **`Reachable`** and **`Unreachable`** tell which rows no search can return. Since v0.13.0 there are none, whatever version built the index. Both are deprecated: `Check` verifies it.
- **None lost** does not say that searches find the best rows. That is the recall on your own queries, against a scan with `vec.Dot32Rows`.

## Index

`Build` makes an `Index`, and `Read` and `View` load one. It takes no inserts or deletes: `NewMutableFrom` makes a [Mutable](#mutable) of it. Any number of goroutines may search it at once.

- `Build(data, dim, cfg)` keeps `data` without copying it, as `Read` and `View` do, but for an index with [`Bytes`](#one-byte-a-value), which needs it no more. With `Workers` 1 or less the same rows and `Config` give the same graph. With more, the graph can differ each time. A row with a NaN or infinite value is an error that names the row, the dimension and the value (D027).
- `Search(q, k, ef, skip)` returns the best k of the nodes it finds, ties to the lower ID. `ef` is the size of the result list of the search on layer 0, raised to k if it is smaller. A larger `ef` is slower and finds more of the true neighbors. The search goes through the nodes that `skip` leaves out, so it computes more the more they are. See [Queries](#queries).
- `SearchFiltered(q, k, ef, allowed)` is under [SearchFiltered](#searchfiltered).
- `SearchFunc(dist, ef, skip)` searches by a distance the caller gives, such as one over [codes of the rows](#vec). It returns up to `ef` nodes, nearest first, each scored −dist. With `ef` at least the node count it returns every node that is not skipped and that its layer-0 search can reach from where it starts, whatever the distance, as long as that is never NaN (D011).
- `StronglyConnected()` is deprecated: since v0.13.0 it is always true, and `Check` verifies it. A search on layer 0 can come from every node to every other, along [the ring](#rows-never-found) where it is needed, so a `SearchFunc` with `ef` at the number of nodes returns all of them.
- `Reachable()` is deprecated: since v0.13.0 it marks every node, and `Check` verifies it. See [Rows never found](#rows-never-found).
- `WriteAligned(w)` saves the graph for `View(buf, data, dim)`, and `WriteFile(path, x.WriteAligned)` does so to a file: see [Files](#files).
- `WriteTo(w)` saves an inner-product graph for `Read(r, data, dim)`: see [Files](#files).
- `Check()` verifies the graph. `Read` and `View` run it before they return.
- `Len()` returns the number of nodes.
- `Params()` returns M and the efConstruction of the build.
- `Dim()` returns the number of values in a row, which a query must have.
- `Metric()` returns what the graph ranks by.

### Queries

These rules hold for `Index` and `Mutable`.

- A hit is a `vec.Hit`, of an `ID` and a `Score`. A search returns none for an empty index or k <= 0.
- `Search` and `SearchFiltered` return an error for a query whose length is not `Dim()`, for one with a NaN or an infinite value, and for one of a Euclidean length above 1e18. By `Cosine` a length below 1e-18 is an error too, as that of a query of zeros is. The error says what the query has and what the index takes. An empty index refuses the same queries.
- `InnerProduct` and `L2` take rows of any length, and one longer than 1e18 can still score infinite or NaN: the row 2e38 and the query 2 have an infinite product.
- These, and the errors of [`allowed`](#searchfiltered), are the only ones. So a service whose clients send the queries answers 400 to each, and package `store` passes them on (D087).
- The check takes one inner product of the query with itself. A search took 0.996 to 1.011 times as long as without the check in twelve cases, where the version before beside itself gave 0.988 to 1.008, and one within 10 allowed rows 1.02 to 1.07 times ([query-check](../bench-results/ann/query-check)).

### SearchFiltered

`allowed` lists the IDs a hit may have, in increasing order, such as the rows of one tenant or category. A list that is not increasing is an error, and for an `Index` so is an ID that is no node.

- **Up to sqrt(n·max(ef, k)·M) allowed nodes**, n being the node count, it scores each one and returns their exact top k, ties to the lower ID, whatever `ef`. With `Bytes` that is by the scores of the bytes. An empty list costs nothing.
- **Above that limit** it returns what `Search` returns with the other nodes skipped (D024).

The limit is where the two compute about as many inner products on uniform synthetic rows with allowed nodes drawn at random. A search with a skip function computes more the fewer nodes are allowed, up to one for every node it reaches when none is. On clustered rows it is cheaper, and the counts meet at about 0.6 of the limit. Above the limit, a filter whose nodes lie far from the query costs more, up to one inner product per node.

Each call passes over `allowed` once to check its order. Above the limit it finds each node the search reaches in `allowed` by binary search.

## Mutable

A `Mutable` is a graph over slots. Each row takes a slot, under a label the caller chooses. A deleted node stays in the graph until a repair removes it (D019, D021).

```go
rows, q := []float32{2, 0, 0.8, 0.6, 0, 5, -1, 0}, []float32{2, 1}
m, err := hnsw.NewMutable(2, 8, hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: runtime.GOMAXPROCS(0), Metric: hnsw.Cosine})
if err != nil {
	log.Fatal(err)
}
for i := range 4 {
	if err := m.Insert(int32(10+i), rows[2*i:2*i+2]); err != nil {
		log.Fatal(err)
	}
}
if err := m.Delete(11); err != nil {
	log.Fatal(err)
}
hits, err := m.Search(q, 2, 100, nil)
if err != nil {
	log.Fatal(err)
}
for _, h := range hits {
	fmt.Printf("label %d, cosine %.2f\n", h.ID, h.Score)
}
fmt.Printf("%d live, %d deleted, %d slots\n", m.Len(), m.Deleted(), m.Cap())
// label 10, cosine 0.89
// label 12, cosine 0.45
// 3 live, 0 deleted, 8 slots
```

- `NewMutable(dim, capacity, cfg)` makes an empty index and allocates all its slots.
- `NewMutableFrom(idx, capacity, cfg)` copies a built index's graph link for link and its rows, row i under label i. `cfg` is the `Config` it was built with. The index stays valid, also over a mapped file. On 100,000 rows of 100 values this took 0.07 to 0.13 s, where an `Insert` per row took 53 to 70 s, in one run on 4 cores under a load of 17 to 24 (D031; [mutable-from](../bench-results/ann/mutable-from)).
- `Grow(capacity)` adds slots and keeps every slot as it was. The grown index equals the one made with that capacity from the start that ran the same inserts, deletes and repairs, including a repair that an insert into the full index ran (D032).
- `Insert(label, row)` copies the row into the lowest freed slot, or else the next unused one, and links it as `Build` would. In a freed slot, and while a repair has not freed its slots yet, it selects up to 2M neighbors on layer 0, where `Build` selects M (D021, D077). It refuses a label that is live and a row that `Build` would refuse, and then changes nothing. With no slot left it repairs the graph if any node is deleted, and is an error if none is.
- `InsertAll(labels, rows)` inserts many rows, one per label, in one slice as `Build` takes them, on the goroutines that `Config.Workers` or `ReadMutable` was given (D067). The graph is about as good as the one that an `Insert` per row gives, and not the same. It does not depend on the number of goroutines, but on how the rows are divided into calls. If `Insert` would refuse one of the rows, for its values, its label, one given twice, or because no slot is left for it, the call returns the error of the first such row and none of the rows is in the index.
- `Delete(label)` marks the label's node deleted. Searches go through it and never return it. Once deleted nodes reach the repair share, this `Delete` begins a [repair](#repairs), and those after it go on with it.
- `SetRepairShare(share)` sets that share of the nodes in the graph, 0.1 by default. With 0, only `Repair` and an insert that finds no free slot repair, and a repair under way stands still.
- `Repair()` takes all deleted nodes out at once, and ends a repair under way. Where no row is deleted it does nothing. An index of v0.9.0 or earlier with [equal rows](#equal-rows) side by side it builds anew.
- `Search(q, k, ef, skip)` returns labels, and `skip` is given labels. Hits that tie go to the lower slot, which can hold the later insert once a repair has freed slots.
- `SearchFiltered(q, k, ef, allowed)` takes labels and leaves out those not live. Its [limit](#searchfiltered) counts the nodes in the graph, live and deleted, and labels that are not live count toward it.
- `Vector(label)` returns a copy of a live label's row as it was inserted. A deleted or unknown label is an error, as in `Delete`.
- `Labels()` returns the live labels in increasing order, as `SearchFiltered` takes them.
- `Len()` returns the number of live labels.
- `Deleted()` returns the number of deleted nodes that no repair has removed yet. A deleted row that has [copies](#equal-rows) leaves none.
- `Cap()` returns the number of slots.
- `Dim()` returns the number of values in a row, which a query must have.
- `Metric()` returns what the index ranks by.
- `Unreachable()` is deprecated: since v0.13.0 it is always 0, and `Check` verifies it.
- `Check()` verifies the graph and the state of every slot. `ReadMutable` runs it before it returns.
- `WriteTo(w)` saves the index, `WriteFile(path, m.WriteTo)` to a file, and `ReadMutable(r, workers)` loads it: see [Files](#files).

Labels are int32. The same inserts and deletes give the same graph, on any number of workers.

### Who waits for whom

Inserts, deletes, repairs and `Grow` run one at a time, and wait for a whole call of `InsertAll`. Searches run at the same time as each other and as all of these, except where this table says (D026):

| Writer | Searches wait | Saves wait |
|---|---|---|
| `Insert` | only if the row becomes the entry point | for the whole insert |
| `InsertAll` | as above, for that row alone | for a round of up to 128 rows |
| `Delete` | only if the row has [copies](#equal-rows) | while it marks its node and does its part of a repair |
| a repair | a few times until the searches under way have ended | for a part of it, up to 10 ms of one core |
| `Grow` | while it swaps the larger arrays in | while it swaps the larger arrays in |

`Check` and `Unreachable` wait as saves do. The other methods that read the index wait as searches do.

`WriteTo` copies the links and the slots' state first, then writes them and the rows. Inserts, deletes, the parts of a repair and `Grow` wait for the copy, and so does a search that is queued behind one of them that waits for searches: 3 to 20 ms for 125,000 slots at M 16, on a 4-core 2.1 GHz Xeon ([save-wait](../bench-results/ann/save-wait)). The longest search beside 144 saves there took 8.5 ms, with two goroutines searching 100,000 rows of 384 values at `ef` 100. An insert that overwrites a row not yet written keeps the old row for the save.

**The longest `Insert`**, but for one that runs a repair, is among rows that are all at one distance from each other, as one-hot rows are, since every list there is full. While searches go along [the ring](#rows-never-found) an insert searches a place on it as well, with a result list of 64. On one-hot rows in five rounds of deletes and inserts the longest `Insert` took 2.0 ms with 800 rows and 6.1 ms with 3,000 at M 16 and `EfConstruction` 200, and 11 ms and 44 ms at M 32 and 500, in the median of ten runs. With v0.12.0 it took 1.6, 6.4, 11 and 45 ms ([pauses.txt](../bench-results/ann/ring/pauses.txt)). With a small M and `EfConstruction` the ring takes a larger share: with 4 and 10 the `Insert` in the middle took up to 4.95 times as long, 0.21 ms for 0.04, among 30,000 rows of 1,536 values around one ([inserts.txt](../bench-results/ann/ring/inserts.txt)).

A goroutine that inserted without pause left three searching goroutines 0.67 to 1.07 of the searches per second they had with no writer. Beside one that inserted into another index they had 0.61 to 0.78. That is from six runs on an index that started with 100,000 rows of 128 values at M 16, on a 4-core 2.3 GHz Xeon under a load of 13.5 to 24.2 ([insert-wait](../bench-results/ann/insert-wait)).

### Repairs

A repair relinks the neighbors of the deleted nodes and frees their slots, which later inserts take (D021). By `Cosine` and `L2` these neighbors keep the links that they have to other nodes that stay, as far as a list has room (D115). It goes on in parts, so that no write waits for all of it but an insert that finds no free slot (D077).

- The `Delete` that reaches the share begins it, over the nodes deleted by then. Every eighth `Delete` after that does a part: new lists for 128 nodes, about 3 ms of one core, on `Workers` goroutines. With the default share it ends after a fifteenth as many deletes as there are slots, and after up to a third as many where the links lead to hardly any row, as among one-hot rows. The nodes deleted meanwhile are left for the next one.
- An insert amid a repair links to none of the nodes that the repair takes out. It first gives the nodes that it links to their new lists, up to 32 of them.
- Only deletes go on with it. If they stop amid a repair, it stands still: the deleted nodes stay in the graph, and searches go along [the ring](#rows-never-found). With 1,000,000 rows searches then ran at 0.79 to 0.90 of their rate before the writes, and at 0.87 to 1.00 where a repair had run at once ([write-wait](../bench-results/ann/write-wait), `runs.txt` and `runs-grow.txt`).
- An index saved amid a repair loads as any other, also in earlier versions. Of the nodes that the repair takes out its file has only those that others still link to, as deleted rows, and the rest are free slots. So the next repair begins later, and the graph differs from that of the index that went on (D077).
- A row that was deleted twice before such a save and is inserted again after the load can take the place of one of these deleted rows. In a few cases a search for it then misses it: 4 of 54,000 with M 8 and `ef` 50, and 7 in v0.12.0 ([versions.txt](../bench-results/ann/write-wait/versions.txt)).
- It needs 4 bytes a slot while it finds out whether the links lead to all rows, and no copy of the graph.
- `Repair()` does all of it at once, on `Workers` goroutines, and writes wait for it. So does an insert that finds no free slot: 0.8 s with 60,000 rows of 128 values on 4 cores of an Intel Xeon at 2.1 GHz. While rows were replaced, each deleted and another inserted, one by one or 1,000 at a time, that came with 1.12 slots for each live row, and with 1.15 and more it did not ([slots.txt](../bench-results/ann/write-wait/slots.txt)). Among 3,000 one-hot rows, to which the links hardly lead, it still came with 1.25, and not with 1.3 to 1.5. So make 1.25, or 1.5 for such rows, and more with a larger share. Package `store` gets more slots before it runs out.

What deletes and inserts in freed slots do to recall is under [Measured](#measured).

### Memory

- A `Mutable` takes the memory of all its slots when it is made, 4 bytes each of them for the [ring](#rows-never-found), but for the table that finds equal rows. That takes 12 to 16 bytes a slot: 4 for the hash, 4 for the next row of a bucket, and 4 to 8 for the buckets, whose number is a power of 2. `ReadMutable` makes it beside its other work, and in an index that was not loaded the first insert does: 41 ms for 50,000 rows of 384 values. `Grow` keeps it (D079). A store of 1,000,000 documents of 128 values has 942 MB in use after `Open`, 20 MB more than before the table was made there, and `Open` takes as long ([open](../bench-results/ann/write-wait/open.txt)).
- While `Grow` copies, the process holds the old arrays and the larger ones.
- `WriteTo` copies the links and the slots' state and not the rows: 18 MB for 125,000 slots of 384 values, whose file has 210 MB (D025).
- `ReadMutable` allocates each array once when it is given the `*os.File` itself, whose size it can read. From another reader the arrays grow as they are read (D025).

## Files

| Written by | Read by | First bytes | Metric | Holds |
|---|---|---|---|---|
| `Index.WriteAligned` | `View` | `vecindex-hnsw-3\n` | inner product | the graph and the rows' CRC-32 |
| `Index.WriteAligned` | `View` | `vecindex-hnsw-4\n` | `L2` or `Cosine`, recorded | the graph and the rows' CRC-32 |
| `WriteAligned` of v0.2.0 to v0.6.0 | `View` | `vecindex-hnsw-2\n` | inner product | the graph |
| `Index.WriteTo` | `Read` | `recserve-hnsw-1\n` | inner product | the graph |
| `Mutable.WriteTo` | `ReadMutable` | `vecindex-mutable-1\n` | inner product | graph, rows, slots and a CRC-32 of the file |
| `Mutable.WriteTo` | `ReadMutable` | `vecindex-mutable-2\n` | `L2` or `Cosine`, recorded | graph, rows, slots and a CRC-32 of the file |
| `Index.WriteAligned` with `Bytes` | `View`, with nil for the rows | `vecindex-hnsw-5\n` | any, recorded | the graph, the rows in bytes and a CRC-32 of the file |
| `Mutable.WriteTo` with `Bytes` | `ReadMutable` | `vecindex-mutable-3\n` | any, recorded | as above, with the rows in bytes |

v0.8.0 and earlier refuse `vecindex-hnsw-4` and `vecindex-mutable-2`, and versions before 0.15.0 refuse the files of `Bytes`.

**An `Index`'s file does not hold the rows**, but for one with [`Bytes`](#one-byte-a-value). `Read` and `View` need the rows the graph was built over.

- `View` compares the rows' CRC-32 with the file's and returns an error if they differ, as for the same rows in another order or with one value changed. A `vecindex-hnsw-2` file has no checksum and is viewed without this check. The CRC-32 of `vecindex-hnsw-3` and `-4` is of the rows alone. A changed header goes unseen where it fits the rest, such as another metric in a `vecindex-hnsw-4`. That of `vecindex-hnsw-5` is of the whole file, so any changed byte is an error.
- `Read` checks only the count and the dimension of the rows: the format of `WriteTo` is pinned and has no room for a checksum or a metric. `WriteTo` returns an error for an `L2` or `Cosine` index and for one with `Bytes`.
- `Read` and `View` accept a row with a NaN or infinite value, which `Build` took up to v0.8.0. Searches that reach such a row score NaN or infinite (D027).

**`View` uses the buffer in place**, without reading it into the heap. The buffer can be a file mapped into memory, for example with `syscall.Mmap`.

- The buffer must start at a multiple of 4, as a mapped file does. It must stay mapped and unchanged while the index is in use.
- **When to unmap.** Once no search runs in the index and none will begin, and no `Mutable` is being made of it. The index does not tell when that is: count the searches, or take an `RWMutex` that each search holds for reading. A search in a file that is unmapped crashes the process. Hits are copies and stay valid. Without a map none of this is needed: read the file into a slice, and the garbage collector frees it with the index.
- **The rows** of an `Index` are yours to save, in the order of the build. `binary.Write(w, binary.LittleEndian, rows)` writes them and `binary.Read` reads them back, each through a `bufio`. Save rows and graph as two files of a new directory and rename that, so that both change at once. A [`Mutable`](#mutable) or a [store](#in-a-service) spares you this.
- Truncating a mapped file that is in use can crash the process. Replace a file by writing a new one and renaming it.
- `View` reads the levels, the offsets and every list before it returns, to check them.
- `View` needs a little-endian CPU.
- `View` checks that the graph is well formed, and has no checksum of it but for a `vecindex-hnsw-5`. With one bit of a file changed at random it opened 978 of 1,500 files; `ReadMutable` opened none ([copies](../bench-results/ann/copies)). A changed link costs recall without an error, so keep a checksum of the file where it can be damaged.
- A viewed graph gives the same hits as the graph it was written from, also along the ring, and writes the same `WriteTo` file. A test does this from a file mapped read-only on Linux.

**A `Mutable`'s file holds everything**, so a restarted service does not insert its rows again.

- As long as the links lead to every row, and if no [repair](#repairs) was under way at the save, the loaded index gets the same graph as the saved one by the same later inserts and deletes, and saves the same bytes. Its hits are the same too, but for a small `ef` while a repair is under way. Otherwise the [ring](#rows-never-found), which a load makes anew, leads another way: a repair can stop elsewhere and leave another graph, and a search with a small `ef` can return other rows than before the save. An `Index` returns the same hits in every case.
- A file that is cut, extended or changed is an error (D025).
- The file holds every slot, used or not, so it is as large as the index in memory.
- The file does not record the seed. A loaded index grows with the levels of `Seed` 0 (D032).

**`WriteFile(path, write)` replaces a file** by what `write` writes, such as `m.WriteTo` (D088). At any moment, also after a kill or a power cut, `path` has the old file or the new one, whole.

- It writes a new file beside the old one, syncs it to the disk, renames it to `path` and syncs the directory. On Windows it leaves the last step out.
- The file keeps the permissions of the old one. A new one gets those of `os.Create`, so a program of another user can read it where the umask allows that. The new file has these permissions from its first byte on.
- It belongs to who runs the program, not to the owner of the old one. What root saves with the permissions 0600 a service under another user can then no longer read.
- If it fails, it removes the new file. A kill can leave one, named `path`, `.tmp` and a number, which you may delete.
- A symbolic link at `path` is replaced by the file. The one that it led to stays as it was.

**Log the writes between saves**, or a crash loses them. Package [store](#store) does.

## vec

- `Dot32`, `L2Sq32` and `Dot` add in a fixed order that their comments define. In Go, in AVX2 and FMA assembly, in NEON assembly and, but for `Dot`, in AVX-512 assembly they equal that definition to the bit. So the hits and files do not depend on the CPU. The form is chosen when the program starts: AVX-512 on Intel's CPUs from Ice Lake on and AMD's from Zen 4 on, AVX2 on other CPUs that have it (D045), and NEON on arm64 (D063).
- `Dot32Rows` and `L2Sq32Rows` equal `Dot32` and `L2Sq32` on every row.
- `Normalize` scales rows to unit length in place.
- `FitInt8`, `Encode`, `Query` and `DotInt8` are an int8 code of the rows, for `SearchFunc` (D009). `DotInt8` is the exact sum wrapped into int32.
- `DotBytes` and `DotBytesRows` are the inner product of rows of one byte a value, from -127 to 127, summed in int32. The codes of `Encode` can be -128 and are not for them (D074). They have AVX2 and NEON assembly and Go code, with the same results.
- `SignBits` and `Hamming` are a binary code (D010).
- `Matrix.TopK` never returns row 0: it searches IDs 1 and up.

## What stays the same to the bit

- The float32 search and the `WriteTo` format, since v0.1.0. A hash test pins one configuration: a graph over 5,000 fixed vectors at M 16, efConstruction 200 and seed 1, built on one goroutine, its file and the hits of 100 queries in six search settings (D006).
- The `L2` graph, its files and its hits, by a second hash test (D029), and those of `Cosine` by a third (D035). The links of that `L2` graph do not lead to 44 of its 5,000 rows, so the test pins the hits by the links alone and those along the ring too (D056).
- The graph of `Build` on one goroutine and that of a `Mutable` that inserted the same rows in order by `Insert` (D019).
- The graph, the file and the hits after the same calls of `InsertAll`, `Delete` and `Repair`, on any CPU and any number of goroutines. A hash test pins them by each metric, by `InnerProduct` on 1, 2 and 7 goroutines (D067). To save an index and load it is such a call too, if a [repair](#repairs) is under way (D077) or the links do not lead to every row.
- The same for rows in [bytes](#one-byte-a-value), on any CPU, by hash tests of their own (D075).
- Since v0.10.0 a graph over rows of which some are [equal](#equal-rows) differs from that of earlier versions (D036). Over other rows it is the same.
- The graph and the files of every index by `InnerProduct` are those of v0.12.0, whatever the rows are, after the same calls of `Insert`, `Delete` and `Repair`, once a repair under way has ended and as long as no insert came amid one. A file saved amid a repair is another. With `SetRepairShare(0)` from the start none is ever left under way (D077). By `Cosine` and `L2` that holds until the first repair, which keeps more links since v0.14.0 (D115). A store has another graph than in v0.12.0 where a `Put` had several documents (D068), and once a tenth was replaced. Hits differ only in an index whose links do not lead to every row. Over the runbook of `ci-stream.tsv`, where inserts come amid repairs, recall@10 is 0.0018 higher in the mean at `ef` 10 and 0.0009 at `ef` 40, and at a single step up to 0.0125 lower or 0.0115 higher.

CI runs these tests on amd64, with AVX-512 where the machine has it and with the Go code, and on arm64 with NEON and, on Linux, with the Go code. On a machine with AVX-512 the hash tests run with AVX2 as well. `TestMutableInsertsEqualBuild`, which covers the third point, runs with AVX2 only where a job gets a machine without AVX-512.

## Measured

**Search speed.** [BENCHMARKS.md](BENCHMARKS.md) holds the protocol and every point, on one thread at M 16 and 32: v0.11.0 on two rented servers, on three inner-product datasets and one by L2, and earlier versions on a laptop. The figures do not carry to other CPUs. hnswlib's times include its calls from Python, as in ann-benchmarks. The data: SIFT descriptors (Jégou, Douze and Schmid, 2011), CC0; GloVe (Pennington, Socher and Manning, 2014), PDDL; New York Times articles from the UCI Machine Learning Repository's Bag of Words data (Newman, 2008), CC BY 4.0, as ann-benchmarks' nytimes-256-angular; Yandex Text-to-Image, via VIBE, CC BY 4.0. `Cosine` against `InnerProduct` is in [bench-results/ann/cosine](../bench-results/ann/cosine).

**Recall with int8 codes.** On FiQA's 57,638 documents, with int8 codes steering the search and every candidate rescored exactly, recall@10 is 0.9259 at `ef` 40 and 0.9921 at `ef` 200, against 0.9265 and 0.9921 by float32 ([retrieval-lab](https://github.com/sHyanorn/retrieval-lab) with v0.3.0, Pyserini's BGE-base-en-v1.5 vectors, one graph).

**The wrong metric.** On 5,000 rows whose lengths run from 0.1 to 10, an `L2` graph finds 0.999 of the 10 nearest rows by Euclidean distance at `ef` 100, and an inner-product graph 0.017 (D029).

**Rows deleted and inserted again** ([reinsert](../bench-results/ann/reinsert), D021). A row in a freed slot selects more neighbors, so the graph gains links. After 20 rounds that delete 5% of 20,000 synthetic rows and insert them again, a search at `ef` 40 computes 19% more distances than over the rows inserted once. Its recall@10 is 0.9196 against their 0.8799, and within 0.006 of theirs at the same count of distances. On glove it is 0.7918 against 0.7716, with 11.8% more distances.

**Streaming recall** ([stream-wikipedia-1M](../bench-results/ann/stream-wikipedia-1M), D022). On the NeurIPS'23 streaming track's wikipedia-1M runbook at `ef` 40, recall@10 is 0.8367 to 0.9150 per search step and 0.8385 at the end, against 0.8494 for a static build of the same rows.

| On that runbook | Mean recall@10 of 100 searches | Time, first machine | Time, second machine |
|---|---|---|---|
| vecindex, `ef` 40 | 0.8502 | 1,510 s | 1,289 s |
| hnswlib 0.9.0, `ef` 40 | 0.8506 | not run | 3,555 s |
| diskannpy 0.7.0, search complexity 40 | 0.8635 | 1,178 s | 1,312 s |
| diskannpy 0.7.0, search complexity 100 | 0.9432 | 1,403 s | 1,540 s |

Each ran once per machine. The runs used the code before D021's amendment of 2026-12-20. `annbench stream` in `bench/` runs such a runbook (D020).

## Tests

```bash
go test -race -timeout 45m ./...
GODEBUG=cpu.avx512f=off go test ./...   # vec's AVX2 assembly in place of AVX-512
GODEBUG=cpu.avx2=off go test ./...   # vec's Go kernels in place of the amd64 assembly
GODEBUG=cpu.asimd=off go test ./vec ./hnsw   # and in place of the arm64 assembly; Go warns of the option
go test -run '^$' -bench . -benchmem ./vec
test -z "$(gofmt -l .)" && go vet ./...
```

CI runs them on Linux on amd64 and arm64, macOS on arm64 and Windows on amd64, each with Go 1.27.5 and Go 1.26. It also requires recall and returned IDs on synthetic sets to equal the committed files `ci-recall.tsv`, `ci-recall-l2.tsv` and `ci-stream.tsv` in `bench-results/ann` (D012, D020, D029). The comment of each test says what it checks.
