
Rows lost after a build on one goroutine

| Set | 711660e | `fill-prune` | `fill-both` | `last` | `after` | `detour` | `detour-near` |
|---|---|---|---|---|---|---|---|
| no groups, 20,000 rows | 4 | 4 | 0 | 0 | 0 | 0 | 0 |
| 10 of each, moved by 0.001, 20,900 rows | 5 | 7 | 0 | 0 | 0 | 0 | 0 |
| 100 of each, moved by 0.001, 29,900 rows | 1,009 | 815 | 0 | 7 | 0 | 0 | 0 |
| 1000 of each, moved by 0.001, 119,900 rows | 44,350 | 44,168 | 8 | 42,490 | 0 | 0 | 0 |
| 300 of each, moved by 0.0001, 49,900 rows | 9,798 | 9,200 | 0 | 6,994 | 0 | 0 | 0 |
| 300 of each, moved by 0.001, 49,900 rows | 9,793 | 9,209 | 0 | 7,009 | 0 | 0 | 0 |
| 300 of each, moved by 0.01, 49,900 rows | 9,652 | 9,066 | 0 | 6,773 | 0 | 0 | 0 |
| 300 of each, moved by 0.1, 49,900 rows | 7,935 | 7,443 | 0 | 4,567 | 0 | 0 | 0 |
| 300 of each, moved by 1e-06, 49,900 rows | 8,525 | 8,090 | 0 | 5,234 | 0 | 0 | 0 |
| 34 of each, moved by 0.001, 23,300 rows | 10 | 9 | 0 | 0 | 0 | 0 | 0 |

Of 1,000 searches for the one row of a group that a filter takes, at `ef` 100, those that miss it

| Set | 711660e | `fill-prune` | `fill-both` | `last` | `after` | `detour` | `detour-near` |
|---|---|---|---|---|---|---|---|
| 10 of each, moved by 0.001, 20,900 rows | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| 100 of each, moved by 0.001, 29,900 rows | 91 | 65 | 0 | 1 | 1 | 0 | 0 |
| 1000 of each, moved by 0.001, 119,900 rows | 439 | 435 | 0 | 544 | 0 | 0 | 0 |
| 300 of each, moved by 0.0001, 49,900 rows | 321 | 306 | 0 | 325 | 0 | 0 | 0 |
| 300 of each, moved by 0.001, 49,900 rows | 320 | 307 | 0 | 333 | 0 | 0 | 0 |
| 300 of each, moved by 0.01, 49,900 rows | 302 | 298 | 0 | 298 | 0 | 0 | 0 |
| 300 of each, moved by 0.1, 49,900 rows | 255 | 252 | 0 | 219 | 0 | 0 | 0 |
| 300 of each, moved by 1e-06, 49,900 rows | 283 | 278 | 0 | 223 | 0 | 0 | 0 |
| 34 of each, moved by 0.001, 23,300 rows | 0 | 0 | 0 | 0 | 0 | 0 | 0 |

Rows that a search for themselves does not return among 10 at `ef` 100

| Set | 711660e | `fill-prune` | `fill-both` | `last` | `after` | `detour` | `detour-near` |
|---|---|---|---|---|---|---|---|
| no groups, 20,000 rows | 4 | 4 | 0 | 0 | 0 | 0 | 0 |
| 10 of each, moved by 0.001, 20,900 rows | 5 | 7 | 0 | 1 | 1 | 1 | 1 |
| 100 of each, moved by 0.001, 29,900 rows | 1,766 | 1,461 | 254 | 1,214 | 868 | 660 | 839 |
| 1000 of each, moved by 0.001, 119,900 rows | 21,621 | 21,609 | 1,094 | 28,528 | 2,516 | 3,376 | 3,647 |
| 300 of each, moved by 0.0001, 49,900 rows | 10,832 | 10,737 | 481 | 12,567 | 2,813 | 1,921 | 2,448 |
| 300 of each, moved by 0.001, 49,900 rows | 10,833 | 10,732 | 528 | 12,640 | 2,814 | 1,899 | 2,449 |
| 300 of each, moved by 0.01, 49,900 rows | 10,778 | 10,648 | 682 | 11,838 | 2,816 | 1,950 | 2,537 |
| 300 of each, moved by 0.1, 49,900 rows | 10,526 | 10,369 | 438 | 11,047 | 4,424 | 3,052 | 3,774 |
| 300 of each, moved by 1e-06, 49,900 rows | 10,530 | 10,602 | 590 | 10,740 | 4,044 | 2,648 | 3,438 |
| 34 of each, moved by 0.001, 23,300 rows | 21 | 17 | 3 | 13 | 12 | 7 | 12 |

