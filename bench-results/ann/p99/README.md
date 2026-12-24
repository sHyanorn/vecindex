# p99 beside p50 on other machines

On S4's first server the p99 of vecindex lies further above its p50 than hnswlib's does ([BENCHMARKS.md](../../../docs/BENCHMARKS.md#slowest-searches)). These passes ask whether that comes from the rows, which S4 has on the Go heap and earlier runs mapped from their file. It does not show here.

p99 over p50 on sift-128-euclidean at M 16, median of three passes of at least 2 s, and the same from S4's valid passes:

| `ef` | heap | mapped | hnswlib | S4: vecindex, heap | S4: hnswlib |
|---|---|---|---|---|---|
| 10 | 2.31 | 2.28 | 2.29 | 2.94 | 1.68 |
| 40 | 1.76 | 1.98 | 1.71 | 2.89 | 1.40 |
| 120 | 1.54 | 1.55 | 1.43 | 2.32 | 1.35 |

The machine is a virtual one with 4 CPUs (`machine.json`), with other programs beside it, so its QPS are not a result. The graphs are S4's to the byte, 319b2615 of vecindex and 43fd6bd2 of hnswlib. `mapped.jsonl` is `annbench search` at 369c745, `heap.jsonl` the same with the line that `bench/s4-slot.sh` changes, `hnswlib.jsonl` `py/annbench.py search`, in turn, each with `-ef 10,40,120 -min-pass 2s -preheat 2s` on one CPU.

## NUMA balancing

`numa/` is the test of D043 on S4's second server, 2026-12-24, 08:36:14Z to 08:56:09Z: `bash bench/p99-numa.sh RUN OUT` at fc6db89 on that run's programs, data and graphs. It says nothing on the cause, since the balancing is off there and p99 is level. `outcome.txt` has the medians and the outcome, `passes.tsv` a line per pass, `rec/` the records, `machine.txt` the settings and the kernel's counts before and after. The archive it came in has the SHA-256 6ca549368a6fd9dc7ad9976878de68a72017390cdf739760ba523785de5311f0. The records here name commits by their ids before they came into main: 8fc2782 is 369c745, and ad92500 is fc6db89.
