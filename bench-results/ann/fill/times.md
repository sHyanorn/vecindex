# The times and the recall of README.md

`times.py` makes this file. A figure is the median of three rounds, with the lowest and
the highest in brackets, and the last column is that of the ratios within the rounds.

## The form of D069 beside 26489b8 (`runs.txt`)

| Seconds for | 26489b8 | 19b7b70 | after / before |
|---|---|---|---|
| Build | 12.82 (12.51 to 13.07) | 13.03 (12.46 to 13.43) | 1.02 (1.00 to 1.03) |
| new store, 100 at a time | 59.99 (57.03 to 61.50) | 20.22 (19.46 to 20.63) | 0.34 (0.33 to 0.34) |
| 200,000 there, 100 at a time | 78.24 (78.07 to 82.48) | 28.39 (25.64 to 31.55) | 0.36 (0.33 to 0.38) |
| new store, 1000 at a time | 55.48 (54.28 to 59.58) | 17.28 (16.89 to 17.84) | 0.31 (0.30 to 0.31) |
| 200,000 there, 1000 at a time | 77.04 (75.84 to 80.14) | 24.32 (23.04 to 25.61) | 0.32 (0.30 to 0.32) |
| new store, 200000 at a time | 56.40 (54.63 to 56.70) | 15.97 (15.17 to 16.54) | 0.28 (0.28 to 0.29) |
| 200,000 there, 200000 at a time | 78.14 (73.07 to 82.39) | 23.76 (21.25 to 23.90) | 0.29 (0.29 to 0.31) |
| new store, 40,000 rows one by one | 18.03 (15.00 to 18.28) | 17.48 (15.65 to 19.07) | 1.04 (0.96 to 1.06) |
| 200,000 there, 40,000 rows one by one | 28.32 (25.24 to 31.94) | 28.69 (26.16 to 28.70) | 1.01 (0.90 to 1.04) |
| 100,000 put again, 1000 at a time | 3.14 (3.07 to 3.25) | 3.13 (3.09 to 3.17) | 1.01 (0.96 to 1.01) |
| Open after a kill and a Put of 20,000 | 7.89 (7.50 to 8.10) | 2.66 (2.56 to 2.76) | 0.34 (0.34 to 0.34) |
| 100,000 with other vectors, 1000 at a time | 39.24 (38.57 to 39.94) | 17.16 (16.83 to 17.30) | 0.43 (0.43 to 0.44) |

| The longest `Put`, s | 26489b8 | 19b7b70 | after / before |
|---|---|---|---|
| new store, 100 at a time | 0.167 (0.149 to 0.171) | 0.106 (0.098 to 0.106) | 0.63 (0.62 to 0.66) |
| 200,000 there, 100 at a time | 0.315 (0.266 to 0.327) | 0.247 (0.231 to 0.250) | 0.76 (0.73 to 0.93) |
| new store, 1000 at a time | 0.505 (0.461 to 0.518) | 0.209 (0.203 to 0.218) | 0.42 (0.40 to 0.45) |
| 200,000 there, 1000 at a time | 0.700 (0.700 to 0.746) | 0.392 (0.382 to 0.417) | 0.56 (0.55 to 0.56) |
| new store, 200000 at a time | 56.396 (54.634 to 56.698) | 15.971 (15.166 to 16.536) | 0.28 (0.28 to 0.29) |
| 200,000 there, 200000 at a time | 78.137 (73.070 to 82.395) | 23.757 (21.249 to 23.905) | 0.29 (0.29 to 0.31) |
| 100,000 put again, 1000 at a time | 0.111 (0.106 to 0.135) | 0.064 (0.062 to 0.064) | 0.56 (0.47 to 0.60) |
| 100,000 with other vectors, 1000 at a time | 0.896 (0.873 to 0.981) | 0.598 (0.573 to 0.608) | 0.66 (0.61 to 0.68) |

| Peak memory, MB | 26489b8 | 19b7b70 | after / before |
|---|---|---|---|
| new store, 100 at a time | 835 (823 to 868) | 955 (955 to 971) | 1.16 (1.10 to 1.16) |
| 200,000 there, 100 at a time | 1530 (1482 to 1611) | 1438 (1407 to 1440) | 0.92 (0.89 to 0.97) |
| new store, 1000 at a time | 864 (830 to 933) | 1087 (980 to 1087) | 1.26 (1.05 to 1.31) |
| 200,000 there, 1000 at a time | 1634 (1633 to 1634) | 1585 (1433 to 1586) | 0.97 (0.88 to 0.97) |
| new store, 200000 at a time | 875 (812 to 876) | 729 (729 to 729) | 0.83 (0.83 to 0.90) |
| 200,000 there, 200000 at a time | 1398 (1398 to 1399) | 1207 (1207 to 1207) | 0.86 (0.86 to 0.86) |
| 100,000 put again, 1000 at a time | 689 (688 to 690) | 667 (667 to 668) | 0.97 (0.97 to 0.97) |
| 100,000 with other vectors, 1000 at a time | 705 (688 to 706) | 713 (709 to 716) | 1.01 (1.01 to 1.04) |

