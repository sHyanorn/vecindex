# Package store beside chromem-go (D039, D040, D041)

100,000 documents put into package `store` and into [chromem-go](https://github.com/philippgille/chromem-go) v0.7.0, opened again and searched. Both keep IDs, texts, fields and vectors in memory and on disk. chromem-go compares a query with every document, on all cores, and `store` searches an HNSW graph, one query on one core. chromem-go does not sync what it writes, and `store` syncs each `Put` before it returns.

Machine: a cloud machine with 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.10GHz", 16.1 GB, Linux 6.18.44-fc-v5705, go1.27.5, with nothing else running but light editing. Each step is a process of its own, and three rounds alternate between the two. A range is the lowest and the highest of the three.

The documents are consumer complaints: texts cut at 500 characters, three fields, and vectors of 384 values from all-MiniLM-L6-v2, 82,456 of them different and the largest group 572. 1,000 others are the queries, 200 for chromem-go. `docs.py` makes them. SHA-256 of `docs.jsonl` 5b002d4333131bbc8144b8772a0e0a22b902c1de7b80d156cf5976151e00e42b, of `rows.f32` ae73c9ec468b6b3ef968b06b11eb0a211f283a5bcfe713e50e6c35b74432a751, of `q.f32` 7967053752d99d5523f73d16c53f6b709cb0fb28ef3aff4df8d3ef9e78290673.

## Where chromem-go is better

| | store | chromem-go |
|---|---|---|
| Put 100,000 documents, 1,000 at a time | 70 to 83 s | 2.7 to 4.7 s |
| Put them one by one | 155 to 165 s | 7.3 to 10.6 s, without syncs |
| Live heap after opening them | 319 MB | 255 MB |
| Open after a kill amid the puts, about 10,000 writes to replay | 9.8 to 12.1 s | 4.8 to 6.8 s |
| Recall@10 without a filter | 0.9955 | 1 |

## Where store is better

| | store | chromem-go |
|---|---|---|
| Open after a `Close` | 0.8 to 1.1 s | 5.2 to 7.6 s |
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

`runs.tsv` has every line that the runs printed. Commands, on 2026-12-23 from 06:34 to 07:10 UTC, with DIR as `docs.py` describes it:

```bash
python docs.py DIR          # 28 minutes on the 4 cores
./run.sh DIR runs.txt       # 13 minutes a round
```
