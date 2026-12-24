# S4: v0.11.0 on two rented servers (D042)

`avx2/` is the first machine: an AMD EPYC 7713, which has no AVX-512, 2026-12-23, 14:25:48Z to 22:21:38Z, at commit 8fc2782 by `bash bench/s4-slot.sh start` with `CAP=54000`. The SHA-256 of the archive the script made is 54d81c82176feb2e05c9bf4624fa0eb30dacb6a63138d72e990a03f138ff2e0b.

`avx512/` is the second machine: an AMD EPYC 9655P, which has AVX-512, 2026-12-24, 05:36:56Z to 08:36:14Z, at the same commit with `CAP=23400`, on sift and glove. The SHA-256 of its archive is f053835f587d8f30b746d0b46d8813d136da38db6a095438d8f841572e2c5869.

Of each archive this leaves out the marks of finished steps (`done`), the second of the start (`start-epoch`) and the programs' output (`slot.log`), which the records repeat.

The results are in [BENCHMARKS.md](../../../docs/BENCHMARKS.md#s4-v0110-on-two-rented-servers), the rules and their outcome in D042.

| File | What it holds |
|---|---|
| `commit`, `builds.tsv`, `l2.tsv` | the commit that was timed and, per program, its library, the SHA-256 of its binary and its `bench/` tree |
| `machine.txt`, `cores.txt` | the CPU, the container's limits, the compiler; per CPU the first CPU of its core and whether the run could use it |
| `log.txt` | every step and round with its time |
| `pilot/` | the pilot's records and report |
| `build/`, `graphs.sha256` | the seconds of each build beside seven others, and the graphs |
| `plan.tsv` | the `ef` values of each program, and those of hnswlib's batch passes |
| `slot-<set>/rec/` | the passes, one JSON line each, and the untimed passes they are checked against |
| `slot-<set>/cpu.tsv` | per pass its CPU, how busy it, its core's other CPU and the whole server were, and its clock |
| `slot-<set>/report.txt`, `report/` | the report of one set |
| `report.txt`, `report/` | the report over sift and glove, which D030's rules read |
| `all.txt`, `all/` | the report over all sets of the machine, whose tables BENCHMARKS.md holds |

CI makes every report again from the records and requires the same bytes. The archives' `all/` also gave the outcome of D018's rule, which judges S3's changes and does not apply here (D042), so `all/` is made without it.
