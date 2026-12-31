# The tables of README.md

`tables.py` makes this file. A figure is the median of the rounds, with the lowest and the highest in brackets, and a ratio is taken within a round.

## The median `Put` of 1,500, ms

| Documents there, and what is put | Cores | v0.12.0 | 0.13.0 | ratio | along the ring |
|---|---|---|---|---|---|
| complaints, 20000, new | 1 | 0.689 (0.675 to 0.754) | 0.674 (0.653 to 0.739) | 0.99 (0.87 to 1.08) | false |
| complaints, 20000, replaced | 1 | 0.698 (0.646 to 0.803) | 0.718 (0.635 to 0.765) | 1.02 (0.84 to 1.16) | false |
| complaints, 20000, new | 4 | 0.679 (0.581 to 0.783) | 0.667 (0.643 to 0.735) | 0.97 (0.82 to 1.17) | false |
| complaints, 20000, replaced | 4 | 0.724 (0.648 to 0.829) | 0.734 (0.711 to 0.774) | 1.03 (0.86 to 1.10) | false |
| complaints, 20000, new, beside searches | 2 | 0.855 (0.773 to 0.941) | 0.835 (0.820 to 0.852) | 0.98 (0.87 to 1.10) | false |
| complaints, 20000, new, beside searches | 4 | 0.673 (0.658 to 0.740) | 0.691 (0.633 to 0.801) | 1.02 (0.94 to 1.08) | false |
| complaints, 20000, new, own store | 4 | 0.679 (0.581 to 0.783) | 0.669 (0.606 to 0.840) | 1.03 (0.87 to 1.14) | false |
| complaints, 100000, new | 1 | 0.944 (0.913 to 1.059) | 1.117 (1.029 to 1.181) | 1.16 (1.04 to 1.24) | true |
| complaints, 100000, replaced | 1 | 0.960 (0.924 to 1.041) | 1.141 (1.124 to 1.157) | 1.19 (1.09 to 1.22) | true |
| complaints, 100000, new | 4 | 0.907 (0.815 to 1.016) | 1.063 (1.031 to 1.172) | 1.22 (1.04 to 1.32) | true |
| complaints, 100000, replaced | 4 | 0.998 (0.906 to 1.021) | 1.110 (0.991 to 1.149) | 1.12 (0.97 to 1.23) | true |
| complaints, 100000, new, beside searches | 2 | 0.985 (0.919 to 1.008) | 1.180 (1.037 to 1.231) | 1.20 (1.06 to 1.25) | true |
| complaints, 100000, new, beside searches | 4 | 0.791 (0.739 to 0.835) | 0.980 (0.900 to 1.055) | 1.22 (1.14 to 1.37) | true |
| complaints, 100000, new, own store | 4 | 0.907 (0.815 to 1.016) | 1.097 (1.007 to 1.130) | 1.20 (1.07 to 1.32) | true |
| complaints, 560000, new | 1 | 1.119 (1.066 to 1.250) | 1.352 (1.255 to 1.393) | 1.20 (1.00 to 1.31) | true |
| complaints, 560000, replaced | 1 | 1.413 (1.352 to 1.438) | 1.617 (1.546 to 1.753) | 1.14 (1.11 to 1.23) | true |
| complaints, 560000, new | 4 | 1.105 (1.070 to 1.127) | 1.277 (1.210 to 1.322) | 1.16 (1.13 to 1.20) | true |
| complaints, 560000, replaced | 4 | 1.351 (1.321 to 1.378) | 1.560 (1.546 to 1.592) | 1.17 (1.12 to 1.18) | true |
| complaints, 560000, new, beside searches | 2 | 1.271 (1.154 to 1.316) | 1.482 (1.428 to 1.524) | 1.18 (1.11 to 1.24) | true |
| complaints, 560000, new, beside searches | 4 | 1.036 (0.992 to 1.077) | 1.220 (1.135 to 1.224) | 1.16 (1.13 to 1.23) | true |
| complaints, 560000, new, own store | 4 | 1.105 (1.070 to 1.127) | 1.297 (1.276 to 1.335) | 1.19 (1.13 to 1.23) | true |

## The 99th percentile, ms

