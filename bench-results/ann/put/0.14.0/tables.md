# The tables of README.md

`tables.py` makes this file. A figure is the median of the rounds, with the lowest and the highest in brackets, and a ratio is taken within a round.

## The median `Put` of 1,500, ms

| Documents there, and what is put | Cores | 0.13.0 | 0.14.0 | ratio | along the ring |
|---|---|---|---|---|---|
| complaints, 100000, new | 1 | 0.820 (0.734 to 0.933) | 0.830 (0.726 to 0.961) | 0.99 (0.92 to 1.13) | true |
| complaints, 100000, replaced | 1 | 0.845 (0.774 to 0.939) | 0.855 (0.816 to 1.004) | 1.04 (0.98 to 1.07) | true |
| complaints, 100000, new | 4 | 0.772 (0.721 to 0.858) | 0.839 (0.739 to 0.943) | 1.08 (1.00 to 1.22) | true |
| complaints, 100000, replaced | 4 | 0.804 (0.778 to 0.870) | 0.837 (0.783 to 0.956) | 1.04 (0.96 to 1.10) | true |
| complaints, 100000, new, beside searches | 2 | 0.844 (0.783 to 0.869) | 0.886 (0.761 to 0.961) | 1.05 (0.88 to 1.17) | true |
| complaints, 100000, new, beside searches | 4 | 0.696 (0.657 to 0.722) | 0.782 (0.661 to 0.841) | 1.17 (0.94 to 1.19) | true |
| complaints, 100000, new, own store | 4 | 0.772 (0.721 to 0.858) | 0.847 (0.725 to 0.919) | 1.09 (0.95 to 1.14) | true |
| complaints, 100000, 15,000 replaced | 4 | 0.917 (0.881 to 0.958) | 0.934 (0.883 to 1.002) | 1.01 (0.99 to 1.05) | true |

## The 99th percentile, ms

| Documents there, and what is put | Cores | 0.13.0 | 0.14.0 | ratio | along the ring |
|---|---|---|---|---|---|
| complaints, 100000, new | 1 | 1.606 (1.258 to 16.255) | 1.398 (1.261 to 2.072) | 0.85 (0.12 to 1.58) | true |
| complaints, 100000, replaced | 1 | 1.495 (1.337 to 3.621) | 1.594 (1.381 to 1.999) | 1.03 (0.52 to 1.19) | true |
| complaints, 100000, new | 4 | 1.428 (1.314 to 2.034) | 1.613 (1.406 to 2.018) | 1.13 (0.72 to 1.40) | true |
| complaints, 100000, replaced | 4 | 1.469 (1.329 to 1.584) | 1.591 (1.370 to 1.821) | 1.11 (0.94 to 1.22) | true |
| complaints, 100000, new, beside searches | 2 | 1.539 (1.428 to 1.768) | 1.540 (1.305 to 2.111) | 0.98 (0.77 to 1.42) | true |
| complaints, 100000, new, beside searches | 4 | 3.681 (1.285 to 3.775) | 2.742 (1.732 to 3.849) | 0.88 (0.46 to 2.49) | true |
| complaints, 100000, new, own store | 4 | 1.428 (1.314 to 2.034) | 1.643 (1.250 to 1.770) | 1.14 (0.83 to 1.23) | true |
| complaints, 100000, 15,000 replaced | 4 | 1.824 (1.639 to 1.881) | 2.587 (2.181 to 2.862) | 1.42 (1.33 to 1.56) | true |

## The longest, ms

| Documents there, and what is put | Cores | 0.13.0 | 0.14.0 | ratio | along the ring |
|---|---|---|---|---|---|
| complaints, 100000, new | 1 | 54.450 (52.700 to 69.400) | 2.850 (1.800 to 4.600) | 0.05 (0.03 to 0.09) | true |
| complaints, 100000, replaced | 1 | 54.600 (51.100 to 58.600) | 3.900 (2.500 to 5.200) | 0.07 (0.05 to 0.09) | true |
| complaints, 100000, new | 4 | 53.800 (52.400 to 60.200) | 3.050 (2.500 to 5.400) | 0.06 (0.05 to 0.10) | true |
| complaints, 100000, replaced | 4 | 54.900 (52.700 to 56.900) | 4.200 (2.700 to 8.100) | 0.07 (0.05 to 0.15) | true |
| complaints, 100000, new, beside searches | 2 | 90.950 (70.900 to 94.500) | 9.100 (3.800 to 21.100) | 0.11 (0.04 to 0.23) | true |
| complaints, 100000, new, beside searches | 4 | 49.800 (47.900 to 55.100) | 6.750 (6.400 to 8.100) | 0.14 (0.13 to 0.16) | true |
| complaints, 100000, new, own store | 4 | 53.800 (52.400 to 60.200) | 4.800 (2.800 to 29.600) | 0.09 (0.05 to 0.56) | true |
| complaints, 100000, 15,000 replaced | 4 | 524.550 (487.500 to 620.400) | 56.600 (47.600 to 66.500) | 0.10 (0.08 to 0.13) | true |

## Filling a new store, 1,000 documents in each `Put`

| Documents | Cores | | 0.13.0 | 0.14.0 | ratio |
|---|---|---|---|---|---|
| complaints, 100000 | 4 | seconds | 18.5 (17.4 to 18.9) | 17.8 (17.7 to 18.4) | 0.97 (0.96 to 1.02) |
| complaints, 100000 | 4 | of all cores | 42.8 (40.0 to 43.9) | 41.3 (41.0 to 42.7) | 0.97 (0.96 to 1.02) |
| sift, 200000 | 4 | seconds | 14.4 (14.2 to 15.3) | 14.8 (13.8 to 15.0) | 0.98 (0.97 to 1.03) |
| sift, 200000 | 4 | of all cores | 43.0 (42.6 to 46.2) | 44.7 (41.8 to 45.0) | 0.98 (0.97 to 1.04) |

## Rows that a search for themselves misses, and 1,000 other queries

| Documents | Version | `ef` | missed | common ones | recall@10 | median, ms | 99th percentile, ms |
|---|---|---|---|---|---|---|---|
| complaints, 100000 | 0.14.0 | 200 | 27 | 23 | 0.9956 | 0.369 | 0.548 |
| complaints, 100000 | 0.14.0 | 1000 | 1 | 1 | 0.9995 | 1.384 | 1.943 |
| complaints, 100000 | 0.14.0 | 4000 | 0 | 0 | 0.9998 | 3.686 | 4.792 |
| complaints, 100000 | 0.14.0 | 6251 | 0 | 0 | 1.0000 | 9.133 | 11.197 |
