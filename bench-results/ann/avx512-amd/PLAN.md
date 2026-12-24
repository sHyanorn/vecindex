# Speed and results of 258e94e on GitHub's machines, against v0.11.0

Written before any run on them. Branch pm-vi-r12-amd, never merged.

## What is compared

Five copies of `hnsw` and `vec` in one program, over the same rows and the same graph in the same memory:

| Name | Code |
|---|---|
| v0110 | v0.11.0 (fb9911d) |
| control | v0.11.0 once more: what the method shows where nothing differs |
| avx512 | 258e94e with `rowsAhead` returning 0: AVX-512, and one row ahead as in v0.11.0 |
| prefetch | 258e94e with `useAVX512` false: rows asked for further ahead, on AVX2 |
| both | 258e94e |

On a CPU without AVX-512, avx512 differs from v0110 only in how the AVX2 loops are laid out, and prefetch is the same code as both.

A round runs v0110, control, v0110, avx512, v0110, prefetch, v0110, both. A ratio is the mean time of the v0110 before and the v0110 after over the time of the one between: above 1 the new code is faster. Each case has at least 40 rounds a job, in two programs whose functions the linker put in a different random order.

## Cases

Sizes: 5 MB, 100 MB and 320 MB of rows, one in each of D046's three classes.

- Main cases, judged: `Search` over graphs of 200 values by inner product and of 128 values by L2, M 16, efConstruction 100, `ef` 80. A graph that takes more than ten minutes to build is replaced by `Dot32Rows` or `L2Sq32Rows` over random rows, and the table says so
- Other cases, reported beside them:
  - `Dot32Rows` and `L2Sq32Rows` over random rows, 16 ids a call, 128 to 1,536 values
  - `Dot32Rows` over all rows in order, the exact search that README.md proposes
  - a `Mutable` with slots for 320 MB that holds 5,000 rows: `rowsAhead` goes by the slots
  - `DotInt8`, and `Dot32` and `L2Sq32` of a pair in the cache
  - `Build` of 5 MB on one goroutine

## The line

For each CPU model, size and main case: the median over the jobs of the job's median ratio.

- **both below 0.98: slower.** Then avx512 and prefetch say which change does it
- 0.98 to 1.02: no difference
- A cell counts only if its control lies within 0.98 to 1.02. Otherwise it is reported as not measured
- The other cases are held against the same line, and a case below it is reported as such

Results: a checksum of all hits, IDs and score bits, must be the same for all five. `four` compares the AVX-512, AVX2 and Go kernels and a plain one written from D004's text on random input, and must find no difference.

At least three jobs on each CPU model, each on a machine of its own. At most 20 runs of the workflow.

## Added after the first six machines

- A `Mutable` of 20,000 rows, with slots for as many and with slots for 320 MB, since 5,000 rows in slots for 320 MB read below the line
- One EPYC 9V74 of the six had no AVX-512: the host can hide it. `table.py` lists such machines on their own

## Added after sixteen machines

- Four more machines, in the hope of a third EPYC 7763. The limit of 20 is read as machines, not as runs of the workflow, so these are the last. The code is that of the ten before
- One Xeon 8370C (Ice Lake) came up, a CPU that PLAN.md did not foresee. It is held against the same line
