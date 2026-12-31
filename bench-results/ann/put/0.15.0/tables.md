# The tables of README.md

`tables.py` makes this file. A figure is the median of the rounds, with the lowest and the highest in brackets, and a ratio is taken within a round.

## The median `Put` of 1,500, ms

| Documents there, and what is put | Cores | float32 | bytes | ratio | along the ring |
|---|---|---|---|---|---|
| complaints, 100000, new | 1 | 0.837 (0.805 to 0.912) | 0.545 (0.521 to 0.580) | 0.67 (0.57 to 0.70) | true |
| complaints, 100000, replaced | 1 | 0.822 (0.803 to 0.852) | 0.585 (0.533 to 0.608) | 0.71 (0.65 to 0.74) | true |
| complaints, 100000, new | 4 | 0.772 (0.735 to 0.824) | 0.522 (0.480 to 0.585) | 0.69 (0.60 to 0.75) | true |
| complaints, 100000, replaced | 4 | 0.829 (0.760 to 0.900) | 0.540 (0.503 to 0.577) | 0.64 (0.62 to 0.69) | true |
| complaints, 100000, new, beside searches | 4 | 0.718 (0.672 to 0.769) | 0.510 (0.470 to 0.555) | 0.71 (0.61 to 0.83) | true |

## The 99th percentile, ms

| Documents there, and what is put | Cores | float32 | bytes | ratio | along the ring |
|---|---|---|---|---|---|
| complaints, 100000, new | 1 | 1.522 (1.402 to 2.081) | 1.017 (0.987 to 1.823) | 0.69 (0.48 to 1.19) | true |
| complaints, 100000, replaced | 1 | 1.444 (1.344 to 1.608) | 1.114 (1.002 to 1.204) | 0.73 (0.71 to 0.90) | true |
| complaints, 100000, new | 4 | 1.372 (1.333 to 1.552) | 1.080 (0.962 to 1.358) | 0.80 (0.66 to 0.88) | true |
| complaints, 100000, replaced | 4 | 1.519 (1.360 to 1.791) | 1.012 (0.870 to 1.247) | 0.62 (0.57 to 0.80) | true |
| complaints, 100000, new, beside searches | 4 | 2.611 (2.173 to 3.985) | 2.109 (1.496 to 3.454) | 0.68 (0.50 to 1.59) | true |

## The longest, ms

| Documents there, and what is put | Cores | float32 | bytes | ratio | along the ring |
|---|---|---|---|---|---|
| complaints, 100000, new | 1 | 4.200 (2.800 to 6.900) | 2.650 (1.800 to 3.900) | 0.56 (0.39 to 1.21) | true |
| complaints, 100000, replaced | 1 | 3.000 (2.100 to 4.200) | 2.150 (1.800 to 3.000) | 0.81 (0.56 to 1.05) | true |
| complaints, 100000, new | 4 | 3.000 (1.700 to 3.500) | 2.500 (1.700 to 3.100) | 0.94 (0.60 to 1.35) | true |
| complaints, 100000, replaced | 4 | 2.800 (2.000 to 6.300) | 2.500 (1.300 to 3.100) | 1.04 (0.32 to 1.30) | true |
| complaints, 100000, new, beside searches | 4 | 6.250 (5.900 to 9.100) | 6.600 (6.200 to 7.800) | 1.03 (0.77 to 1.26) | true |

## Rows that a search for themselves misses, and 1,000 other queries

| Documents | Version | `ef` | missed | common ones | recall@10 | median, ms | 99th percentile, ms |
|---|---|---|---|---|---|---|---|
| complaints, 100000 | float32 | 200 | 27 | 23 | 0.9956 | 0.358 | 1.776 |
| complaints, 100000 | float32 | 1000 | 1 | 1 | 0.9995 | 1.402 | 2.172 |
| complaints, 100000 | float32 | 4000 | 0 | 0 | 0.9998 | 4.743 | 7.575 |
| complaints, 100000 | float32 | 6251 | 0 | 0 | 1.0000 | 8.893 | 12.351 |
| complaints, 100000 | bytes | 200 | 24 | 21 | 0.9886 | 0.194 | 0.307 |
| complaints, 100000 | bytes | 1000 | 1 | 1 | 0.9918 | 0.859 | 1.427 |
| complaints, 100000 | bytes | 4000 | 0 | 0 | 0.9921 | 3.060 | 4.120 |
| complaints, 100000 | bytes | 6251 | 0 | 0 | 0.9923 | 4.036 | 6.782 |
