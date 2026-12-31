# What the check of a query costs a search

Since D087 a search first looks at the length and the values of its query. D086 asks that a single search takes at most 1.01 times as long as before, 4656474, in 12 cases: three metrics, 128 and 768 values, `ef` 10 and 100.

**The check of the release:** 10 of the 12 figures hold, one is broken by a thousandth and one is void. They lie between 0.996 and 1.011, with a mean of 1.003. A search within 10 allowed rows takes 1.02 to 1.07 times as long. D087 tells how it came to that.

| Output | What | Holds, broken, void |
|---|---|---|
| `compare.txt` | the first check, by `Dot`, 7 runs, a4799b8 | 8, 2, 2 |
| `compare-14.txt` | the same, 14 runs, 6d90ac7 | 9, 3, 0 |
| `compare-dot32.txt` | the check by `Dot32`, 14 runs, ff241e1 | 10, 1, 1 |
| `compare-dot32-28.txt` | the same, 28 runs | 10, 1, 1 |
| `why.txt` | whether the place of the code in the cache lines slows the first check: no | |
| `inside-dot.txt` | the first check on and off within one process: 1.011 with 768 values in the mean, 1.001 with 128 | |
| `inside.txt` | with 768 values, by `Dot` 1.006 and by `Dot32` 0.9995 | |

`main.go` makes the rows and times the searches, and the head of each script says how to run it.

Machine: a cloud machine with 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.10GHz" (family 6, model 207, with AVX-512), 16 GB, Linux 6.18.44-fc-v5796, go1.27.5, on 2026-12-30 and 31. Nothing else ran, but for some seconds of tests at the start of `compare-dot32.txt`. In the last two outputs the machine was 7 to 17% slower than in the first two.