| Documents there, and what is put | Cores | v0.12.0 | 0.13.0 | ratio | along the ring |
|---|---|---|---|---|---|
| complaints, 20000, new | 1 | 1.282 (1.140 to 1.580) | 1.321 (1.122 to 1.396) | 1.01 (0.76 to 1.15) | false |
| complaints, 20000, replaced | 1 | 1.246 (1.102 to 2.301) | 1.446 (1.120 to 1.557) | 1.14 (0.63 to 1.34) | false |
| complaints, 20000, new | 4 | 1.252 (0.988 to 1.665) | 1.449 (1.158 to 1.592) | 1.18 (0.70 to 1.52) | false |
| complaints, 20000, replaced | 4 | 1.454 (1.208 to 1.797) | 1.389 (1.248 to 1.577) | 0.96 (0.69 to 1.20) | false |
| complaints, 20000, new, beside searches | 2 | 1.659 (1.499 to 2.962) | 1.756 (1.587 to 2.041) | 1.05 (0.54 to 1.32) | false |
| complaints, 20000, new, beside searches | 4 | 3.505 (2.820 to 5.097) | 3.496 (2.387 to 5.086) | 0.92 (0.68 to 1.56) | false |
| complaints, 20000, new, own store | 4 | 1.252 (0.988 to 1.665) | 1.221 (1.046 to 1.651) | 0.96 (0.88 to 1.31) | false |
| complaints, 100000, new | 1 | 1.800 (1.663 to 2.210) | 2.001 (1.891 to 2.375) | 1.12 (0.88 to 1.29) | true |
| complaints, 100000, replaced | 1 | 1.675 (1.635 to 1.910) | 1.954 (1.846 to 2.069) | 1.14 (1.00 to 1.24) | true |
| complaints, 100000, new | 4 | 1.817 (1.494 to 2.748) | 2.027 (1.830 to 2.124) | 1.17 (0.68 to 1.28) | true |
| complaints, 100000, replaced | 4 | 1.919 (1.630 to 2.127) | 1.974 (1.682 to 2.117) | 1.01 (0.89 to 1.12) | true |
| complaints, 100000, new, beside searches | 2 | 1.901 (1.711 to 2.038) | 2.160 (1.921 to 2.718) | 1.16 (1.02 to 1.38) | true |
| complaints, 100000, new, beside searches | 4 | 3.183 (2.760 to 4.246) | 3.903 (2.580 to 4.625) | 1.12 (0.79 to 1.53) | true |
| complaints, 100000, new, own store | 4 | 1.817 (1.494 to 2.748) | 1.964 (1.811 to 2.139) | 1.14 (0.70 to 1.29) | true |
| complaints, 560000, new | 1 | 2.438 (2.272 to 2.581) | 2.673 (2.525 to 3.601) | 1.10 (1.00 to 1.41) | true |
| complaints, 560000, replaced | 1 | 2.719 (2.593 to 3.796) | 3.058 (2.816 to 6.300) | 1.10 (1.05 to 1.66) | true |
| complaints, 560000, new | 4 | 2.325 (2.197 to 2.788) | 2.542 (2.428 to 2.636) | 1.08 (0.95 to 1.11) | true |
| complaints, 560000, replaced | 4 | 2.551 (2.502 to 2.674) | 2.873 (2.722 to 3.043) | 1.13 (1.02 to 1.20) | true |
| complaints, 560000, new, beside searches | 2 | 2.815 (2.682 to 3.351) | 3.057 (2.830 to 3.735) | 1.08 (0.84 to 1.33) | true |
| complaints, 560000, new, beside searches | 4 | 3.397 (2.382 to 4.386) | 2.862 (2.478 to 4.450) | 1.05 (0.72 to 1.32) | true |
| complaints, 560000, new, own store | 4 | 2.325 (2.197 to 2.788) | 2.668 (2.504 to 2.808) | 1.11 (1.01 to 1.22) | true |

## Filling a new store, 1,000 documents in each `Put`

| Documents | Cores | | v0.12.0 | 0.13.0 | ratio |
|---|---|---|---|---|---|
| complaints, 60000 | 2 | seconds | 20.3 (19.3 to 22.1) | 15.2 (14.8 to 16.0) | 0.75 (0.72 to 0.77) |
| complaints, 60000 | 2 | of all cores | 22.4 (21.4 to 24.3) | 25.1 (24.5 to 26.5) | 1.12 (1.09 to 1.14) |
| complaints, 100000 | 2 | seconds | 39.8 (38.5 to 42.0) | 29.7 (29.5 to 31.1) | 0.75 (0.74 to 0.77) |
| complaints, 100000 | 2 | of all cores | 43.6 (42.2 to 46.3) | 48.1 (47.7 to 50.2) | 1.10 (1.08 to 1.13) |
| sift, 200000 | 2 | seconds | 48.6 (46.8 to 52.8) | 27.7 (27.3 to 28.2) | 0.56 (0.53 to 0.59) |
| sift, 200000 | 2 | of all cores | 50.5 (48.8 to 54.8) | 50.2 (49.5 to 51.0) | 0.98 (0.93 to 1.03) |
| complaints, 560000 | 2 | seconds | 364.5 (321.5 to 368.0) | 283.6 (282.2 to 295.1) | 0.80 (0.78 to 0.88) |
| complaints, 560000 | 2 | of all cores | 390.6 (346.0 to 396.8) | 447.0 (443.8 to 463.7) | 1.17 (1.14 to 1.28) |

