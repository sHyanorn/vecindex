# 0.12.0's kernels on GitHub's machines, AMD and Intel

258e94e against v0.11.0 (fb9911d), 2026-12-24, on 20 machines of GitHub's `ubuntu-latest`. PLAN.md says what is compared, and set the line for slower, 0.98, before the first run. The machines are shared, so only ratios of neighbors in time mean something: above 1 the new code is faster.

Hits: all versions returned the same IDs and score bits in each of the 496 comparisons. `four`, the random comparison of the kernels, found no difference in 64 million inputs on the 20 machines and 5.8 million in ten minutes on a Xeon at 2.1 GHz (`local/four-ten-minutes.txt`).

## Whole searches

M 16, `ef` 80, 1,000 queries over rows near a random subspace. In each cell the inner product over 200 values, then L2 over 128. The median over the machines of each machine's median of 40 rounds.

| CPU, machines | Size | AVX-512 | Prefetch | Both |
|---|---|---|---|---|
| EPYC 9V45, 5 | 5 MB | 1.01, 1.02 | 0.99, 0.99 | 1.00, 1.02 |
| EPYC 9V45, 5 | 100 MB | 1.11, 1.14 | 1.33, 1.44 | 1.40, 1.50 |
| EPYC 9V45, 5 | 320 MB | 1.12, 1.14 | 1.32, 1.36 | 1.36, 1.40 |
| EPYC 9V74, 3 | 5 MB | 1.03, 1.03 | 0.99, 1.00 | 1.03, 1.03 |
| EPYC 9V74, 3 | 100 MB | 1.04, 1.13 | 0.99, 1.03 | 1.06, 1.17 |
| EPYC 9V74, 3 | 320 MB | 1.03, 1.12 | 1.40, 1.41 | 1.44, 1.52 |
| EPYC 9V74, AVX2 alone, 1 | 5 MB | 0.99, 0.98 | 0.99, 0.99 | 0.99, 0.99 |
| EPYC 9V74, AVX2 alone, 1 | 100 MB | 1.00, 1.00 | 1.00, 1.05 | 1.00, 1.04 |
| EPYC 9V74, AVX2 alone, 1 | 320 MB | 1.00, 1.00 | 1.40, 1.41 | 1.38, 1.39 |
| EPYC 7763, AVX2 alone, 3 | 5 MB | 1.01, 1.00 | 0.99, 0.99 | 1.00, 0.99 |
| EPYC 7763, AVX2 alone, 3 | 100 MB | 1.00, 1.00 | 1.02, 1.07 | 1.02, 1.06 |
| EPYC 7763, AVX2 alone, 3 | 320 MB | 0.99, 1.01 | 1.00, 0.99 | 1.00, 0.99 |
| Xeon 8573C, 5 | 5 MB | 1.00, 1.06 | 1.00, 1.00 | 1.00, 1.06 |
| Xeon 8573C, 5 | 100 MB | 1.06, 1.13 | 1.10, 1.21 | 1.15, 1.26 |
| Xeon 8573C, 5 | 320 MB | 1.08, 1.15 | 1.17, 1.28 | 1.22, 1.35 |
| Xeon 8370C, 1 | 5 MB | 1.00, 0.96 | 1.00, 1.00 | 1.00, 0.97 |
| Xeon 8370C, 1 | 100 MB | 1.09, 1.07 | 1.09, 1.15 | 1.13, 1.14 |
| Xeon 8370C, 1 | 320 MB | 1.12, 1.08 | 1.07, 1.05 | 1.07, 1.08 |
| Xeon 6975P-C, 1 | 5 MB | 1.02, 1.07 | 1.00, 1.00 | 1.02, 1.07 |
| Xeon 6975P-C, 1 | 100 MB | 1.07, 1.13 | 1.08, 1.19 | 1.12, 1.24 |
| Xeon 6975P-C, 1 | 320 MB | 1.07, 1.15 | 1.02, 1.17 | 1.07, 1.20 |
| Xeon 6973P-C, 1 | 5 MB | 0.97, 1.00 | 1.00, 0.99 | 0.97, 1.00 |
| Xeon 6973P-C, 1 | 100 MB | 1.05, 1.10 | 1.14, 1.21 | 1.12, 1.19 |
| Xeon 6973P-C, 1 | 320 MB | 1.06, 1.14 | 1.07, 1.23 | 1.19, 1.22 |

- The control, v0.11.0 against itself, lies within 0.99 to 1.03 on every machine, and within 0.99 to 1.01 but for 4 of 120 cells
- 9V45 is Zen 5, 9V74 Zen 4, 7763 Zen 3, which has no AVX-512. On one 9V74 the host hid AVX-512
- 8573C is Emerald Rapids, 8370C Ice Lake, 6975P-C and 6973P-C Granite Rapids. The last three came up once each, so their cells are hints
- On AMD no cell is below the line. On Intel two are: 8370C at 5 MB by L2, 0.966, and 6973P-C at 5 MB by inner product, 0.965, both by AVX-512
- On the 7763 the prefetch into the second cache gains nothing at 320 MB

