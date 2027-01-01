# Vectors of one byte a value (D071 to D075)

Two things are measured here. The release, `Config.Bytes` and `store.OpenBytes`, has its records in `release/`, `float32/` and `versions/`, and [its tables](release/tables.md) are in docs/BENCHMARKS.md. A prototype before it said whether this is worth building, and the rest of this page is about it.

| Of the release | What it holds |
|---|---|
| `release/` | `run.sh` makes all of it but what is of arm64. `lines.txt` has lines 1 to 3 of D073, by `lines.py`, and `fill.txt` line 4. `exact.tsv` has the recall of an exact search by bytes and of more hits scored again, `added.txt` that over rows with the added value of D081, `largest.tsv` how far the largest value of a row lies above the next, and `sets.txt` the sets that `../sets.txt` does not have |
| `release/arm64*` | on GitHub's machines, by the workflows `arm64.yml` and, for `arm64-long/`, `arm64-long.yml`. `arm64/` has line 5 of D073, `arm64-6d2ee69/` the run before the merge, `arm64-again/` three machines with the code of both in turns (`beside.txt`) and where the time goes (`profile.txt`), and `arm64-long/` rows of 768 values |
| `float32/` | line 6 of D073, by `compare.py`. `compare.txt` and `again.txt` are from before the merge, `compare-merged.txt` and `again-merged.txt` from after it |
| `versions/` | which versions open the files of which, by `versions.sh` |
| `vec-amd64.txt`, `vec-arm64.txt` | the kernels of `vec` (D074) at cd5351d: `go test -run '^$' -bench 'DotBytesRows\|Dot32Rows' ./vec` with each `GODEBUG` named there, on arm64 by that workflow as of cd5351d. `vec-amd64-merged.txt` is the same on the merged code, with rounds far apart |
| `mutants.py`, `mutants.txt` | errors planted in `vec`, `hnsw` and `store`, and the tests that catch them |

## Bytes beside the added value of D081

For graphs by `InnerProduct` that miss much the reference says to add a value to each row and search by `L2`. That value can be far larger than the others of its row, and such rows lose much in bytes. The rule, written before the first figure: `release/added.txt` has the exact search by the bytes over llama-128 and yi-128 with the value. If it finds less than 0.98 of the ten best on one of them, the reference says what is lost and to keep such rows in float32.

```bash
# DIR has llama-128 and yi-128 of ../inner/sets.txt, written by bench/py/bytes_rows.py
for s in llama-128 yi-128; do python -I release/added.py DIR/$s DIR/$s-added; done
go run -C ../../../bench ./cmd/bytes exact l2:DIR/llama-128-added l2:DIR/yi-128-added
```

It finds 0.735 on llama-128 and 0.866 on yi-128, for 0.850 and 0.934 by `InnerProduct` without the value (`release/exact.tsv`). So the reference says to keep such rows in float32 (D096).

## The prototype

One byte a value takes 26% to 31% of the memory of float32 on embeddings of 512 values and more, and 44% on sift. On one thread it answers 2.1 to 3.0 times as many queries at recall 0.98 on the sets of 768 values and more, and 1.2 times as many on sift. **It passes the five points of D071.** On one set, laion-clip-512, that takes the best 20 rows scored again by float32: bytes alone do not reach recall 0.95 there with `ef` up to 2,560.

| Set | Memory, MB: float32, bytes | Recall at `ef` 200: float32, bytes, 20 scored again | Queries/s at 0.98 over float32's, bytes alone | Over FAISS's `HNSW32,SQ8` |
|---|---|---|---|---|
| sift-128 | 662, 294 | 0.9961, 0.9879, 0.9964 | 1.23 (0.95 to 1.37) | 1.63, in 0.73 times its memory |
| laion-clip-512 | 2211, 684 | 0.9152, 0.8762, 0.9111 | not reached | neither reaches it |
| ccnews-nomic-768 | 1608, 471 | 0.9947, 0.9862, 0.9946 | 2.09 (1.95 to 2.32) | 1.79, in 0.91 times its memory |
| landmark-dino-768 | 1623, 476 | 0.9958, 0.9869, 0.9960 | 2.17 (1.98 to 2.34) | |
| agnews-mxbai-1024 | 2135, 605 | 0.9974, 0.9906, 0.9972 | 2.40 (2.18 to 2.58) | |
| simplewiki-openai-1536 | 1653, 455 | 0.9921, 0.9897, 0.9922 | 2.99 (2.90 to 3.52) | 1.42, in 0.97 times its memory |
| simplewiki-openai-3072 | 3261, 861 | 0.9914, 0.9885, 0.9918 | 2.56 (2.47 to 2.69) | |

[tables.md](tables.md) has all figures, and `tables.py` makes it from the files here. The bytes are those of `row-offset`: 256 steps from the smallest to the largest value of the row, and 16 bytes beside each row. D071's rule picks another form, `dim`, for laion-clip-512. It needs no row scored again there, but it needs to see the rows before it codes the first. D072 has both.

### What was run

`run.sh` runs all of it, with `bench/cmd/bytes`, `bench/codes` and `bench/py/bytes_*.py`. The graphs are those of the library at 26489b8 with `bench/cmd/bytes/prototype.patch`, and it takes the three from e252f1b, which has them. All figures are of this prototype, with its kernel in VNNI unless they say otherwise. No code of the library had changed.

| File | What it holds |
|---|---|
| `scan.tsv`, `misfits.tsv` | recall of a scan by each form, on the sets and on rows that a form may not fit |
| `apart.tsv`, `apart-misfits.tsv` | the same with 1, 2 or 4 values of a row kept in float32. This was added after the first tables were seen |
| `recall.tsv` | recall of the graphs by `ef`, and with the best scored again |
| `recall-dim.tsv` | the same by `dim` over the graphs linked by float32. This was added last |
| `builds.txt` | time to build the graphs. Two ran at once, so these times decide nothing |
| `others.txt` | FAISS 1.16.0 and USearch 2.26.6: size, time to build on four threads, recall at `ef` 200 and 800 |
| `memory.txt`, `duel*.txt`, `buildtime.txt`, `cold.txt`, `kernels.txt` | the timed stage, with nothing else running, on the machine of `machine.txt` |

The scans, `recall.tsv`, `builds.txt` and the first line of `others.txt` were made on a Xeon at 2.10 GHz, all else on the machine of `machine.txt`. Recall does not depend on the CPU, and no time of one machine is compared with one of the other.

### Notes

- A row that is scored again comes from a file of float32. `cold.txt` has the file out of the page cache: 20 reads take about 2 ms, and by mmap 4 to 6 ms.
- Without AVX-512 bytes alone answer 1.52 times float32's queries on sift at recall 0.98, 2.15 on ccnews-nomic-768 and 2.66 on simplewiki-openai-1536. `duel-avx2.txt` was added after the other tables and decides nothing.
- `avx2.py` times the prototype's kernels in AVX2 and in VNNI in turns (`avx2.txt`). By AVX2 it answers 1.24 times the queries on sift, 1.02 on ccnews-nomic-768 and 0.84 on simplewiki-openai-1536.
- USearch reaches neither recall. For i8 it scales each row to length 1, by L2 too, so a row of many values uses few of the 256 steps, and by L2 its length is lost.
- `int16` in the kernel table is called row by row and does not ask for the next rows ahead, as the other two do.
- Not measured: the time and memory of `dim`, a `Mutable` or a store over bytes, searches with a filter, more than one thread, arm64, and builds of all rows with nothing else running.
