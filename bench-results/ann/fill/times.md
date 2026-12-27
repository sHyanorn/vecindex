# The times and the recall of README.md

`times.py` makes this file. A figure is the median of three rounds, with the lowest and
the highest in brackets, and the last column is that of the ratios within the rounds.

| Seconds for | ff5d54b | with InsertAll | after / before |
|---|---|---|---|
| Build | 8.98 (8.79 to 9.12) | 8.87 (8.76 to 8.90) | 0.99 (0.97 to 1.00) |
| new store, 100 at a time | 39.57 (37.16 to 41.67) | 14.51 (13.42 to 15.37) | 0.37 (0.36 to 0.37) |
| 200,000 there, 100 at a time | 51.25 (48.72 to 52.10) | 18.05 (16.87 to 20.56) | 0.35 (0.35 to 0.39) |
| new store, 1000 at a time | 36.53 (35.14 to 38.12) | 12.79 (12.33 to 14.30) | 0.35 (0.35 to 0.38) |
| 200,000 there, 1000 at a time | 52.15 (48.57 to 52.37) | 16.09 (15.74 to 19.81) | 0.32 (0.31 to 0.38) |
| new store, 200000 at a time | 37.39 (36.41 to 40.95) | 11.56 (11.18 to 13.44) | 0.31 (0.31 to 0.33) |
| 200,000 there, 200000 at a time | 49.24 (47.62 to 51.05) | 15.57 (14.54 to 18.60) | 0.33 (0.30 to 0.36) |
| new store, 40,000 rows one by one | 9.91 (9.74 to 11.98) | 10.30 (9.57 to 12.25) | 1.02 (0.98 to 1.04) |
| 200,000 there, 40,000 rows one by one | 16.07 (15.65 to 19.24) | 16.02 (15.82 to 19.37) | 1.01 (1.00 to 1.01) |
| Open after a kill and a Put of 20,000 | 4.96 (4.84 to 5.18) | 1.91 (1.82 to 1.93) | 0.37 (0.37 to 0.39) |

| The longest `Put`, s | ff5d54b | with InsertAll | after / before |
|---|---|---|---|
| new store, 100 at a time | 0.113 (0.106 to 0.130) | 0.089 (0.089 to 0.114) | 0.79 (0.68 to 1.08) |
| 200,000 there, 100 at a time | 0.260 (0.220 to 0.261) | 0.207 (0.199 to 0.212) | 0.82 (0.76 to 0.94) |
| new store, 1000 at a time | 0.333 (0.326 to 0.349) | 0.145 (0.141 to 0.166) | 0.44 (0.42 to 0.48) |
| 200,000 there, 1000 at a time | 0.551 (0.530 to 0.561) | 0.294 (0.279 to 0.331) | 0.53 (0.53 to 0.59) |
| new store, 200000 at a time | 37.390 (36.407 to 40.946) | 11.559 (11.176 to 13.436) | 0.31 (0.31 to 0.33) |
| 200,000 there, 200000 at a time | 49.237 (47.624 to 51.049) | 15.574 (14.543 to 18.599) | 0.33 (0.30 to 0.36) |

| Peak memory, MB | ff5d54b | with InsertAll | after / before |
|---|---|---|---|
| new store, 100 at a time | 899 (866 to 909) | 956 (956 to 966) | 1.06 (1.05 to 1.12) |
| 200,000 there, 100 at a time | 1529 (1482 to 1535) | 1438 (1438 to 1590) | 0.94 (0.94 to 1.07) |
| new store, 1000 at a time | 953 (889 to 987) | 980 (937 to 981) | 1.03 (0.95 to 1.10) |
| 200,000 there, 1000 at a time | 1634 (1634 to 1634) | 1430 (1430 to 1433) | 0.88 (0.88 to 0.88) |
| new store, 200000 at a time | 827 (826 to 875) | 728 (728 to 729) | 0.88 (0.83 to 0.88) |
| 200,000 there, 200000 at a time | 1398 (1398 to 1399) | 1206 (1206 to 1206) | 0.86 (0.86 to 0.86) |

