# Package store beside chromem-go (D039, D040, D041)

100,000 documents put into package `store` and into [chromem-go](https://github.com/philippgille/chromem-go) v0.7.0, opened again and searched. Both keep IDs, texts, fields and vectors in memory and on disk. chromem-go compares a query with every document, on all cores, and `store` searches an HNSW graph, one query on one core. chromem-go does not sync what it writes, and `store` syncs each `Put` before it returns.

Machine: a cloud machine with 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.10GHz", 16.1 GB, Linux 6.18.44-fc-v5705, go1.27.5, with nothing else running but light editing. Each step is a process of its own, and three rounds alternate between the two. A range is the lowest and the highest of the three.

The documents are consumer complaints: texts cut at 500 characters, three fields, and vectors of 384 values from all-MiniLM-L6-v2, 82,456 of them different and the largest group 572. 1,000 others are the queries, 200 for chromem-go. `docs.py` makes them. SHA-256 of `docs.jsonl` 5b002d4333131bbc8144b8772a0e0a22b902c1de7b80d156cf5976151e00e42b, of `rows.f32` ae73c9ec468b6b3ef968b06b11eb0a211f283a5bcfe713e50e6c35b74432a751, of `q.f32` 7967053752d99d5523f73d16c53f6b709cb0fb28ef3aff4df8d3ef9e78290673.

## Since a Put works on all cores

`versions.tsv`, by `versions.sh`, on 2026-12-27: v0.11.1, 0.12.0 (711660e), d4469b9, whose `Put` inserts on all cores (D068), and chromem-go took turns over three rounds, with nothing else running. The machine has 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.10GHz" (family 6, model 207), 16 GB and go1.27.5. It is another than those of the sections below, so times compare within this table alone. 1,000 documents are in each `Put`.

| | d4469b9 | 0.12.0 | v0.11.1 | chromem-go |
|---|---|---|---|---|
| Put 100,000 documents | 23.9 to 26.6 s | 43.5 to 47.0 s | 46.3 to 48.3 s | 1.8 to 1.9 s |
| Open after a `Close` | 0.67 to 0.68 s | 0.61 to 0.64 s | 0.60 to 0.63 s | 3.4 to 3.5 s |
| Files after a `Close` | 248 MB | 266 MB | 266 MB | 295 MB |
| Resident memory after opening | 346 to 356 MB | 368 to 374 MB | 369 to 383 MB | 481 to 502 MB |
| A search without a filter, median | 0.91 to 1.01 ms | 0.93 to 0.99 ms | 0.92 to 1.00 ms | 59 to 62 ms |
| Recall@10 of these | 0.9956 | 0.9955 | 0.9955 | 1 |

These documents gain less than the rows of sift, which take a third of the time ([fill](../fill)). Many are nearly equal, and the links of the index do not lead to all of them. Each that they cut off gets a place on the ring, on one core: that is 10.8 of the 25.2 s of a run (`place` in `profile.txt`, the lines on hnsw and store of `go tool pprof -top -cum` for `-step put -prof`).

All that follows was measured on 2026-12-23, before that change and on other machines.

## Where chromem-go is better

| | store | chromem-go |
|---|---|---|
| Put 100,000 documents, 1,000 at a time | 70 to 83 s | 2.7 to 4.7 s |
| Put them one by one | 155 to 165 s | 7.3 to 10.6 s, without syncs |
| Live heap after opening them | 319 MB | 255 MB |
| Resident memory after a kill and an `Open` | 630 to 631 MB | 468 to 482 MB |
| Open after a kill amid the puts, about 10,000 writes to replay | 9.8 to 12.1 s | 4.8 to 6.8 s |
| Recall@10 without a filter | 0.9955 | 1 |

## Where store is better

| | store | chromem-go |
|---|---|---|
| Open after a `Close` | 0.8 to 1.1 s | 5.2 to 7.6 s |
| Resident memory after that | 367 to 380 MB | 466 to 482 MB |
| Files | 3, 266 MB | 99,998, 295 MB and what the file system rounds up |
| Documents there after opening | 100,000 | 99,997 |
| Searches of 2 clients in 20 s | 37,840 to 47,421 | 400 to 552 |
| The same beside a client that replaces documents | 21,091 to 31,962 | 326 to 466 |
| Documents replaced meanwhile | 8,524 to 11,826 | 163 to 233 |

chromem-go names a document's file by the first 4 bytes of the SHA-256 of its ID. The 100,000 IDs give 99,997 names, so three documents overwrote others and were gone after opening, without an error.

## One search for ten documents

The median of a client's searches in ms, and searches per second of 4 clients at once:

| Filter | Documents | store, ms | chromem-go, ms | store, per s | chromem-go, per s | store, recall@10 |
|---|---|---|---|---|---|---|
| none | 100,000 | 1.2 to 1.5 | 55 to 83 | 2,794 to 3,057 | 26 to 27 | 0.9955 |
| the most frequent product | 50,924 | 1.9 to 2.3 | 98 to 135 | 1,190 to 1,544 | 22 to 26 | 0.9967 |
| state CA | 11,168 | 3.4 to 4.3 | 82 to 118 | 890 to 1,163 | 29 to 44 | 1 |
| product Mortgage | 4,695 | 1.4 to 2.3 | 79 to 122 | 2,444 to 5,209 | 32 to 41 | 1 |
| both of these | 668 | 0.2 to 0.3 | 75 to 112 | 9,541 to 14,991 | 34 to 55 | 1 |
| state WY | 60 | 0.01 to 0.02 | 74 to 109 | 117,459 to 195,959 | 35 to 53 | 1 |

`ef` is 200, the default. A filter that takes up to about 18,000 of these documents is answered by scoring each of them, so a filter for 11,168 costs more than none.

## The longest waits of store

In the 20 s beside a client that replaces one document after the other, with its saves among them:

| | Median, ms | 99th percentile, ms | Longest, ms |
|---|---|---|---|
| a search, no writer | 0.9 to 1.0 | 1.5 to 2.3 | 14.5 to 16.0 |
| a search beside the writer | 1.2 to 1.9 | 2.5 to 3.9 | 23 to 38 |
| a `Put` that replaces a document | 1.5 to 2.1 | 4.3 to 6.0 | 103 to 143 |

## Slow filters, a large Put and memory in use

Three more rounds of `store` alone, on another machine of the same description and with the same documents. It was about twice as fast: putting 100,000 documents, 1,000 at a time, took 37.9 s there, one by one 85.5 s, and opening them after a kill 5.7 s (run 4 in `runs.tsv`, once each). So these times do not compare with those above.

| A search with | Median, ms | Longest, ms |
|---|---|---|
| a filter that takes the 30,000 documents farthest from the query | 47.9 to 49.4 | 55 to 78 |
| two fields, one of about 60,000 documents and one of 70,000 | 1.95 to 2.00 | 3.3 to 16.1 |
| one field, of the documents that have both | 1.01 to 1.09 | 2.1 to 12.2 |

Opening the store after a `Put` of 20,000 documents and a kill took 8.3 to 9.6 s.

| Resident memory, MB | After `Open` | After 12,000 documents replaced, one after the other, a save and 36,000 searches |
|---|---|---|
| after a `Close` | 361 to 376 | 700 to 782 |
| after a kill, with 20,000 documents to replay | 706 to 708 | 746 to 762 |

The live heap was 316 to 322 MB each time. By default Go collects garbage once the heap has twice the size of what was live.

`runs.tsv` has every line that the runs printed. Commands, on 2026-12-23 from 06:34 to 07:10 UTC and, for the last section, from 08:24 UTC, with DIR as `docs.py` describes it:

```bash
python docs.py DIR          # 28 minutes on the 4 cores
./run.sh DIR runs.txt       # 13 minutes a round, and 4 for each of the last section
./versions.sh DIR WORK versions.tsv   # 20 minutes, on 2026-12-27
```