Rows lost in a `Mutable` after 10 rounds that delete a tenth and insert it again

| Set | 711660e | `fill-prune` | `fill-both` | `last` | `after` | `detour` | `detour-near` |
|---|---|---|---|---|---|---|---|
| 300 of each, moved by 0.001 | 21,588 | 20,688 | 738 | 16,815 | 2,411 | 0 | 0 |

Searches of 1,000 with the filter that miss, after those rounds

| Set | 711660e | `fill-prune` | `fill-both` | `last` | `after` | `detour` | `detour-near` |
|---|---|---|---|---|---|---|---|
| 300 of each, moved by 0.001 | 668 | 656 | 22 | 529 | 79 | 2 | 1 |

Rows lost after a build on 4 goroutines

| Set | 711660e | `fill-prune` | `fill-both` | `last` | `after` | `detour` | `detour-near` |
|---|---|---|---|---|---|---|---|
| 100 of each, moved by 0.001, 29,900 rows | 1,015 | 815 | 0 | 1,009 | 0 | 0 | 0 |
| 1000 of each, moved by 0.001, 119,900 rows | 44,360 | 44,190 | 8 | 44,356 | 0 | 0 | 0 |
| 300 of each, moved by 0.001, 49,900 rows | 9,814 | 9,206 | 0 | 9,803 | 0 | 0 | 0 |

Searches of 1,000 with the filter that miss, after a build on 4 goroutines

| Set | 711660e | `fill-prune` | `fill-both` | `last` | `after` | `detour` | `detour-near` |
|---|---|---|---|---|---|---|---|
| 100 of each, moved by 0.001, 29,900 rows | 91 | 65 | 0 | 91 | 1 | 1 | 1 |
| 1000 of each, moved by 0.001, 119,900 rows | 439 | 436 | 0 | 439 | 0 | 0 | 0 |
| 300 of each, moved by 0.001, 49,900 rows | 322 | 307 | 0 | 319 | 0 | 0 | 0 |

Rows lost in a `Mutable` into which 4 goroutines inserted beside searches

| Set | 711660e | `fill-prune` | `fill-both` | `last` | `after` | `detour` | `detour-near` |
|---|---|---|---|---|---|---|---|
| 300 of each, moved by 0.001 | 9,778 | 9,242 | 0 | 7,100 | 9,867 | 0 | 0 |

Rows lost

| Set | 711660e | `fill-prune` | `fill-both` | `last` | `after` | `detour` | `detour-near` |
|---|---|---|---|---|---|---|---|
| 10,000 around one, l2, efConstruction 40, 10,000 rows | 0 | 1 | 0 | 0 | 0 | 0 | 0 |
| 10,000 around one, l2, efConstruction 200, 10,000 rows | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| 10,000 around one, ip, efConstruction 40, 10,000 rows | 9,967 | 9,812 | 9,581 | 9,870 | 8,760 | 6,669 | 0 |
| 10,000 around one, ip, efConstruction 200, 10,000 rows | 9,967 | 9,812 | 9,581 | 9,870 | 3,547 | 163 | 0 |
| 10,000 around one, cosine, efConstruction 40, 10,000 rows | 0 | 1 | 1 | 0 | 0 | 0 | 0 |
| 10,000 around one, cosine, efConstruction 200, 10,000 rows | 0 | 0 | 0 | 0 | 0 | 0 | 0 |

Rows lost by inner product

| Set | 711660e | `fill-prune` | `fill-both` | `last` | `after` | `detour` | `detour-near` |
|---|---|---|---|---|---|---|---|
| rows of any length, 20,000 rows | 7,322 | 8,003 | 5,692 | 1,201 | 0 | 0 | 0 |

Rows lost of 100,000

| Set | 711660e | `fill-prune` | `fill-both` | `last` | `after` | `detour-near` |
|---|---|---|---|---|---|---|
| glove, 100,000 rows | 0 | 0 | 0 | 0 | 0 | 0 |
| nytimes, 100,000 rows | 0 | 0 | 0 | 0 | 0 | 0 |
| sift, 100,000 rows | 0 | 0 | 0 | 0 | 0 | 0 |
| titles, 100,000 rows | 32 | 34 | 0 | 4 | 0 | 0 |
| yandex, 100,000 rows | 0 | 0 | 0 | 0 | 0 | 0 |

Rows of 50,000 that a search for themselves with a filter of a fifth misses

