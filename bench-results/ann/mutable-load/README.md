# Loading a Mutable, and the Delete that starts a repair (D025)

The time and the peak memory of `ReadMutable` on a saved file, with the code of 8a2f010, which grew each array as it read it, and with the code of the commit that adds this directory, which allocates each array once where the file's size shows that it holds it; and, with the latter, the longest of 10,000 `Delete` calls, the one that starts the repair, on one goroutine and on four.

Machine: a cloud machine with 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.30GHz" (`nproc` 4; lscpu: 4 cores, 1 thread per core), 16.9 GB, Linux 6.18.44-fc-v4990, go1.27.5, GOMAXPROCS 4, with nothing else running: the load average over 1 minute was 0.55 to 0.90 before each run (`runs.tsv`), most of it from the runs before.

Files, from `ann.Synth` (bench/ann/synth.go), M 16, efConstruction 200, seed 1, `Build` on 4 goroutines and `NewMutableFrom`:

- 100,000 rows of 384 values in 100,000 slots, 168,257,335 bytes.
- 50,000 rows of 768 values in 512,500 slots, 1,649,494,243 bytes: the slots and the row length of the index of the wikipedia-1M runbook (`bench-results/ann/stream-wikipedia-1M`, D022), the largest `Mutable` in `bench-results/`. A file holds every slot, so its size is that index's but for the links on the upper layers; the wikipedia rows themselves were not loaded.

Each run is a process of its own that reads the file from the page cache; before and after alternate. VmHWM is the process's peak resident memory after the load, in 10^6 bytes.

| Slots x values, file | Code | wall s | CPU s | VmHWM MB |
|---|---|---|---|---|
| 100,000 x 384, 168 MB | 8a2f010 | 0.752 to 1.006 | 1.247 to 1.767 | 435 to 441 |
| 100,000 x 384, 168 MB | each array allocated once | 0.175 to 0.226 | 0.18 to 0.23 | 179 |
| 512,500 x 768, 1,649 MB | 8a2f010 | 7.091 to 8.951 | 11.925 to 15.818 | 3806 to 3857 |
| 512,500 x 768, 1,649 MB | each array allocated once | 1.658 to 1.846 | 1.666 to 1.86 | 1660 to 1661 |

Five runs of each on the first file, three on the second. With the code of 8a2f010 the rows of the second file, 1,574 MB, were copied from an array of 1,074 MB when it last grew, so the process held both.

The longest `Delete`, 10,000 labels spread evenly deleted at the repair share 0.1, on the first file: 3.35 to 3.77 s with 1 worker and 0.98 to 1.21 s with 4, over three runs each, and all six indexes save the same file afterwards.

Commands, on 2026-12-22 from 08:07:29 to 08:08:23 UTC, with the binary of 8a2f010 built from this `main.go` with `replace` directives that point at a checkout of it:

```bash
cd bench-results/ann/mutable-load && go build -o mutableload .
./mutableload -make 100000 -dim 384 -slots 100000 -file a.idx
./mutableload -make 50000 -dim 768 -slots 512500 -file b.idx
./mutableload -file a.idx
./mutableload -file a.idx -workers 1 -delete 10000
```