| new store beside others, 1000 at a time | 26489b8 | 19b7b70 | after / before |
|---|---|---|---|
| the `Put`s, s | 54.06 (50.73 to 54.31) | 30.79 (30.51 to 32.93) | 0.60 (0.57 to 0.61) |
| a search, median, ms | 0.24 (0.22 to 0.24) | 0.23 (0.22 to 0.24) | 1.00 (0.96 to 1.00) |
| 99th percentile, ms | 0.46 (0.44 to 0.48) | 0.46 (0.45 to 0.55) | 1.05 (0.98 to 1.15) |
| longest, ms | 20.5 (8.2 to 33.5) | 18.5 (16.5 to 61.2) | 2.02 (0.55 to 2.98) |
| another `Put`, longest, ms | 754 (734 to 775) | 490 (486 to 525) | 0.66 (0.65 to 0.68) |

| new store beside others, 200000 at a time | 26489b8 | 19b7b70 | after / before |
|---|---|---|---|
| the `Put`s, s | 50.30 (49.12 to 50.44) | 27.82 (27.79 to 28.32) | 0.56 (0.55 to 0.57) |
| 99th percentile, ms | 0.39 (0.37 to 0.40) | 0.37 (0.37 to 0.38) | 0.95 (0.95 to 1.00) |
| longest, ms | 138.3 (74.7 to 259.1) | 100.1 (39.7 to 233.3) | 0.53 (0.39 to 1.69) |
| another `Put`, longest, ms | 49679 (48596 to 49682) | 27470 (27397 to 27740) | 0.56 (0.55 to 0.57) |

| 100,000 put again beside others, 1000 at a time | 26489b8 | 19b7b70 | after / before |
|---|---|---|---|
| the `Put`s, s | 41.72 (40.59 to 43.41) | 41.79 (41.22 to 41.83) | 1.00 (0.96 to 1.02) |
| a search, median, ms | 0.40 (0.39 to 0.41) | 0.39 (0.39 to 0.40) | 1.00 (0.95 to 1.00) |
| 99th percentile, ms | 0.64 (0.60 to 0.77) | 0.63 (0.63 to 0.70) | 0.98 (0.91 to 1.05) |
| longest, ms | 16.8 (12.9 to 17.8) | 52.7 (19.1 to 71.3) | 3.14 (1.48 to 4.02) |
| another `Put`, longest, ms | 890 (844 to 1093) | 916 (891 to 948) | 1.03 (0.87 to 1.06) |

| 100,000 with other vectors beside others, 1000 at a time | 26489b8 | 19b7b70 | after / before |
|---|---|---|---|
| the `Put`s, s | 69.46 (68.42 to 70.61) | 63.56 (60.92 to 64.71) | 0.92 (0.86 to 0.95) |
| a search, median, ms | 0.48 (0.47 to 0.49) | 0.34 (0.33 to 0.36) | 0.70 (0.69 to 0.75) |
| 99th percentile, ms | 0.85 (0.79 to 0.91) | 0.65 (0.61 to 0.65) | 0.76 (0.67 to 0.82) |
| longest, ms | 25.8 (23.8 to 37.9) | 24.7 (24.4 to 40.9) | 0.94 (0.65 to 1.72) |
| another `Put`, longest, ms | 1396 (1391 to 1407) | 1606 (1294 to 1806) | 1.15 (0.92 to 1.29) |

## The form of D069 beside 1f494cb, on the same machine (`runs-1f494cb.txt`)

| Seconds for | 1f494cb | 19b7b70 | after / before |
|---|---|---|---|
| Build | 12.84 (12.69 to 13.93) | 13.08 (12.95 to 13.10) | 1.01 (0.94 to 1.03) |
| new store, 100 at a time | 21.06 (20.76 to 21.70) | 20.64 (20.57 to 21.56) | 0.99 (0.95 to 1.02) |
| new store, 1000 at a time | 18.47 (18.01 to 18.82) | 18.61 (18.45 to 19.04) | 1.01 (1.01 to 1.02) |
| new store, 200000 at a time | 17.02 (16.71 to 17.20) | 16.68 (16.42 to 16.72) | 0.98 (0.97 to 0.98) |