## Rows that a search for themselves misses, and 1,000 other queries

| Documents | Version | `ef` | missed | common ones | recall@10 | median, ms | 99th percentile, ms |
|---|---|---|---|---|---|---|---|
| complaints, 20000 | v0.12.0 | 200 | 1 | 1 | 0.9987 | 0.309 | 0.444 |
| complaints, 20000 | v0.12.0 | 1000 | 0 | 0 | 1.0000 | 1.123 | 1.428 |
| complaints, 20000 | v0.12.0 | 4000 | 0 | 0 | 1.0000 | 1.358 | 1.959 |
| complaints, 20000 | v0.12.0 | 1251 | 0 | 0 | 1.0000 | 1.358 | 1.961 |
| complaints, 20000 | 0.13.0 | 200 | 1 | 1 | 0.9987 | 0.288 | 0.419 |
| complaints, 20000 | 0.13.0 | 1000 | 0 | 0 | 1.0000 | 0.983 | 1.453 |
| complaints, 20000 | 0.13.0 | 4000 | 0 | 0 | 1.0000 | 1.406 | 1.804 |
| complaints, 20000 | 0.13.0 | 1251 | 0 | 0 | 1.0000 | 1.397 | 1.579 |
| complaints, 100000 | v0.12.0 | 200 | 44 | 37 | 0.9955 | 0.565 | 0.924 |
| complaints, 100000 | v0.12.0 | 1000 | 14 | 11 | 0.9994 | 2.046 | 3.145 |
| complaints, 100000 | v0.12.0 | 4000 | 11 | 8 | 0.9997 | 7.247 | 10.430 |
| complaints, 100000 | v0.12.0 | 6251 | 0 | 0 | 1.0000 | 11.858 | 15.373 |
| complaints, 100000 | 0.13.0 | 200 | 27 | 23 | 0.9956 | 0.493 | 0.735 |
| complaints, 100000 | 0.13.0 | 1000 | 1 | 1 | 0.9995 | 1.973 | 3.030 |
| complaints, 100000 | 0.13.0 | 4000 | 0 | 0 | 0.9998 | 6.288 | 9.153 |
| complaints, 100000 | 0.13.0 | 6251 | 0 | 0 | 1.0000 | 12.572 | 13.600 |
| complaints, 560000 | v0.12.0 | 200 | 637 | 356 | 0.9915 | 0.936 | 1.724 |
| complaints, 560000 | v0.12.0 | 1000 | 173 | 82 | 0.9990 | 3.068 | 4.779 |
| complaints, 560000 | v0.12.0 | 4000 | 118 | 47 | 0.9999 | 10.814 | 17.306 |
| complaints, 560000 | 0.13.0 | 200 | 501 | 289 | 0.9915 | 0.903 | 1.629 |
| complaints, 560000 | 0.13.0 | 1000 | 60 | 33 | 0.9990 | 3.093 | 4.815 |
| complaints, 560000 | 0.13.0 | 4000 | 10 | 5 | 0.9999 | 10.788 | 19.429 |
| sift, 200000 | v0.12.0 | 200 | 0 | - | 0.9985 | 0.305 | 0.508 |
| sift, 200000 | v0.12.0 | 1000 | 0 | - | 1.0000 | 1.339 | 1.764 |
| sift, 200000 | v0.12.0 | 4000 | 0 | - | 1.0000 | 4.880 | 6.734 |
| sift, 200000 | v0.12.0 | 12501 | 0 | - | 1.0000 | 14.100 | 17.382 |
| sift, 200000 | 0.13.0 | 200 | 0 | - | 0.9985 | 0.294 | 0.395 |
| sift, 200000 | 0.13.0 | 1000 | 0 | - | 1.0000 | 1.349 | 1.912 |
| sift, 200000 | 0.13.0 | 4000 | 0 | - | 1.0000 | 4.270 | 5.336 |
| sift, 200000 | 0.13.0 | 12501 | 0 | - | 1.0000 | 14.115 | 19.793 |