| new store beside others, 1000 at a time | ff5d54b | with InsertAll | after / before |
|---|---|---|---|
| the fill, s | 36.39 (35.88 to 38.53) | 23.39 (23.27 to 24.63) | 0.64 (0.64 to 0.65) |
| a search, median, ms | 0.15 (0.15 to 0.16) | 0.15 (0.15 to 0.16) | 1.00 (1.00 to 1.00) |
| 99th percentile, ms | 0.29 (0.28 to 0.31) | 0.28 (0.28 to 0.32) | 1.00 (0.97 to 1.03) |
| longest, ms | 9.3 (8.4 to 44.1) | 15.3 (13.3 to 16.4) | 1.59 (0.37 to 1.64) |
| another `Put`, longest, ms | 473 (458 to 504) | 344 (288 to 435) | 0.75 (0.61 to 0.86) |

| new store beside others, 200000 at a time | ff5d54b | with InsertAll | after / before |
|---|---|---|---|
| the fill, s | 35.06 (35.00 to 35.60) | 21.46 (21.43 to 21.46) | 0.61 (0.60 to 0.61) |
| 99th percentile, ms | 0.24 (0.24 to 0.24) | 0.22 (0.22 to 0.22) | 0.92 (0.92 to 0.92) |
| longest, ms | 161.4 (153.4 to 208.1) | 97.8 (52.1 to 103.9) | 0.64 (0.25 to 0.64) |
| another `Put`, longest, ms | 34439 (34393 to 34923) | 21071 (21051 to 21115) | 0.61 (0.60 to 0.61) |

Of ff5d54b, one run each, the share of the time in percent (`parts.txt`):

| Rows there, and in each `Put` | seconds | graph | log | sync | the rest | cores at work |
|---|---|---|---|---|---|---|
| 0 there, 1 at a time | 65.3 | 57.1 | 5.7 | 35.3 | 2.0 | 0.81 |
| 0 there, 100 at a time | 36.6 | 93.4 | 1.1 | 2.9 | 2.6 | 1.04 |
| 0 there, 1000 at a time | 35.4 | 96.2 | 0.9 | 0.4 | 2.5 | 1.06 |
| 0 there, 200000 at a time | 35.1 | 96.7 | 1.3 | 0.1 | 1.9 | 1.01 |
| 200000 there, 1 at a time | 79.7 | 62.4 | 5.0 | 30.8 | 1.8 | 0.83 |
| 200000 there, 100 at a time | 48.9 | 94.3 | 1.0 | 2.4 | 2.3 | 1.04 |
| 200000 there, 1000 at a time | 47.6 | 96.6 | 0.7 | 0.3 | 2.4 | 1.05 |
| 200000 there, 200000 at a time | 47.1 | 97.1 | 1.1 | 0.1 | 1.8 | 1.02 |

Recall@10, the mean over three draws (`recall.txt`). The line is 0.003 lower:

| Set | `ef` | `Insert` | `InsertAll` | difference |
|---|---|---|---|---|
| sift | 10 | 0.7632 | 0.7631 | -0.0000 |
| sift | 50 | 0.9719 | 0.9719 | -0.0000 |
| sift | 200 | 0.9990 | 0.9990 | -0.0000 |
| synth | 10 | 0.0748 | 0.0754 | +0.0006 |
| synth | 50 | 0.2632 | 0.2653 | +0.0021 |
| synth | 200 | 0.6040 | 0.6045 | +0.0006 |
| groups | 10 | 0.7557 | 0.7625 | +0.0069 |
| groups | 50 | 0.8770 | 0.8840 | +0.0070 |
| groups | 200 | 0.9032 | 0.9103 | +0.0071 |
| shuffled | 10 | 0.7822 | 0.7822 | -0.0000 |
| shuffled | 50 | 0.9065 | 0.9064 | -0.0002 |
| shuffled | 200 | 0.9326 | 0.9324 | -0.0002 |
| lengths | 10 | 0.5787 | 0.5777 | -0.0009 |
| lengths | 50 | 0.8637 | 0.8637 | +0.0000 |
| lengths | 200 | 0.9846 | 0.9846 | +0.0001 |