## Other cases

| Both over v0.11.0 | 9V45 | 9V74 | 9V74, AVX2 | 7763 | 8573C | 8370C | 6975P-C | 6973P-C |
|---|---|---|---|---|---|---|---|---|
| `Mutable`, 5,000 rows in slots for 100 MB | 1.00 | 1.01 | 0.97 | 0.96 | 0.99 | 0.93 | 1.02 | 0.96 |
| `Mutable`, 5,000 rows in slots for 320 MB | 0.93 | 1.01 | 0.96 | 0.95 | 0.85 | 0.80 | 0.90 | 0.85 |
| `Mutable`, 20,000 rows in slots for 320 MB | 0.96 | 1.10 |  | 0.97 | 0.86 | 0.84 | 0.87 | 0.84 |
| All rows in order, 200 values, 100 MB | 0.94 | 0.96 | 0.95 | 0.90 | 1.22 | 1.08 | 1.18 | 1.25 |
| All rows in order, 200 values, 320 MB | 0.91 | 0.92 | 0.98 | 0.88 | 1.16 | 0.97 | 0.97 | 0.99 |
| All rows in order, 768 values, 320 MB | 0.92 | 0.91 | 0.90 | 1.05 | 1.12 | 0.97 | 1.09 | 1.18 |
| Random rows, 128 values, L2, 320 MB | 1.62 | 1.92 | 1.82 | 0.92 | 1.45 | 1.09 | 1.26 | 1.26 |
| Random rows, 768 values, 320 MB | 1.13 | 1.72 | 1.53 | 0.99 | 1.37 | 1.11 | 1.40 | 1.56 |
| Random rows, 1,536 values, 320 MB | 1.19 | 1.70 | 1.51 | 1.00 | 1.07 | 0.98 | 1.14 | 1.28 |
| `DotInt8`, 768 values, random rows of 100 MB | 1.59 | 1.59 | 0.99 | 0.98 | 1.45 | 1.37 | 1.40 | 1.42 |
| `Build`, 5 MB, inner product | 1.02 | 1.02 | 0.99 | 1.01 | 0.99 | 0.97 | 1.02 | 0.97 |
| `Build`, 5 MB, L2 | 1.02 | 1.02 | 0.99 | 1.00 | 1.05 | 0.94 | 1.07 | 0.99 |
| Four searches at once, 320 MB, inner product | 1.15 | 1.35 | 1.22 | 1.00 | 1.18 | 1.12 | 1.01 | 1.03 |
| Four searches at once, 320 MB, L2 | 1.31 | 1.40 | 1.34 | 1.00 | 1.32 | 1.01 | 1.19 | 1.20 |

- A `Mutable` with many more slots than rows is slower on seven of the eight kinds, by the prefetch: `rowsAhead` goes by the slots, though the rows lie in a cache. With slots for its 5,000 rows alone it reads 0.97 to 1.03
- All rows in order: the CPU's own prefetcher follows such rows. On 9V74, 7763 and 8370C the prefetch costs the speed, on 9V45 AVX-512 does at 200 values and the prefetch at 768
- Two of these cells had a control off by more than 2%: 768 values in order on 9V74 with AVX2, 1.07, and 20,000 rows of a `Mutable` on 9V45, 0.98
- `table.txt` has every case, with the lowest and highest machine

## After two changes

5c12935 changes the two uses above that the prefetch made slower (D046): a `Mutable` counts the slots in use alone, and IDs that follow each other ask for one row ahead. `mend/run.sh` holds v0.11.1, whose kernels are those of v0.11.0, against 0f8b4d4, whose kernels are those of 258e94e, and against 5c12935, in the same rounds. It ran on the Xeon at 2.1 GHz of `../avx512` and on eight of GitHub's machines. All versions returned the same hits. Each cell is before, then after. With an asterisk the control was off by more than 2%.