| Set | 711660e | `fill-prune` | `fill-both` | `last` | `after` | `detour-near` |
|---|---|---|---|---|---|---|
| glove, 100,000 rows | 0 | 1 | 0 | 0 | 0 | 0 |
| nytimes, 100,000 rows | 1 | 0 | 1 | 1 | 1 | 1 |
| sift, 100,000 rows | 1 | 1 | 1 | 1 | 1 | 1 |
| titles, 100,000 rows | 143 | 148 | 131 | 126 | 125 | 125 |
| yandex, 100,000 rows | 0 | 0 | 0 | 0 | 0 | 0 |

Those of them for which ten equal rows were returned, so that they are no misses

| Set | 711660e | `fill-prune` | `fill-both` | `last` | `after` | `detour-near` |
|---|---|---|---|---|---|---|
| glove, 100,000 rows | 0 | 0 | 0 | 0 | 0 | 0 |
| nytimes, 100,000 rows | 0 | 0 | 0 | 0 | 0 | 0 |
| sift, 100,000 rows | 0 | 0 | 0 | 0 | 0 | 0 |
| titles, 100,000 rows | 120 | 120 | 120 | 120 | 120 | 120 |
| yandex, 100,000 rows | 0 | 0 | 0 | 0 | 0 | 0 |

Rows of 50,000 that a search for themselves at `ef` 100 misses

| Set | 711660e | `fill-prune` | `fill-both` | `last` | `after` | `detour-near` |
|---|---|---|---|---|---|---|
| glove, 100,000 rows | 92 | 92 | 100 | 90 | 92 | 92 |
| nytimes, 100,000 rows | 118 | 111 | 105 | 118 | 118 | 118 |
| sift, 100,000 rows | 2 | 2 | 2 | 2 | 2 | 2 |
| titles, 100,000 rows | 570 | 596 | 594 | 554 | 554 | 551 |
| yandex, 100,000 rows | 2 | 2 | 2 | 2 | 2 | 2 |

Those of them for which ten equal rows were returned

| Set | 711660e | `fill-prune` | `fill-both` | `last` | `after` | `detour-near` |
|---|---|---|---|---|---|---|
| glove, 100,000 rows | 0 | 0 | 0 | 0 | 0 | 0 |
| nytimes, 100,000 rows | 74 | 74 | 74 | 74 | 74 | 74 |
| sift, 100,000 rows | 0 | 0 | 0 | 0 | 0 | 0 |
| titles, 100,000 rows | 448 | 448 | 448 | 448 | 448 | 448 |
| yandex, 100,000 rows | 0 | 0 | 0 | 0 | 0 | 0 |

The start of the SHA-256 of the graph

| Set | 711660e | `fill-prune` | `fill-both` | `last` | `after` | `detour-near` |
|---|---|---|---|---|---|---|
| glove, 100,000 rows | 77f2aa4ad7c6 | e58c9db5846d | 7c9819ab7a61 | 546b58b93d6d | 77f2aa4ad7c6 | 77f2aa4ad7c6 |
| nytimes, 100,000 rows | b9ac767dceb1 | 4813f23b3986 | 37788ba98e23 | 5c917721253b | b9ac767dceb1 | b9ac767dceb1 |
| sift, 100,000 rows | e88925da5e63 | b708ac35fab1 | e0fa00c5b1af | 2d9aa6a33e20 | e88925da5e63 | e88925da5e63 |
| titles, 100,000 rows | 995332be20dd | a052c91eeae8 | 30fb576b6db0 | 1adbd79ae338 | 0dbf1b48d6a6 | 3de8ef6f90da |
| yandex, 100,000 rows | 69aabb8dcb61 | 0a0a4acfffcd | 33eea9b107fe | 69aabb8dcb61 | 69aabb8dcb61 | 69aabb8dcb61 |

Time of a build on one goroutine over that of 711660e, median

| Set | 711660e | `detour` | `detour-near` |
|---|---|---|---|
| sift |  | 2.202 | 0.988 |
| glove |  | 4.935 | 1.041 |
| yandex |  | 4.347 | 1.020 |
| titles |  | 2.175 | 1.021 |
| 300 of each, moved by 0.001 |  | 1.586 | 1.197 |
| nytimes |  | 3.701 | 0.995 |
| 10,000 around one, ip, efConstruction 200 |  |  | 22.459 |

Time of a build on 4 goroutines over that of 711660e, median

| Set | 711660e | `detour-near` |
|---|---|---|
| sift |  | 1.007 |
| glove |  | 1.006 |
| yandex |  | 0.953 |
| nytimes |  | 1.029 |
| titles |  | 1.006 |
| 300 of each, moved by 0.001 |  | 1.106 |