| The longest `Put`, s | 1f494cb | 19b7b70 | after / before |
|---|---|---|---|
| new store, 100 at a time | 0.112 (0.106 to 0.113) | 0.107 (0.105 to 0.117) | 0.99 (0.95 to 1.04) |
| new store, 1000 at a time | 0.216 (0.213 to 0.231) | 0.214 (0.200 to 0.233) | 1.00 (0.87 to 1.08) |
| new store, 200000 at a time | 17.017 (16.710 to 17.199) | 16.676 (16.419 to 16.723) | 0.98 (0.97 to 0.98) |

| Peak memory, MB | 1f494cb | 19b7b70 | after / before |
|---|---|---|---|
| new store, 100 at a time | 987 (975 to 1032) | 969 (960 to 1032) | 0.99 (0.93 to 1.05) |
| new store, 1000 at a time | 965 (947 to 1090) | 986 (986 to 1038) | 1.02 (0.95 to 1.04) |
| new store, 200000 at a time | 733 (733 to 734) | 734 (733 to 734) | 1.00 (1.00 to 1.00) |

## 1f494cb beside 26489b8, on another machine (`runs-first.txt`)

| Seconds for | 26489b8 | 1f494cb | after / before |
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

| The longest `Put`, s | 26489b8 | 1f494cb | after / before |
|---|---|---|---|
| new store, 100 at a time | 0.113 (0.106 to 0.130) | 0.089 (0.089 to 0.114) | 0.79 (0.68 to 1.08) |
| 200,000 there, 100 at a time | 0.260 (0.220 to 0.261) | 0.207 (0.199 to 0.212) | 0.82 (0.76 to 0.94) |
| new store, 1000 at a time | 0.333 (0.326 to 0.349) | 0.145 (0.141 to 0.166) | 0.44 (0.42 to 0.48) |
| 200,000 there, 1000 at a time | 0.551 (0.530 to 0.561) | 0.294 (0.279 to 0.331) | 0.53 (0.53 to 0.59) |
| new store, 200000 at a time | 37.390 (36.407 to 40.946) | 11.559 (11.176 to 13.436) | 0.31 (0.31 to 0.33) |
| 200,000 there, 200000 at a time | 49.237 (47.624 to 51.049) | 15.574 (14.543 to 18.599) | 0.33 (0.30 to 0.36) |

| Peak memory, MB | 26489b8 | 1f494cb | after / before |
|---|---|---|---|
| new store, 100 at a time | 899 (866 to 909) | 956 (956 to 966) | 1.06 (1.05 to 1.12) |
| 200,000 there, 100 at a time | 1529 (1482 to 1535) | 1438 (1438 to 1590) | 0.94 (0.94 to 1.07) |
| new store, 1000 at a time | 953 (889 to 987) | 980 (937 to 981) | 1.03 (0.95 to 1.10) |
| 200,000 there, 1000 at a time | 1634 (1634 to 1634) | 1430 (1430 to 1433) | 0.88 (0.88 to 0.88) |
| new store, 200000 at a time | 827 (826 to 875) | 728 (728 to 729) | 0.88 (0.83 to 0.88) |
| 200,000 there, 200000 at a time | 1398 (1398 to 1399) | 1206 (1206 to 1206) | 0.86 (0.86 to 0.86) |

| new store beside others, 1000 at a time | 26489b8 | 1f494cb | after / before |
|---|---|---|---|
| the `Put`s, s | 36.39 (35.88 to 38.53) | 23.39 (23.27 to 24.63) | 0.64 (0.64 to 0.65) |
| a search, median, ms | 0.15 (0.15 to 0.16) | 0.15 (0.15 to 0.16) | 1.00 (1.00 to 1.00) |
| 99th percentile, ms | 0.29 (0.28 to 0.31) | 0.28 (0.28 to 0.32) | 1.00 (0.97 to 1.03) |
| longest, ms | 9.3 (8.4 to 44.1) | 15.3 (13.3 to 16.4) | 1.59 (0.37 to 1.64) |
| another `Put`, longest, ms | 473 (458 to 504) | 344 (288 to 435) | 0.75 (0.61 to 0.86) |

| new store beside others, 200000 at a time | 26489b8 | 1f494cb | after / before |
|---|---|---|---|
| the `Put`s, s | 35.06 (35.00 to 35.60) | 21.46 (21.43 to 21.46) | 0.61 (0.60 to 0.61) |
| 99th percentile, ms | 0.24 (0.24 to 0.24) | 0.22 (0.22 to 0.22) | 0.92 (0.92 to 0.92) |
| longest, ms | 161.4 (153.4 to 208.1) | 97.8 (52.1 to 103.9) | 0.64 (0.25 to 0.64) |
| another `Put`, longest, ms | 34439 (34393 to 34923) | 21071 (21051 to 21115) | 0.61 (0.60 to 0.61) |