| Case | 9V74, 2 | 9V45, 4 | Xeon, 2.1 GHz, 1 | 8370C, 1 | 6973P-C, 1 |
|---|---|---|---|---|---|
| Search, 200 values, 5 MB | 1.03, 1.03 | 1.00, 1.00 | 0.98, 1.00 | 0.99, 0.99 | 0.98, 0.97 |
| Search, 128 values, L2, 5 MB | 1.03, 1.03 | 1.02, 1.02 | 1.03, 1.01 | 0.93, 0.93 | 1.00, 1.00 |
| Search, 200 values, 320 MB | 1.44, 1.44 | 1.35, 1.34 | 1.10, 1.09 | 1.05, 1.05 | 1.19, 1.19 |
| Search, 128 values, L2, 320 MB | 1.52, 1.51 | 1.40, 1.40 | 1.30, 1.32 | 1.06, 1.06 | 1.21, 1.20 |
| `Mutable`, 5,000 rows, no free slots | 1.03, 1.02 | 1.00, 1.00 | 1.00, 1.00 | 1.00, 0.99 | 0.98, 0.97* |
| `Mutable`, 5,000 rows in slots for 100 MB | 1.01, 1.02 | 1.00, 1.00 | 1.02, 1.01 | 0.88, 0.98 | 1.00, 1.03* |
| `Mutable`, 5,000 rows in slots for 320 MB | 1.01, 1.02 | 0.93, 1.00 | 0.93, 0.98 | 0.76, 0.98 | 0.87, 0.97* |
| `Mutable`, 20,000 rows, no free slots | 1.04, 1.02 | 1.00, 0.99* | 1.00, 0.99 | 1.02, 1.01 | 0.98, 0.96 |
| `Mutable`, 20,000 rows in slots for 320 MB | 1.09, 1.02* | 0.93, 1.01* | 0.93, 0.98 | 0.83, 1.02 | 0.85, 0.96 |
| All rows in order, 200 values, 5 MB | 0.99, 0.98 | 1.03, 1.03 | 1.03, 1.03 | 1.00, 1.00 | 0.99, 0.99 |
| All rows in order, 200 values, 100 MB | 0.97, 0.99 | 0.93, 0.80 | 1.02, 1.00 | 1.04, 1.00 | 1.30, 1.10 |
| All rows in order, 200 values, 320 MB | 0.94, 0.98 | 0.89, 0.86 | 1.12, 1.05 | 0.95, 1.02 | 0.98, 1.03 |
| All rows in order, 768 values, 5 MB | 1.11, 1.11 | 1.10, 1.09 | 1.06, 1.06 | 1.05, 1.05 | 1.00, 1.00 |
| All rows in order, 768 values, 100 MB | 1.29, 1.29 | 0.99, 0.99 | 1.03, 1.03 | 1.01, 1.00 | 1.16, 1.17 |
| All rows in order, 768 values, 320 MB | 0.91, 1.27 | 0.90, 0.99 | 1.05, 1.03 | 0.96, 1.01 | 1.13, 1.15 |
| Random rows, 128 values, L2, 320 MB | 1.90, 1.90 | 1.61, 1.61 | 1.51, 1.50 | 1.07, 1.07 | 1.24, 1.24 |
| Random rows, 200 values, 320 MB | 1.56, 1.56 | 1.47, 1.47 | 1.22, 1.24 | 1.06, 1.07 | 1.04, 1.10 |
| Random rows, 768 values, 320 MB | 1.68, 1.68 | 1.13, 1.13 | 1.13, 1.14 | 1.12, 1.12 | 1.45, 1.45 |

- No cell of a whole search is slower than before by more than 0.02
- The largest change is the 8370C's `Mutable` of 5,000 rows in slots for 320 MB, from 0.76 to 0.98
- A `Mutable` with free slots reads within 0.03 of one without on the same machine, but for one cell whose control was off
- In order, 9V74 is at 0.98 or more from 100 MB on. **9V45 is below the line with 200 values, and further than before**: AVX-512 alone costs that much there, and the prefetch had made up for a part. With 768 values it is above the line
- The Xeons give up a part of what they gained in order, down to 1.00 at the lowest
- Below the line are also cells that the two changes do not reach. The 8370C reads 0.93 over 5 MB by L2, by AVX-512, where it had 0.97 in the first measurement. The 6973P-C reads 0.96 to 0.97 with 4 to 16 MB of rows by inner product, by AVX-512, as in the first measurement. 9V74 reads 0.976 over 5 MB in order, where both versions ask for one row ahead
- **None of the eight is a Zen 3**, so the two changes were not measured there. On rows in order the kernels there now do what they did in the column avx512 of `table.txt`, which has 1.00 for 200 values and 1.04 for 768 over 320 MB on the 7763

## Files

The ids 258e94e, 3f53e08 and 4f985e4 here are those of the branches `pm-vi-r12` and `pm-vi-r12-amd`, on which this was measured. Main has the same kernels under other ids.

- `jobs/`: the output of `run.sh` on each machine, `passes.tsv.gz` the time of every pass
- `table.txt`: `table.py jobs/*/`
- `local/errors.txt`: nine errors put into the assembly, of which the tests caught seven. The offset cut to 32 bits is caught since, by `TestRowsBeyond4GB`
- `REVIEW.md`: what of the changelog, the reference and D044 to D046 had no record or should change. All of it is done but for the README of `../avx512`
- `mend/`: the measurement after the two changes. `jobs/` has the output on each machine and `table.txt` every case
- `go.mod`: keeps the programs out of the main module, and is the one `setup.sh` uses

```bash
bench-results/ann/avx512-amd/run.sh OUT        # one machine, about 20 minutes
bench-results/ann/avx512-amd/mend/run.sh OUT   # the two changes, about 10 minutes
```

Not measured: graphs of real data, Windows and macOS, more than 320 MB, Zen 4 and Zen 5 on desktops, Skylake and Cascade Lake, and any effect on the clock of other programs.
