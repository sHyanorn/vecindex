# A store after many writes, beside a new one of the same documents

A store that has been written to for long finds less than a new one. `main.go` adds, replaces and deletes documents in a store until 1,250,000 rows are written, and then puts the documents that are left into a new store. `gen.go` makes them: 192 values, 1,000 topics that move on with each version, and 4% near copies. Everything follows from the seed.

Seed 1, `runs-1.txt` for 0.13.0 and `runs-1-v0.12.0.txt` for 0.12.0:

| | recall@10, `ef` 20 | `ef` 200, the default | `ef` 1,000 | not found by their own vector, `ef` 200 | `ef` 1,000 |
|---|---|---|---|---|---|
| written to 1,250,735 times, 134,418 documents left | 0.9430 | 0.9980 | 0.9998 | 331 | 47 |
| the same documents in a new store | 0.9805 | 1.0000 | 1.0000 | 6 | 0 |
| 0.12.0, written to as often | 0.9455 | 0.9988 | 0.9993 | 411 | 191 |
| 0.12.0, a new store | 0.9800 | 1.0000 | 1.0000 | 23 | 16 |

- Recall is over 600 queries near random documents, against all documents.
- On the way, at every 250,000 rows, recall at `ef` 200 was 0.9945 to 0.9998 with 0.13.0 and 0.9958 to 0.9995 with 0.12.0. It does not fall evenly.
- One set of made-up documents and one seed. The cause is open. A [repair](../../../docs/REFERENCE.md#repairs), which takes deleted rows out of the graph, lowers recall at `ef` 20, and the writes after it win a part back. On smaller sets, with a twentieth replaced 20 times, recall rose ([reinsert](../reinsert)).
- The seconds in the outputs hold the checks too and are no figures of speed.

```bash
go build -o manywrites . && mkdir /tmp/manywrites && ./manywrites -dir /tmp/manywrites
```

It takes about 15 minutes on 4 CPUs, with go1.27.5.
