# What the text of 0.12.0 should change

The changelog's [Unreleased], REFERENCE.md and D044 to D046 at 258e94e, held against `bench-results/ann/avx512` and the measurement here. All other figures in them are in `runs.txt`, `trials.txt`, `counts.txt`, `first-duel.txt` or `same.txt`. The two articles on clocks say what D045 cites them for.

## No record in bench-results/ann/avx512

- D044: 34.17 links per node and 0.75% of the lists full. hnswlib's recall over its graph with vecindex's search. The shares of the time, 78, 7, 7 and 4%, and hnswlib's 80, 10 and 5%. 165 ns in the search and 16 ns in the cache, which D046 repeats
- D045: the graph over 200,000 rows equal to the byte, the 18 passes that return S4's IDs
- D046: "2 to 4% slower at 1,000" (`trials.txt` has 0.987) and "5% slower at 1,000 rows", also in `rows_amd64.h`

## Does not match its record

- D045, "On seven sets, by float32 and by codes": `same.txt` has six sets, and yandex once more by codes
- D046, `DotInt8` makes the search 1.33 times as fast: that is 4f985e4. The code to be released, 3f53e08, has 1.30
- D044, 1.05 and 1.07, 0.77 and 0.83: the first of each pair is against hnswlib compiled for AVX2, the second against the one with AVX-512. Against the former `runs.txt` gives 1.01 and 0.78
- README.md there, "Both over hnswlib": in five of its six rows with hnswlib the one compiled for AVX2 was faster, by 1 to 11%, and the table takes the other
- D046's 16 and 256 MB are MiB in `dot.go`: the set of 16 MB is in the lowest class

## Goes too far

- D045, "So where nobody has measured, the CPU keeps the code it had": Ice Lake and Zen 4 got the new code unmeasured
- `vec/dot_amd64.go`, "whose clock falls on 512 bits by more than the kernels gain": not measured, as D045 says. Better: "whose clock falls on 512 bits, and on which nobody has measured these kernels"

- REFERENCE.md, "CI runs these tests on amd64, [...] with AVX2": on a machine with AVX-512, CI runs `vec`'s tests and those named Hash with AVX2, and not `TestMutableInsertsEqualBuild`. That one runs with AVX2 where a job gets a machine without AVX-512

## Text for the results here

Changelog, in place of the entry's sentences before "Two changes make this":

> Searches of large sets are faster on most amd64 CPUs, with the same graphs, files and hits to the bit. On one Xeon with AVX-512, over 297 to 800 MB of rows, 1.32 to 1.50 times as many queries ran in the same time as with 0.11.0, and with AVX2 alone 1.23 to 1.39 times. Over 320 MB it was 1.36 to 1.52 times on AMD EPYC 9V74 and 9V45 (Zen 4 and 5), and 0.99 to 1.00 on EPYC 7763 (Zen 3). Where the rows fit in a cache the speed stays, 0.98 to 1.03 times ([Xeon](bench-results/ann/avx512), [AMD](bench-results/ann/avx512-amd)).

And, unless the code changes first:

> Slower than 0.11.0: a `Mutable` with slots for 320 MB that holds 4 or 16 MB of rows, 0.80 to 1.10 times, and `Dot32Rows` over all rows in order on AMD, 0.88 to 0.98 times with 200 values from 100 MB on.

D045, Limits, in place of "the speed was measured on one Intel CPU":

> The speed was measured on one Xeon here and on 20 machines of seven CPU models in `bench-results/ann/avx512-amd`. By AVX-512 alone a search over 320 MB ran at 1.03 and 1.12 times the speed on EPYC 9V74, and at 1.12 and 1.14 on 9V45. Over 5 MB it lost 4% by L2 on a Xeon 8370C (Ice Lake) and 3% by inner product on a 6973P-C, on one machine each.

D046, Limits, in place of its last sentence:

> On EPYC 7763, with a second cache of 512 KB, 6 KB into it gains nothing over 320 MB: searches 0.99 to 1.00, random rows alone 0.92 to 1.00. On EPYC 9V74 4 KB into the first cache gives 0.99 and 1.03 over 100 MB, 6 KB into the second 1.40 over 320 MB. The class goes by the length of the data, so a `Mutable` with many free slots gets the one for large data. Rows of 200 values in order run at 0.88 to 0.98 times the speed on AMD from 100 MB on.

## Where to turn it off, if wanted

- `Mutable`: choose the class by the slots in use, for instance by passing `x.data` up to those. With slots for the 5,000 rows alone the same search reads 0.97 to 1.03. Not tried as code
- Rows in order: `rowsAhead` 0 where `ids[len(ids)-1]-ids[0] == len(ids)-1`. That is the column avx512 of `table.txt`: over 320 MB 0.98 and 1.33 on 9V74, 1.00 and 1.04 on 7763. It does not help 200 values on 9V45, 0.85, where AVX-512 is the cause, and gives up a gain on Xeon 8573C, 1.16 to 1.08
- Ice Lake: ask for `cpu.X86.HasAVX512BF16` as well, which Zen 4 and Sapphire Rapids have and Ice Lake has not