## The form of D121 beside d01e366 (`runs-long.txt`)

200,000 rows, 1,000 in each `Put`, in five rounds, and 20,000 by `Insert` in ten. Beside
others it is three rounds. The last column is d01e366 over itself in the same rounds.

| | the line | d01e366 | with D121 | after / before | control |
|---|---|---|---|---|---|
| 768 values, s | 0.55 | 144.70 (137.79 to 150.11) | 69.48 (66.39 to 74.66) | 0.482 (0.465 to 0.497) | 0.997 (0.939 to 1.038) |
| 128 values, s | 1.02 | 15.89 (15.15 to 19.12) | 16.24 (15.28 to 18.52) | 0.984 (0.957 to 1.078) | 1.008 (0.976 to 1.037) |
| 768 values in bytes, s | 1.02 | 57.28 (56.59 to 69.77) | 37.12 (31.91 to 37.63) | 0.584 (0.532 to 0.663) | 1.035 (0.989 to 1.209) |
| 128 values in bytes, s | 1.02 | 13.88 (12.97 to 15.66) | 14.50 (13.25 to 15.02) | 1.018 (0.955 to 1.045) | 0.964 (0.939 to 1.019) |
| 768 values by `Insert`, s | 1.02 | 16.85 (15.19 to 17.93) | 16.20 (15.30 to 17.88) | 0.996 (0.853 to 1.051) | 0.988 (0.885 to 1.225) |
| 128 values by `Insert`, s | 1.02 | 2.69 (2.00 to 3.60) | 2.71 (2.17 to 3.50) | 1.014 (0.889 to 1.310) | 1.017 (0.774 to 1.314) |
| a search beside 768 values, 99.9th percentile, ms | 1.1 | 21.58 (21.54 to 21.71) | 21.86 (21.70 to 21.88) | 1.008 (1.007 to 1.013) | 0.999 (0.998 to 1.000) |
| the same, 99th percentile, ms | noted | 9.05 (8.84 to 10.45) | 11.49 (11.35 to 11.54) | 1.270 (1.104 to 1.284) | 1.009 (0.828 to 1.044) |
| the same, median, ms | noted | 1.04 (1.03 to 1.08) | 1.01 (0.94 to 1.05) | 0.971 (0.913 to 0.972) | 1.000 (0.961 to 1.000) |
| the same, longest, ms | noted | 42.76 (41.67 to 43.19) | 45.58 (42.94 to 46.97) | 1.055 (1.030 to 1.098) | 1.011 (0.994 to 1.148) |
| 768 values beside searches, s | noted | 181.73 (180.01 to 192.53) | 105.91 (99.61 to 110.18) | 0.572 (0.553 to 0.583) | 0.984 (0.979 to 1.011) |
| another `Put` beside them, longest, ms | noted | 2141.00 (2062.30 to 2389.80) | 1379.50 (1365.40 to 1433.50) | 0.669 (0.571 to 0.670) | 1.081 (0.996 to 1.183) |

What searches find after the fill (`found.txt`): recall@10, the mean over `Seed` 1, 2 and 3,
and the rows that a search for themselves misses at `ef` 1,000, the sum. The lines are
0.001 lower, and as many rows as before and twice the square root of that. The files of
the two indexes have the same SHA-256 for each set and seed.

| Set | `ef` 20 | 50 | 100 | 200 | 1,000 | rows missed | allowed |
|---|---|---|---|---|---|---|---|
| sift, with the same hits | 0.8837, +0.0000 | 0.9719, +0.0000 | 0.9939, +0.0000 | 0.9990, +0.0000 | 1.0000, +0.0000 | 0, then 0 | 0 |
| cosine | 0.8313, -0.0012 **broken** | 0.9234, -0.0015 **broken** | 0.9652, -0.0011 **broken** | 0.9853, +0.0000 | 0.9973, -0.0003 | 645, then 596 | 696 |
| inner-product | 0.8504, -0.0002 | 0.9335, +0.0002 | 0.9709, +0.0003 | 0.9884, +0.0001 | 0.9991, +0.0000 | 17, then 17 | 25 |
| llama-128 | 0.0448, -0.0000 | 0.0567, -0.0006 | 0.0680, +0.0002 | 0.0857, +0.0022 | 0.1806, +0.0018 | 590894, then 590918 | noted |

20,000 rows of each of these sets that go in one by one give the same file and the same
hits to the bit.

