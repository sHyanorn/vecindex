# What a check of the second vector's length costs (D110)

`Dot32` and its siblings cut the second vector by `b[:len(a):len(b)]` in place of `b[:len(a)]`, which panics if `b` is shorter. The line was pushed before the first figure, in e6a5486: the median ratio of 10 rounds is at most 1.01, for a search and for a scan.

**It holds: 1.0071 for the search and 1.0034 for the scan** (`ratios.txt`).

| Run | Search | Scan |
|---|---|---|
| the check, 0e4df6b, against 4ffadae | 1.0071 (0.9834 to 1.0257) | 1.0034 (0.9988 to 1.0065) |
| equal code on both sides, e6a5486 against 4ffadae | 1.0063 (1.0010 to 1.0176) | 1.0002 (0.9818 to 1.0054) |

So most of the search's 0.7% is not the check: with equal code the second copy of the library takes as much longer.

- The search is `Index.Search` for 10 of 20,000 rows of 128 values at `ef` 100, the scan `Dot32` over 2,000 of them. Each figure is the least of 200 passes, and both versions take turns after each pass in one process, over the same rows and the same graph. Each round is a process of its own.
- `ratios-same.txt` was made after `ratios.txt` and decides nothing.
- A first run had each version in a process of its own, and could not tell 1% (`ratios-first.txt`, by the program of e6a5486). The line stayed, and 4ae36c3 says what changed before the second run.

Machine: a cloud machine with 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.10GHz", 16 GB, Linux 6.18.44-fc-v5796, go1.27.5, on 2027-01-01, on CPU 2. Nothing else ran, but in the run with equal code an editor and git did, on the other CPUs.

```bash
./run.sh 0e4df6b
```
