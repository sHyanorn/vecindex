Made by judge.py from runs.txt and runs-grow.txt. Each figure is the median of three rounds, with the lowest and the highest, in ms unless it says otherwise. A ratio is the median of those within the rounds. "Bare" leaves out the log, and the writes that begin a save or give the index more slots.

1,000,000 rows, one document in each `Put`

| | before | after | after / before | line |
|---|---|---|---|---|
| longest `Put`, bare: at most 30 | 8,664 (8,390 to 9,001) | 18.4 (12.5 to 29.7) | 0.00204 (0.00149 to 0.00343) | holds |
| longest `Put`, all of it: at most 600 | 8,664 (8,390 to 9,002) | 871 (870 to 977) | 0.104 (0.1 to 0.109) | **BROKEN** |
| of these, more slots | 479 (435 to 493) | 502 (484 to 523) | 1.02 (1.01 to 1.2) |  |
| of these, a save | 316 (276 to 424) | 265 (263 to 396) | 0.934 (0.84 to 0.954) |  |
| of these, the log | 214 (208 to 343) | 218 (213 to 218) | 0.999 (0.636 to 1.05) |  |
| the `Put` in the middle, bare | 1.534 (1.488 to 1.567) | 1.528 (1.519 to 1.674) | 1.02 (0.996 to 1.07) |  |
| 99.9% of the `Put`s, bare | 3.188 (2.848 to 3.934) | 4.854 (4.804 to 5.509) | 1.52 (1.4 to 1.69) |  |
| documents a second: at least 0.9 times | 477 (468 to 500) | 488 (431 to 491) | 0.982 (0.921 to 1.02) | holds |
| longest search: at most 1.1 times | 33.9 (31.0 to 41.3) | 24.8 (19.5 to 28.9) | 0.7 (0.575 to 0.8) | holds |
| searches a second, beside / before the writes | 0.520 (0.510 to 0.530) | 0.490 (0.490 to 0.520) | 0.942 (0.925 to 1.02) |  |

1,000,000 rows, 1,000 documents in each `Put`

| | before | after | after / before | line |
|---|---|---|---|---|
| longest `Put`, bare | 10,834 (10,197 to 11,851) | 600 (582 to 701) | 0.0588 (0.0491 to 0.0647) |  |
| the one in the middle, bare | 1,604 (1,463 to 1,609) | 251 (249 to 257) | 0.16 (0.156 to 0.17) |  |
| longest over the one in the middle: at most 2 | 6.968 (6.732 to 7.387) | 2.411 (2.320 to 2.724) | 0.346 (0.314 to 0.405) | **BROKEN** |
| documents a second: at least as many | 594 (590 to 650) | 3,015 (2,935 to 3,034) | 4.94 (4.64 to 5.14) | holds |
| longest search: at most 1.1 times | 56.6 (31.0 to 67.7) | 26.1 (25.6 to 29.1) | 0.461 (0.43 to 0.826) | holds |
| searches a second, beside / before the writes | 0.460 (0.450 to 0.520) | 0.770 (0.750 to 0.780) | 1.63 (1.48 to 1.73) |  |

100,000 rows, one document in each `Delete`

| | before | after | after / before | line |
|---|---|---|---|---|
| the `Delete` in the middle, bare: at most 1.5 times | 0.287 (0.242 to 0.296) | 0.292 (0.273 to 0.358) | 1.13 (1.02 to 1.21) | holds |
| longest `Delete`, bare: at most 10 | 542 (488 to 585) | 8.000 (5.000 to 23.6) | 0.0164 (0.00854 to 0.0436) | holds |

100,000 documents all replaced, 1,000 in each `Put`

| | before | after | after / before | line |
|---|---|---|---|---|
| all of it, in s: at most 0.6 times | 65.0 (63.8 to 66.7) | 28.2 (27.2 to 29.6) | 0.434 (0.426 to 0.444) | holds |
| longest `Put`, bare | 1,193 (1,157 to 1,356) | 473 (472 to 522) | 0.396 (0.384 to 0.408) |  |
| longest search | 24.0 (22.7 to 25.7) | 14.4 (14.2 to 24.2) | 0.626 (0.56 to 1.01) |  |
| searches a second, beside / before the writes | 0.600 (0.600 to 0.610) | 0.700 (0.690 to 0.720) | 1.17 (1.15 to 1.18) |  |

## Once more after a change that was made when these figures were known

The line of 600 ms was broken, since the insert after a `Grow` made the table of equal rows anew. `Grow` keeps it now (D079). The figures above stay, and only these were taken again, with bcfde58.

1,000,000 rows, one document in each `Put`

| | before | after | after / before | line |
|---|---|---|---|---|
| longest `Put`, all of it: at most 600 | 10,065 (9,890 to 10,101) | 610 (463 to 628) | 0.0607 (0.0458 to 0.0635) | **BROKEN** |
| of these, more slots | 446 (436 to 482) | 608 (461 to 625) | 1.36 (0.957 to 1.44) |  |
| of these, a save | 416 (288 to 484) | 425 (403 to 432) | 0.969 (0.893 to 1.48) |  |
| longest `Put`, bare: at most 30 | 10,065 (9,889 to 10,101) | 23.8 (17.4 to 82.5) | 0.00236 (0.00176 to 0.0082) | holds |
| 99.9% of the `Put`s, bare | 3.782 (3.225 to 4.107) | 5.841 (5.806 to 5.910) | 1.54 (1.44 to 1.81) |  |
| documents a second: at least 0.9 times | 421 (402 to 456) | 426 (411 to 438) | 1.01 (0.961 to 1.02) | holds |