## Where the time goes, and the recall

Of 26489b8, one run each, the share of the time in percent (`parts.txt`):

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

Recall@10 of the form of D069, the mean over three draws (`recall.txt`). The line is 0.003 lower:

| Set | `ef` | `Insert` | `InsertAll` | difference |
|---|---|---|---|---|
| sift | 10 | 0.7632 | 0.7631 | -0.0000 |
| sift | 50 | 0.9719 | 0.9719 | -0.0000 |
| sift | 200 | 0.9990 | 0.9990 | -0.0000 |
| synth | 10 | 0.0748 | 0.0753 | +0.0005 |
| synth | 50 | 0.2632 | 0.2654 | +0.0022 |
| synth | 200 | 0.6040 | 0.6043 | +0.0004 |
| groups | 10 | 0.7557 | 0.7626 | +0.0069 |
| groups | 50 | 0.8770 | 0.8841 | +0.0071 |
| groups | 200 | 0.9032 | 0.9103 | +0.0071 |
| shuffled | 10 | 0.7822 | 0.7822 | -0.0000 |
| shuffled | 50 | 0.9065 | 0.9064 | -0.0001 |
| shuffled | 200 | 0.9326 | 0.9325 | -0.0002 |
| lengths | 10 | 0.5787 | 0.5777 | -0.0010 |
| lengths | 50 | 0.8637 | 0.8638 | +0.0000 |
| lengths | 200 | 0.9846 | 0.9847 | +0.0001 |

With small M and `EfConstruction` (`recall-small.txt` and `recall-small-1f494cb.txt`), and
what `Insert` with other levels differs by. `spread` is noted and has no line:

| M | `EfConstruction` | Set | `ef` | `Insert` | `InsertAll` | difference | that of 1f494cb | of other levels |
|---|---|---|---|---|---|---|---|---|
| 4 | 20 | groups | 10 | 0.2111 | 0.2318 | +0.0207 | +0.0176 | -0.0138 |
| 4 | 20 | groups | 50 | 0.4027 | 0.4440 | +0.0414 | +0.0258 | -0.0214 |
| 4 | 20 | groups | 200 | 0.5065 | 0.5571 | +0.0506 | +0.0272 | +0.0016 |
| 4 | 20 | shuffled | 10 | 0.2672 | 0.2918 | +0.0247 | +0.0320 | -0.0020 |
| 4 | 20 | shuffled | 50 | 0.4917 | 0.5238 | +0.0321 | +0.0338 | -0.0015 |
| 4 | 20 | shuffled | 200 | 0.6081 | 0.6433 | +0.0353 | +0.0376 | -0.0027 |
| 4 | 20 | lengths | 10 | 0.1174 | 0.1214 | +0.0041 | +0.0017 | +0.0023 |
| 4 | 20 | lengths | 50 | 0.3211 | 0.3277 | +0.0066 | +0.0035 | +0.0005 |
| 4 | 20 | lengths | 200 | 0.6016 | 0.6085 | +0.0070 | +0.0098 | +0.0028 |
| 16 | 40 | groups | 10 | 0.6040 | 0.6183 | +0.0143 | +0.0145 | -0.0032 |
| 16 | 40 | groups | 50 | 0.7489 | 0.7680 | +0.0191 | +0.0199 | +0.0060 |
| 16 | 40 | groups | 200 | 0.8070 | 0.8269 | +0.0199 | +0.0221 | +0.0100 |
| 16 | 40 | shuffled | 10 | 0.6107 | 0.6124 | +0.0017 | +0.0015 | -0.0023 |
| 16 | 40 | shuffled | 50 | 0.7652 | 0.7678 | +0.0025 | +0.0035 | -0.0014 |
| 16 | 40 | shuffled | 200 | 0.8209 | 0.8241 | +0.0032 | +0.0045 | +0.0009 |
| 16 | 40 | lengths | 10 | 0.5083 | 0.5099 | +0.0016 | +0.0031 | +0.0005 |
| 16 | 40 | lengths | 50 | 0.7996 | 0.8010 | +0.0014 | +0.0005 | +0.0011 |
| 16 | 40 | lengths | 200 | 0.9730 | 0.9730 | +0.0000 | +0.0001 | +0.0003 |
| 2 | 4 | spread | 10 | 0.0533 | 0.0611 | +0.0077 | +0.0030 | +0.0008 |
| 2 | 4 | spread | 50 | 0.1615 | 0.1863 | +0.0248 | +0.0155 | +0.0022 |
| 2 | 4 | spread | 200 | 0.3894 | 0.4303 | +0.0409 | +0.0320 | -0.0023 |