Time of a repair over that of 711660e, median

| Set | 711660e | `detour-near` |
|---|---|---|
| repair of sift |  | 1.108 |
| repair of glove |  | 1.056 |
| repair of titles |  | 1.080 |
| repair of sift-1M |  | 1.124 |

The longest `Insert` in five rounds that delete a tenth and insert it again, µs, M 16, efConstruction 200

| Set | 711660e | `detour-near-first` | `detour-near` |
|---|---|---|---|
| one-hot, 800 rows | 2,223 | 7,503 | 9,117 |
| one-hot, 3,000 rows | 13,925 | 21,635 | 52,921 |
| 0 or 1, 20,000 rows of 64 values | 3,912 | 3,717 | 2,880 |
| two 1s, 20,000 rows of 256 values | 11,713 | 16,038 | 13,859 |
| 20,000 around one, by inner product | 508 | 1,396 | 2,209 |
| 300 of each, moved by 0.001 | 1,472 | 2,894 | 6,948 |
| random, 20,000 rows of 64 values | 3,424 | 3,344 | 4,309 |

The median one, M 16, efConstruction 200

| Set | 711660e | `detour-near-first` | `detour-near` |
|---|---|---|---|
| one-hot, 800 rows | 1,236 | 1,853 | 4,374 |
| one-hot, 3,000 rows | 4,666 | 4,774 | 12,036 |
| 0 or 1, 20,000 rows of 64 values | 569 | 542 | 523 |
| two 1s, 20,000 rows of 256 values | 832 | 1,177 | 869 |
| 20,000 around one, by inner product | 15 | 243 | 347 |
| 300 of each, moved by 0.001 | 111 | 169 | 163 |
| random, 20,000 rows of 64 values | 338 | 339 | 339 |

Rows lost after them, M 16, efConstruction 200

| Set | 711660e | `detour-near-first` | `detour-near` |
|---|---|---|---|
| one-hot, 800 rows | 750 | 0 | 0 |
| one-hot, 3,000 rows | 2,943 | 0 | 0 |
| 0 or 1, 20,000 rows of 64 values | 0 | 0 | 0 |
| two 1s, 20,000 rows of 256 values | 11,250 | 0 | 0 |
| 20,000 around one, by inner product | 19,931 | 0 | 0 |
| 300 of each, moved by 0.001 | 14,648 | 0 | 0 |
| random, 20,000 rows of 64 values | 99 | 0 | 0 |

The longest `Insert` in five rounds that delete a tenth and insert it again, µs, M 32, efConstruction 500

| Set | 711660e | `detour-near-first` | `detour-near` |
|---|---|---|---|
| one-hot, 800 rows | 13,559 |  | 41,290 |
| one-hot, 3,000 rows | 73,914 |  | 144,546 |
| 0 or 1, 20,000 rows of 64 values | 3,503 |  | 29,225 |
| two 1s, 20,000 rows of 256 values | 16,165 |  | 23,511 |
| 20,000 around one, by inner product | 654 |  | 3,972 |
| 300 of each, moved by 0.001 | 4,719 |  | 6,816 |
| random, 20,000 rows of 64 values | 3,718 |  | 2,000 |

The median one, M 32, efConstruction 500

| Set | 711660e | `detour-near-first` | `detour-near` |
|---|---|---|---|
| one-hot, 800 rows | 10,685 |  | 8,407 |
| one-hot, 3,000 rows | 35,429 |  | 58,782 |
| 0 or 1, 20,000 rows of 64 values | 1,078 |  | 1,016 |
| two 1s, 20,000 rows of 256 values | 3,809 |  | 3,777 |
| 20,000 around one, by inner product | 46 |  | 752 |
| 300 of each, moved by 0.001 | 308 |  | 299 |
| random, 20,000 rows of 64 values | 640 |  | 603 |

Rows lost after them, M 32, efConstruction 500

| Set | 711660e | `detour-near-first` | `detour-near` |
|---|---|---|---|
| one-hot, 800 rows | 706 |  | 0 |
| one-hot, 3,000 rows | 2,904 |  | 0 |
| 0 or 1, 20,000 rows of 64 values | 0 |  | 0 |
| two 1s, 20,000 rows of 256 values | 6,012 |  | 0 |
| 20,000 around one, by inner product | 19,880 |  | 0 |
| 300 of each, moved by 0.001 | 11,025 |  | 0 |
| random, 20,000 rows of 64 values | 13 |  | 0 |
