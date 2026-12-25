Made by tables.py. A cell marked ✗ breaks the rule of [D055](../../../docs/DECISIONS.md).

## Rows lost

What 20 searches with `ef` at the number of rows do not return. Point 1: at most 4 in 10,000 of the groups after a build and after ten rounds.

| Set | 711660e | `detour-mended` | `detour-split` | `ring` |
|---|---|---|---|---|
| no groups, 20,000 rows, after a build | 4 | 0 | 0 | 0 |
| 10 of each, moved by 0.001, 20,900 rows, after a build | 5 | 0 | 0 | 0 |
| 100 of each, moved by 0.001, 29,900 rows, after a build | 1,009 ✗ | 0 | 0 | 0 |
| 1000 of each, moved by 0.001, 119,900 rows, after a build | 44,350 ✗ | 0 | 0 | 0 |
| 300 of each, moved by 0.0001, 49,900 rows, after a build | 9,798 ✗ | 0 | 0 | 0 |
| 300 of each, moved by 0.001, 49,900 rows, after a build | 9,793 ✗ | 0 | 0 | 0 |
| 300 of each, moved by 0.01, 49,900 rows, after a build | 9,652 ✗ | 0 | 0 | 0 |
| 300 of each, moved by 0.1, 49,900 rows, after a build | 7,935 ✗ | 0 | 0 | 0 |
| 300 of each, moved by 1e-06, 49,900 rows, after a build | 8,525 ✗ | 0 | 0 | 0 |
| 34 of each, moved by 0.001, 23,300 rows, after a build | 10 ✗ | 0 | 0 | 0 |
| 100 of each, moved by 0.001, 29,900 rows, after a build on 4 goroutines | 1,013 | 0 | 0 | 0 |
| 1000 of each, moved by 0.001, 119,900 rows, after a build on 4 goroutines | 44,337 | 0 | 0 | 0 |
| 300 of each, moved by 0.001, 49,900 rows, after a build on 4 goroutines | 9,810 | 0 | 0 | 0 |
| 300 of each, moved by 0.001, 49,900 rows, a `Mutable` after 0 rounds | 9,793 ✗ | 0 | 0 | 0 |
| 300 of each, moved by 0.001, 49,900 rows, a `Mutable` after 1 rounds | 11,563 ✗ | 0 | 0 | 0 |
| 300 of each, moved by 0.001, 49,900 rows, a `Mutable` after 4 rounds | 15,239 ✗ | 0 | 0 | 0 |
| 300 of each, moved by 0.001, 49,900 rows, a `Mutable` after 7 rounds | 18,499 ✗ | 0 | 0 | 0 |
| 300 of each, moved by 0.001, 49,900 rows, a `Mutable` after 10 rounds | 21,588 ✗ | 0 | 0 | 0 |
| 300 of each, moved by 0.001, 49,900 rows, 4 goroutines insert into a `Mutable` beside searches | 9,869 | 0 | 0 | 0 |

## Rows that a search for themselves misses, `ef` 100

Point 3, on the groups moved by 0.001, the titles and the one-hot rows.

| Set | 711660e | `detour-mended` | `detour-split` | `ring` |
|---|---|---|---|---|
| no groups, 20,000 rows, after a build | 4 | 0 | 0 | 0 |
| 10 of each, moved by 0.001, 20,900 rows, after a build | 5 | 1 | 1 | 1 |
| 100 of each, moved by 0.001, 29,900 rows, after a build | 1,766 ✗ | 839 | 839 | 125 |
| 1000 of each, moved by 0.001, 59,950 rows, after a build | 21,621 ✗ | 3,647 | 3,647 | 4,523 |
| 300 of each, moved by 0.0001, 49,900 rows, after a build | 10,832 | 2,448 | 2,448 | 2,522 |
| 300 of each, moved by 0.001, 49,900 rows, after a build | 10,833 ✗ | 2,449 | 2,449 | 2,509 |
| 300 of each, moved by 0.01, 49,900 rows, after a build | 10,778 | 2,537 | 2,537 | 2,508 |
| 300 of each, moved by 0.1, 49,900 rows, after a build | 10,526 | 3,774 | 3,774 | 3,754 |
| 300 of each, moved by 1e-06, 49,900 rows, after a build | 10,530 | 3,438 | 3,438 | 3,521 |
| 34 of each, moved by 0.001, 23,300 rows, after a build | 21 | 12 | 12 | 2 |
| 100 of each, moved by 0.001, 29,900 rows, after a build on 4 goroutines | 1,756 | 857 | 846 | 135 |
| 1000 of each, moved by 0.001, 59,950 rows, after a build on 4 goroutines | 21,626 | 921 | 948 | 4,516 |
| 300 of each, moved by 0.001, 49,900 rows, after a build on 4 goroutines | 10,841 | 2,422 | 2,451 | 2,423 |
| 300 of each, moved by 0.001, 49,900 rows, a `Mutable` after 0 rounds | 10,833 | 2,449 | 2,449 | 2,691 |
| 300 of each, moved by 0.001, 49,900 rows, a `Mutable` after 10 rounds | 21,963 ✗ | 3,571 | 3,571 | 3,738 |
| one-hot, 3,000 rows, a `Mutable` after 0 rounds | 2,944 ✗ | 1,633 | 1,633 | 175 |
| one-hot, 3,000 rows, a `Mutable` after 10 rounds | 2,944 ✗ | 1,544 | 1,544 | 105 |
| titles, 50,000 rows, after a build | 122 | 103 | 103 | 98 |

## Searches of 1,000 for a row, with a filter that takes one row of each group, that miss it

D053's point 2: none after a build. Point 3: at most 2 more than a027ef5 after ten rounds and after builds on 4 goroutines.

| Set | 711660e | `detour-mended` | `detour-split` | `ring` |
|---|---|---|---|---|
| 10 of each, moved by 0.001, after a build | 0 | 0 | 0 | 0 |
| 100 of each, moved by 0.001, after a build | 91 ✗ | 0 | 0 | 0 |
| 1000 of each, moved by 0.001, after a build | 439 ✗ | 0 | 0 | 0 |
| 300 of each, moved by 0.0001, after a build | 321 ✗ | 0 | 0 | 0 |
| 300 of each, moved by 0.001, after a build | 320 ✗ | 0 | 0 | 0 |
| 300 of each, moved by 0.01, after a build | 302 ✗ | 0 | 0 | 0 |
| 300 of each, moved by 0.1, after a build | 255 ✗ | 0 | 0 | 0 |
| 300 of each, moved by 1e-06, after a build | 283 ✗ | 0 | 0 | 0 |
| 34 of each, moved by 0.001, after a build | 0 | 0 | 0 | 0 |
| 100 of each, moved by 0.001, after a build on 4 goroutines | 92 ✗ | 1 | 1 | 0 |
| 1000 of each, moved by 0.001, after a build on 4 goroutines | 438 ✗ | 0 | 0 | 0 |
| 300 of each, moved by 0.001, after a build on 4 goroutines | 319 ✗ | 0 | 0 | 0 |
| 300 of each, moved by 0.001, a `Mutable` after 0 rounds | 320 | 0 | 0 | 0 |
| 300 of each, moved by 0.001, a `Mutable` after 10 rounds | 668 ✗ | 1 | 1 | 0 |
| 300 of each, moved by 0.001, 4 goroutines insert into a `Mutable` beside searches | 321 | 0 | 0 | 7 |

## Rows of 50,000 that a search for themselves misses with a filter that takes a fifth

D053's point 2: at most 1 in 1,000 of the titles. Rows behind ten that are equal are left out.

| Set | 711660e | `detour-mended` | `detour-split` | `ring` |
|---|---|---|---|---|
| glove, 50,000 rows | 0 | 0 | 0 | 0 |
| nytimes, 50,000 rows | 1 | 1 | 1 | 1 |
| sift, 50,000 rows | 1 | 1 | 1 | 1 |
| titles, 50,000 rows | 23 | 5 | 5 | 5 |
| yandex, 50,000 rows | 0 | 0 | 0 | 0 |

## Recall@10 less that of 711660e at the same number of distances, the real sets

D053's point 3: nowhere more than 0.002 below and 0.001 in the mean.

| Set | Version | `ef` 10 | 20 | 40 | 80 | 160 | 320 | mean |
|---|---|---|---|---|---|---|---|---|
| glove | `detour-mended` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
| glove | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
| glove | `ring` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
| nytimes | `detour-mended` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
| nytimes | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
| nytimes | `ring` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
| sift | `detour-mended` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
| sift | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
| sift | `ring` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
| titles | `detour-mended` | +0.0001 | +0.0001 | +0.0001 | +0.0001 | +0.0001 | +0.0002 | +0.0001 |
| titles | `detour-split` | +0.0001 | +0.0001 | +0.0001 | +0.0001 | +0.0001 | +0.0002 | +0.0001 |
| titles | `ring` | +0.0001 | +0.0001 | +0.0007 | +0.0001 | +0.0001 | +0.0002 | +0.0002 |
| yandex | `detour-mended` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
| yandex | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
| yandex | `ring` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |

## The same for 500 queries beside the groups

It decides nothing: rows of a group that are found take places among the `ef` results.

| Set | Version | `ef` 10 | 20 | 40 | 80 | 160 | 320 | mean |
|---|---|---|---|---|---|---|---|---|
| no groups | `detour-mended` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
| no groups | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
| no groups | `ring` | -0.0002 | +0.0002 | -0.0000 | -0.0000 | +0.0000 | +0.0000 | -0.0000 |
| 10 of each, moved by 0.001 | `detour-mended` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
| 10 of each, moved by 0.001 | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
| 10 of each, moved by 0.001 | `ring` | -0.0002 | +0.0001 | -0.0000 | -0.0000 | +0.0000 | +0.0000 | -0.0000 |
| 100 of each, moved by 0.001 | `detour-mended` | -0.0008 | -0.0011 | +0.0002 | +0.0006 | +0.0003 | +0.0008 | -0.0000 |
| 100 of each, moved by 0.001 | `detour-split` | -0.0008 | -0.0011 | +0.0002 | +0.0006 | +0.0003 | +0.0008 | -0.0000 |
| 100 of each, moved by 0.001 | `ring` | -0.0010 | +0.0005 | +0.0018 | +0.0024 | +0.0026 | +0.0030 | +0.0016 |
| 1000 of each, moved by 0.001 | `detour-mended` | -0.0111 | -0.0104 | -0.0084 | +0.0003 | +0.0003 | -0.0003 | -0.0049 |
| 1000 of each, moved by 0.001 | `detour-split` | -0.0111 | -0.0104 | -0.0084 | +0.0003 | +0.0003 | -0.0003 | -0.0049 |
| 1000 of each, moved by 0.001 | `ring` | -0.0078 | -0.0066 | -0.0049 | +0.0007 | +0.0013 | +0.0003 | -0.0028 |
| 300 of each, moved by 0.0001 | `detour-mended` | -0.0012 | +0.0002 | -0.0016 | -0.0036 | -0.0066 | +0.0056 | -0.0012 |
| 300 of each, moved by 0.0001 | `detour-split` | -0.0012 | +0.0002 | -0.0016 | -0.0036 | -0.0066 | +0.0056 | -0.0012 |
| 300 of each, moved by 0.0001 | `ring` | -0.0019 | -0.0007 | -0.0041 | -0.0079 | -0.0121 | +0.0057 | -0.0035 |
| 300 of each, moved by 0.001 | `detour-mended` | -0.0012 | -0.0000 | -0.0017 | -0.0039 | -0.0066 | +0.0056 | -0.0013 |
| 300 of each, moved by 0.001 | `detour-split` | -0.0012 | -0.0000 | -0.0017 | -0.0039 | -0.0066 | +0.0056 | -0.0013 |
| 300 of each, moved by 0.001 | `ring` | -0.0012 | -0.0004 | -0.0035 | -0.0058 | -0.0125 | +0.0056 | -0.0030 |
| 300 of each, moved by 0.01 | `detour-mended` | -0.0033 | +0.0013 | +0.0018 | +0.0001 | -0.0052 | +0.0056 | +0.0000 |
| 300 of each, moved by 0.01 | `detour-split` | -0.0033 | +0.0013 | +0.0018 | +0.0001 | -0.0052 | +0.0056 | +0.0000 |
| 300 of each, moved by 0.01 | `ring` | -0.0041 | -0.0001 | -0.0010 | -0.0007 | -0.0059 | +0.0090 | -0.0005 |
| 300 of each, moved by 0.1 | `detour-mended` | -0.0060 | +0.0008 | -0.0039 | -0.0007 | -0.0020 | +0.0036 | -0.0014 |
| 300 of each, moved by 0.1 | `detour-split` | -0.0060 | +0.0008 | -0.0039 | -0.0007 | -0.0020 | +0.0036 | -0.0014 |
| 300 of each, moved by 0.1 | `ring` | -0.0047 | +0.0012 | -0.0054 | -0.0014 | -0.0038 | +0.0056 | -0.0014 |
| 300 of each, moved by 1e-06 | `detour-mended` | -0.0001 | +0.0039 | +0.0045 | -0.0028 | -0.0064 | +0.0043 | +0.0006 |
| 300 of each, moved by 1e-06 | `detour-split` | -0.0001 | +0.0039 | +0.0045 | -0.0028 | -0.0064 | +0.0043 | +0.0006 |
| 300 of each, moved by 1e-06 | `ring` | -0.0006 | +0.0005 | -0.0061 | -0.0066 | -0.0041 | +0.0041 | -0.0021 |
| 34 of each, moved by 0.001 | `detour-mended` | +0.0000 | +0.0000 | +0.0000 | -0.0000 | +0.0000 | +0.0000 | -0.0000 |
| 34 of each, moved by 0.001 | `detour-split` | +0.0000 | +0.0000 | +0.0000 | -0.0000 | +0.0000 | +0.0000 | -0.0000 |
| 34 of each, moved by 0.001 | `ring` | +0.0004 | +0.0006 | +0.0002 | +0.0002 | -0.0000 | -0.0000 | +0.0002 |

## Recall@10 by `InnerProduct` where rows differ in length or lie around one

The mean over ten seeds; for the other versions less that of 711660e at the same number of distances. Point 2: nowhere more than 0.005 below, 0.01 on `around-0.3`.

| Set | Version | `ef` 10 | 20 | 40 | 80 | 160 | 320 |
|---|---|---|---|---|---|---|---|
| around-0.15, 0 rounds | 711660e | 0.9682 | 0.9710 | 0.9756 | 0.9826 | 0.9854 | 0.9855 |
|  | `detour-mended` | -0.0071 | -0.0005 | +0.0011 | +0.0028 | +0.0031 | +0.0054 ✗ |
|  | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
|  | `ring` | +0.0008 | +0.0023 | +0.0012 | +0.0022 | +0.0046 | +0.0050 |
| around-0.15, 3 rounds | 711660e | 0.9750 | 0.9776 | 0.9811 | 0.9839 | 0.9839 | 0.9839 |
|  | `detour-mended` | -0.3385 | -0.2695 | -0.1951 | -0.1466 | -0.0796 | -0.0280 ✗ |
|  | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
|  | `ring` | +0.0004 | +0.0009 | +0.0025 | +0.0080 | +0.0096 | +0.0097 |
| around-0.15, 10 rounds | 711660e | 0.9809 | 0.9818 | 0.9837 | 0.9851 | 0.9851 | 0.9851 |
|  | `detour-mended` | -0.3563 | -0.3135 | -0.2865 | -0.1475 | -0.0896 | -0.0653 ✗ |
|  | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
|  | `ring` | +0.0007 | +0.0009 | +0.0022 | +0.0054 | +0.0065 | +0.0066 |
| around-0.3, 0 rounds | 711660e | 0.8589 | 0.8887 | 0.9210 | 0.9404 | 0.9583 | 0.9731 |
|  | `detour-mended` | -0.0336 | -0.0386 | -0.0433 | -0.0338 | -0.0282 | -0.0183 ✗ |
|  | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
|  | `ring` | +0.0019 | +0.0015 | -0.0037 | -0.0091 | -0.0090 | +0.0037 |
| around-0.3, 3 rounds | 711660e | 0.8786 | 0.9127 | 0.9396 | 0.9549 | 0.9631 | 0.9695 |
|  | `detour-mended` | -0.4690 | -0.4227 | -0.3333 | -0.2392 | -0.1334 | -0.0629 ✗ |
|  | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
|  | `ring` | -0.0024 | -0.0021 | -0.0054 | -0.0041 | -0.0021 | +0.0037 |
| around-0.3, 10 rounds | 711660e | 0.8964 | 0.9213 | 0.9353 | 0.9443 | 0.9528 | 0.9578 |
|  | `detour-mended` | -0.4705 | -0.3576 | -0.2788 | -0.2064 | -0.1333 | -0.0818 ✗ |
|  | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
|  | `ring` | -0.0020 | -0.0015 | -0.0060 | -0.0054 | +0.0040 | +0.0144 |
| lengths-16, 0 rounds | 711660e | 0.8365 | 0.9367 | 0.9838 | 0.9968 | 0.9994 | 0.9999 |
|  | `detour-mended` | -0.0378 | -0.0238 | -0.0112 | -0.0036 | -0.0008 | -0.0001 ✗ |
|  | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
|  | `ring` | +0.0006 | +0.0005 | +0.0003 | +0.0002 | +0.0001 | +0.0000 |
| lengths-16, 3 rounds | 711660e | 0.8573 | 0.9507 | 0.9876 | 0.9969 | 0.9990 | 0.9995 |
|  | `detour-mended` | -0.1800 | -0.1096 | -0.0469 | -0.0163 | -0.0048 | -0.0015 ✗ |
|  | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
|  | `ring` | -0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
| lengths-16, 10 rounds | 711660e | 0.8687 | 0.9548 | 0.9873 | 0.9959 | 0.9979 | 0.9988 |
|  | `detour-mended` | -0.2305 | -0.1413 | -0.0631 | -0.0231 | -0.0083 | -0.0029 ✗ |
|  | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
|  | `ring` | -0.0000 | +0.0000 | +0.0001 | +0.0001 | +0.0001 | +0.0001 |
| lengths-32, 0 rounds | 711660e | 0.7293 | 0.8728 | 0.9602 | 0.9913 | 0.9988 | 0.9998 |
|  | `detour-mended` | -0.0202 | -0.0167 | -0.0088 | -0.0032 | -0.0008 | -0.0001 ✗ |
|  | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
|  | `ring` | +0.0001 | +0.0000 | +0.0001 | +0.0003 | +0.0001 | +0.0000 |
| lengths-32, 3 rounds | 711660e | 0.7558 | 0.8914 | 0.9679 | 0.9935 | 0.9987 | 0.9998 |
|  | `detour-mended` | -0.0690 | -0.0480 | -0.0236 | -0.0080 | -0.0024 | -0.0004 ✗ |
|  | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
|  | `ring` | -0.0000 | +0.0000 | +0.0000 | +0.0000 | -0.0000 | +0.0000 |
| lengths-32, 10 rounds | 711660e | 0.7664 | 0.8973 | 0.9706 | 0.9934 | 0.9983 | 0.9993 |
|  | `detour-mended` | -0.0959 | -0.0641 | -0.0304 | -0.0101 | -0.0027 | -0.0005 ✗ |
|  | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
|  | `ring` | -0.0000 | -0.0000 | -0.0000 | +0.0001 | +0.0000 | +0.0000 |
| lengths-64, 0 rounds | 711660e | 0.6226 | 0.7898 | 0.9130 | 0.9766 | 0.9954 | 0.9993 |
|  | `detour-mended` | -0.0101 | -0.0096 | -0.0070 | -0.0032 | -0.0008 | -0.0001 ✗ |
|  | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
|  | `ring` | -0.0007 | -0.0004 | -0.0001 | +0.0002 | +0.0003 | +0.0001 |
| lengths-64, 3 rounds | 711660e | 0.6470 | 0.8084 | 0.9275 | 0.9817 | 0.9968 | 0.9995 |
|  | `detour-mended` | -0.0429 | -0.0335 | -0.0191 | -0.0074 | -0.0020 | -0.0002 ✗ |
|  | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
|  | `ring` | -0.0002 | -0.0002 | -0.0001 | -0.0000 | +0.0000 | +0.0000 |
| lengths-64, 10 rounds | 711660e | 0.6593 | 0.8192 | 0.9322 | 0.9825 | 0.9960 | 0.9990 |
|  | `detour-mended` | -0.0640 | -0.0481 | -0.0275 | -0.0100 | -0.0029 | -0.0003 ✗ |
|  | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
|  | `ring` | -0.0002 | -0.0002 | -0.0002 | -0.0001 | -0.0000 | -0.0000 |

Rows of 30,000 there that no search finds, by `Unreachable`, the mean over the seeds. They decide nothing.

| Set | 711660e | `detour-mended` | `detour-split` | `ring` |
|---|---|---|---|---|
| around-0.15, 0 rounds | 29,556 | 0 | 29,556 | 0 |
| around-0.15, 10 rounds | 29,730 | 0 | 29,730 | 0 |
| around-0.15, 3 rounds | 29,665 | 0 | 29,665 | 0 |
| around-0.3, 0 rounds | 28,516 | 0 | 28,516 | 0 |
| around-0.3, 10 rounds | 29,175 | 0 | 29,175 | 0 |
| around-0.3, 3 rounds | 28,948 | 0 | 28,948 | 0 |
| lengths-16, 0 rounds | 11,913 | 0 | 11,913 | 0 |
| lengths-16, 10 rounds | 21,869 | 0 | 21,869 | 0 |
| lengths-16, 3 rounds | 19,734 | 0 | 19,734 | 0 |
| lengths-32, 0 rounds | 8,390 | 0 | 8,390 | 0 |
| lengths-32, 10 rounds | 19,021 | 0 | 19,021 | 0 |
| lengths-32, 3 rounds | 16,144 | 0 | 16,144 | 0 |
| lengths-64, 0 rounds | 6,047 | 0 | 6,047 | 0 |
| lengths-64, 10 rounds | 16,453 | 0 | 16,453 | 0 |
| lengths-64, 3 rounds | 12,939 | 0 | 12,939 | 0 |

Rows lost of 10,000 around one

| Set | 711660e | `detour-mended` | `detour-split` | `ring` |
|---|---|---|---|---|
| 10,000 around one, cosine, efConstruction 200 | 0 | 0 | 0 | 0 |
| 10,000 around one, cosine, efConstruction 40 | 0 | 0 | 0 | 0 |
| 10,000 around one, ip, efConstruction 200 | 9,967 | 0 | 9,967 | 0 |
| 10,000 around one, ip, efConstruction 40 | 9,967 | 0 | 9,967 | 0 |
| 10,000 around one, l2, efConstruction 200 | 0 | 0 | 0 | 0 |
| 10,000 around one, l2, efConstruction 40 | 0 | 0 | 0 | 0 |

## Graphs

The start of the SHA-256 of `WriteAligned`'s file.

| Set | 711660e | `detour-mended` | `detour-split` | `ring` |
|---|---|---|---|---|
| no groups | `16a8856df44d` | `1f55cb703ee3` | `1f55cb703ee3` | `16a8856df44d` |
| 10 of each, moved by 0.001 | `24c99b70e432` | `5d305e8597bc` | `5d305e8597bc` | `24c99b70e432` |
| 100 of each, moved by 0.001 | `6dc392d71d7b` | `7b3a5a3b3a71` | `7b3a5a3b3a71` | `6dc392d71d7b` |
| 1000 of each, moved by 0.001 | `e569d4fca384` | `db0a132b445d` | `db0a132b445d` | `e569d4fca384` |
| 300 of each, moved by 0.0001 | `a51018726c68` | `5bd29a4bfbde` | `5bd29a4bfbde` | `a51018726c68` |
| 300 of each, moved by 0.001 | `27c66a8dbf04` | `8164e898658b` | `8164e898658b` | `27c66a8dbf04` |
| 300 of each, moved by 0.01 | `c9d5d34305c6` | `c7bf3ff0bbee` | `c7bf3ff0bbee` | `c9d5d34305c6` |
| 300 of each, moved by 0.1 | `6e25419701bc` | `2289a343f789` | `2289a343f789` | `6e25419701bc` |
| 300 of each, moved by 1e-06 | `0813262f40a7` | `a798f2d069e2` | `a798f2d069e2` | `0813262f40a7` |
| 34 of each, moved by 0.001 | `40d17b77bb52` | `0c9ddba1b1b5` | `0c9ddba1b1b5` | `40d17b77bb52` |
| glove | `77f2aa4ad7c6` | `77f2aa4ad7c6` | `77f2aa4ad7c6` | `77f2aa4ad7c6` |
| nytimes | `b9ac767dceb1` | `b9ac767dceb1` | `b9ac767dceb1` | `b9ac767dceb1` |
| sift | `e88925da5e63` | `e88925da5e63` | `e88925da5e63` | `e88925da5e63` |
| titles | `995332be20dd` | `3de8ef6f90da` | `3de8ef6f90da` | `995332be20dd` |
| yandex | `69aabb8dcb61` | `69aabb8dcb61` | `69aabb8dcb61` | `69aabb8dcb61` |

## Times

Builds are on one goroutine unless they say otherwise. Point 4 sets the limits.

|  | 711660e | `ring`'s over it, the median | middle half | limit |
|---|---|---|---|---|
| sift | 2.51 s | 1.027 | 0.932 to 1.087 | 1.05 |
| yandex | 4.03 s | 1.016 | 0.931 to 1.105 | 1.05 |
| glove | 4.01 s | 1.011 | 0.875 to 1.136 | 1.05 |
| 300 of each, moved by 0.001 | 4.52 s | 1.091 | 0.928 to 1.124 | 1.25 |
| titles | 4.36 s | 1.035 | 0.972 to 1.069 | 1.25 |
| nytimes | 7.12 s | 1.019 | 0.941 to 1.058 |  |
| 10,000 around one, ip, efConstruction 200 | 0.10 s | 1.451 | 1.255 to 1.532 |  |
| rows of any length | 2.05 s | 1.034 | 0.948 to 1.187 |  |
| sift on 4 goroutines | 0.76 s | 1.030 | 0.958 to 1.141 |  |
| glove on 4 goroutines | 1.06 s | 1.002 | 0.976 to 1.034 |  |
| titles on 4 goroutines | 1.18 s | 0.997 | 0.919 to 1.018 |  |
| 300 of each, moved by 0.001 on 4 goroutines | 1.42 s | 1.158 | 1.129 to 1.204 |  |
| repair of sift | 0.19 s | 1.056 | 1.020 to 1.058 |  |
| repair of glove | 0.33 s | 0.979 | 0.966 to 1.036 |  |
| repair of titles | 0.20 s | 1.005 | 0.959 to 1.116 |  |
| repair of sift-1M | 5.78 s | 1.055 | 1.016 to 1.166 |  |
| searches of sift, ef 40 | 50.95 µs a query | 0.986 | 0.950 to 1.066 |  |
| searches of sift, ef 160 | 166.49 µs a query | 1.006 | 0.899 to 1.040 |  |
| searches of glove, ef 40 | 63.99 µs a query | 1.031 | 0.943 to 1.105 |  |
| searches of glove, ef 160 | 202.99 µs a query | 1.055 | 1.003 to 1.091 |  |
| searches of titles, ef 40 | 81.36 µs a query | 1.031 | 0.945 to 1.106 |  |
| searches of titles, ef 160 | 231.44 µs a query | 1.062 | 0.972 to 1.114 |  |

## The longest single `Insert` of b1694db in ms, the median of five runs in turns

Point 4 of D055: at most twice 711660e's. The last two columns are of the run in the middle, for the ring's lost rows see `Unreachable` there.

| Input | 711660e | `ring` | over it | 711660e, all inserts | `ring`, all inserts |
|---|---|---|---|---|---|
| one-hot, 800 rows, M 16, efConstruction 200, while it fills | 0.69 | 0.66 | 0.96 | median 343 µs, 99% 555 µs, 750 lost | median 373 µs, 99% 522 µs, 0 lost |
| one-hot, 800 rows, M 16, efConstruction 200, in 5 rounds | 1.78 | 1.74 | 0.98 | median 898 µs, 99% 1592 µs, 750 lost | median 1084 µs, 99% 1555 µs, 0 lost |
| one-hot, 3,000 rows, M 16, efConstruction 200, while it fills | 3.30 | 5.40 | 1.64 | median 1840 µs, 99% 2600 µs, 2943 lost | median 2627 µs, 99% 3969 µs, 0 lost |
| one-hot, 3,000 rows, M 16, efConstruction 200, in 5 rounds | 6.50 | 6.87 | 1.06 | median 3657 µs, 99% 5174 µs, 2943 lost | median 5186 µs, 99% 5895 µs, 0 lost |
| 0 or 1, 20,000 rows of 64 values, M 16, efConstruction 200, while it fills | 1.25 | 0.64 | 0.51 | median 185 µs, 99% 408 µs, 0 lost | median 179 µs, 99% 322 µs, 0 lost |
| 0 or 1, 20,000 rows of 64 values, M 16, efConstruction 200, in 5 rounds | 1.08 | 1.13 | 1.05 | median 381 µs, 99% 726 µs, 0 lost | median 382 µs, 99% 584 µs, 0 lost |
| two 1s, 20,000 rows of 256 values, M 16, efConstruction 200, while it fills | 1.49 | 1.50 | 1.01 | median 327 µs, 99% 613 µs, 7953 lost | median 382 µs, 99% 720 µs, 0 lost |
| two 1s, 20,000 rows of 256 values, M 16, efConstruction 200, in 5 rounds | 1.68 | 1.99 | 1.19 | median 575 µs, 99% 951 µs, 11250 lost | median 645 µs, 99% 955 µs, 0 lost |
| 20,000 around one, by inner product, M 16, efConstruction 200, while it fills | 0.06 | 0.15 ✗ | 2.61 | median 6 µs, 99% 16 µs, 19930 lost | median 12 µs, 99% 27 µs, 0 lost |
| 20,000 around one, by inner product, M 16, efConstruction 200, in 5 rounds | 0.10 | 0.11 | 1.09 | median 11 µs, 99% 34 µs, 19931 lost | median 13 µs, 99% 30 µs, 0 lost |
| 300 of each, moved by 0.001, M 16, efConstruction 200, while it fills | 0.62 | 0.93 | 1.51 | median 69 µs, 99% 186 µs, 9168 lost | median 89 µs, 99% 221 µs, 0 lost |
| 300 of each, moved by 0.001, M 16, efConstruction 200, in 5 rounds | 0.60 | 0.64 | 1.06 | median 77 µs, 99% 213 µs, 14648 lost | median 101 µs, 99% 238 µs, 0 lost |
| random, 20,000 rows of 64 values, M 16, efConstruction 200, while it fills | 0.72 | 0.90 | 1.25 | median 154 µs, 99% 374 µs, 17 lost | median 261 µs, 99% 533 µs, 0 lost |
| random, 20,000 rows of 64 values, M 16, efConstruction 200, in 5 rounds | 0.74 | 1.19 | 1.61 | median 231 µs, 99% 495 µs, 99 lost | median 267 µs, 99% 642 µs, 0 lost |
| one-hot, 800 rows, M 32, efConstruction 500, while it fills | 4.51 | 3.79 | 0.84 | median 3367 µs, 99% 3811 µs, 706 lost | median 3306 µs, 99% 3470 µs, 0 lost |
| one-hot, 800 rows, M 32, efConstruction 500, in 5 rounds | 10.94 | 11.62 | 1.06 | median 6771 µs, 99% 10637 µs, 706 lost | median 7021 µs, 99% 11006 µs, 0 lost |
| one-hot, 3,000 rows, M 32, efConstruction 500, while it fills | 20.87 | 28.12 | 1.35 | median 12998 µs, 99% 18789 µs, 2904 lost | median 13825 µs, 99% 19787 µs, 0 lost |
| one-hot, 3,000 rows, M 32, efConstruction 500, in 5 rounds | 47.99 | 50.48 | 1.05 | median 28820 µs, 99% 44484 µs, 2904 lost | median 27190 µs, 99% 45389 µs, 0 lost |
| 0 or 1, 20,000 rows of 64 values, M 32, efConstruction 500, while it fills | 1.41 | 2.39 | 1.70 | median 442 µs, 99% 754 µs, 0 lost | median 397 µs, 99% 795 µs, 0 lost |
| 0 or 1, 20,000 rows of 64 values, M 32, efConstruction 500, in 5 rounds | 2.43 | 2.77 | 1.14 | median 802 µs, 99% 1255 µs, 0 lost | median 864 µs, 99% 1416 µs, 0 lost |
| two 1s, 20,000 rows of 256 values, M 32, efConstruction 500, while it fills | 3.70 | 4.72 | 1.28 | median 1340 µs, 99% 2271 µs, 2552 lost | median 1484 µs, 99% 3140 µs, 0 lost |
| two 1s, 20,000 rows of 256 values, M 32, efConstruction 500, in 5 rounds | 6.34 | 7.26 | 1.15 | median 2601 µs, 99% 4520 µs, 6012 lost | median 3043 µs, 99% 5654 µs, 0 lost |
| 20,000 around one, by inner product, M 32, efConstruction 500, while it fills | 0.27 | 0.17 | 0.62 | median 23 µs, 99% 48 µs, 19847 lost | median 23 µs, 99% 63 µs, 0 lost |
| 20,000 around one, by inner product, M 32, efConstruction 500, in 5 rounds | 0.40 | 0.22 | 0.55 | median 25 µs, 99% 70 µs, 19880 lost | median 35 µs, 99% 94 µs, 0 lost |
| 300 of each, moved by 0.001, M 32, efConstruction 500, while it fills | 1.24 | 1.57 | 1.27 | median 228 µs, 99% 466 µs, 4750 lost | median 244 µs, 99% 485 µs, 0 lost |
| 300 of each, moved by 0.001, M 32, efConstruction 500, in 5 rounds | 1.31 | 1.41 | 1.08 | median 237 µs, 99% 527 µs, 11025 lost | median 266 µs, 99% 565 µs, 0 lost |
| random, 20,000 rows of 64 values, M 32, efConstruction 500, while it fills | 1.04 | 1.80 | 1.73 | median 342 µs, 99% 605 µs, 1 lost | median 374 µs, 99% 1044 µs, 0 lost |
| random, 20,000 rows of 64 values, M 32, efConstruction 500, in 5 rounds | 2.15 | 2.09 | 0.97 | median 551 µs, 99% 991 µs, 13 lost | median 656 µs, 99% 1242 µs, 0 lost |
| 400 one-hot rows, M 8, efConstruction 40 | 0.46 | 0.17 | 0.37 | 372 lost at the most, after round 0 | 0 lost at the most, after round 0 |
| 800 one-hot rows, M 16, efConstruction 200 | 2.00 | 1.67 | 0.83 | 750 lost at the most, after round 0 | 0 lost at the most, after round 0 |
| 400 one-hot rows, M 4, efConstruction 40 | 0.20 | 0.23 | 1.15 | 382 lost at the most, after round 0 | 0 lost at the most, after round 0 |

## Rows lost after opening a `Mutable` of v0.11.1

Point 5: none, with nothing called after `ReadMutable`.

| Set | 711660e | `detour-mended` | `detour-split` | `ring` |
|---|---|---|---|---|
| 100 of each, moved by 0.001, 29,900 rows | 1,271 ✗ | 1,271 ✗ | 1,271 ✗ | 0 |

## What an `Insert` of b1694db costs, by D057

Times in ms. What an insert costs is the least of its times over the runs. The last three columns are about the line of point 4 of D055, that the longest `Insert` takes at most twice as long by the median of five runs. They say how often five runs of the second version would break it over five of the first, over all ways to take them from the runs here.

| Input | runs | 711660e: the insert in the middle costs | `ring` | over it | 711660e: the longest costs | `ring`: the longest costs | over it | 711660e: the longest of a run, the median | `ring` | over it | 711660e over itself | `ring` over itself | `ring` over 711660e |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 400 one-hot rows, M 8, efConstruction 40 | 10 | 0.036 | 0.051 | 1.42 | 0.071 | 0.097 | 1.36 | 0.17 | 0.21 | 1.20 | 8% | 12% | 9% |
| 800 one-hot rows, M 16, efConstruction 200 | 10 | 0.429 | 0.487 | 1.14 | 0.984 | 1.193 | 1.21 | 1.77 | 2.05 | 1.16 | 0% | 0% | 0% |
| 400 one-hot rows, M 4, efConstruction 40 | 10 | 0.009 | 0.022 | 2.41 | 0.019 | 0.037 | 1.90 | 0.20 | 0.33 | 1.64 | 0% | 0% | 24% |
| one-hot, 800 rows, M 16, efConstruction 200, while it fills | 10 | 0.334 | 0.356 | 1.07 | 0.497 | 0.551 | 1.11 | 0.75 | 0.74 | 0.99 | 0% | 2% | 2% |
| one-hot, 800 rows, M 16, efConstruction 200, in 5 rounds | 10 | 0.802 | 1.014 | 1.26 | 1.039 | 1.158 | 1.11 | 1.67 | 2.23 | 1.34 | 0% | 0% | 0% |
| one-hot, 3,000 rows, M 16, efConstruction 200, while it fills | 10 | 1.363 | 2.314 | 1.70 | 1.934 | 3.211 | 1.66 | 3.82 | 5.12 | 1.34 | 0% | 0% | 0% |
| one-hot, 3,000 rows, M 16, efConstruction 200, in 5 rounds | 10 | 2.785 | 4.058 | 1.46 | 4.124 | 5.324 | 1.29 | 7.43 | 8.07 | 1.09 | 0% | 0% | 0% |
| 0 or 1, 20,000 rows of 64 values, M 16, efConstruction 200, while it fills | 10 | 0.151 | 0.156 | 1.03 | 0.344 | 0.348 | 1.01 | 0.81 | 0.86 | 1.07 | 6% | 2% | 0% |
| 0 or 1, 20,000 rows of 64 values, M 16, efConstruction 200, in 5 rounds | 10 | 0.264 | 0.292 | 1.11 | 0.498 | 0.607 | 1.22 | 1.28 | 1.48 | 1.16 | 0% | 0% | 0% |
| two 1s, 20,000 rows of 256 values, M 16, efConstruction 200, while it fills | 10 | 0.286 | 0.348 | 1.22 | 0.648 | 0.638 | 0.98 | 1.68 | 1.50 | 0.89 | 2% | 0% | 0% |
| two 1s, 20,000 rows of 256 values, M 16, efConstruction 200, in 5 rounds | 10 | 0.474 | 0.549 | 1.16 | 0.955 | 1.092 | 1.14 | 1.95 | 1.77 | 0.91 | 0% | 0% | 0% |
| 20,000 around one, by inner product, M 16, efConstruction 200, while it fills | 10 | 0.006 | 0.011 | 1.78 | 0.028 | 0.036 | 1.29 | 0.12 | 0.08 | 0.65 | 19% | 8% | 4% |
| 20,000 around one, by inner product, M 16, efConstruction 200, in 5 rounds | 10 | 0.007 | 0.011 | 1.58 | 0.036 | 0.040 | 1.11 | 0.12 | 0.19 | 1.62 | 6% | 0% | 15% |
| 300 of each, moved by 0.001, M 16, efConstruction 200, while it fills | 10 | 0.060 | 0.075 | 1.25 | 0.237 | 0.308 | 1.30 | 0.61 | 1.77 | 2.92 | 8% | 19% | 75% |
| 300 of each, moved by 0.001, M 16, efConstruction 200, in 5 rounds | 10 | 0.067 | 0.086 | 1.27 | 0.294 | 0.345 | 1.17 | 1.01 | 0.63 | 0.62 | 0% | 0% | 0% |
| random, 20,000 rows of 64 values, M 16, efConstruction 200, while it fills | 10 | 0.122 | 0.162 | 1.33 | 0.310 | 0.324 | 1.05 | 0.78 | 0.86 | 1.10 | 0% | 0% | 1% |
| random, 20,000 rows of 64 values, M 16, efConstruction 200, in 5 rounds | 10 | 0.173 | 0.237 | 1.37 | 0.416 | 0.468 | 1.12 | 1.04 | 0.91 | 0.88 | 0% | 0% | 0% |
| one-hot, 800 rows, M 32, efConstruction 500, while it fills | 10 | 2.453 | 2.533 | 1.03 | 2.843 | 3.024 | 1.06 | 5.32 | 5.20 | 0.98 | 0% | 0% | 0% |
| one-hot, 800 rows, M 32, efConstruction 500, in 5 rounds | 10 | 5.354 | 5.151 | 0.96 | 6.833 | 7.066 | 1.03 | 12.27 | 13.66 | 1.11 | 0% | 0% | 0% |
| one-hot, 3,000 rows, M 32, efConstruction 500, while it fills | 10 | 10.438 | 11.811 | 1.13 | 13.917 | 17.148 | 1.23 | 26.33 | 32.40 | 1.23 | 0% | 0% | 0% |
| one-hot, 3,000 rows, M 32, efConstruction 500, in 5 rounds | 10 | 20.972 | 23.557 | 1.12 | 28.206 | 28.981 | 1.03 | 54.10 | 55.79 | 1.03 | 0% | 0% | 0% |
| 0 or 1, 20,000 rows of 64 values, M 32, efConstruction 500, while it fills | 10 | 0.327 | 0.362 | 1.11 | 0.756 | 0.835 | 1.10 | 2.31 | 1.65 | 0.71 | 8% | 8% | 2% |
| 0 or 1, 20,000 rows of 64 values, M 32, efConstruction 500, in 5 rounds | 10 | 0.646 | 0.689 | 1.07 | 1.231 | 1.291 | 1.05 | 2.82 | 3.04 | 1.08 | 0% | 0% | 0% |
| two 1s, 20,000 rows of 256 values, M 32, efConstruction 500, while it fills | 10 | 1.151 | 1.276 | 1.11 | 1.915 | 2.348 | 1.23 | 4.88 | 6.74 | 1.38 | 0% | 0% | 0% |
| two 1s, 20,000 rows of 256 values, M 32, efConstruction 500, in 5 rounds | 10 | 2.454 | 2.583 | 1.05 | 4.025 | 4.072 | 1.01 | 8.65 | 9.94 | 1.15 | 0% | 0% | 0% |
| 20,000 around one, by inner product, M 32, efConstruction 500, while it fills | 10 | 0.026 | 0.031 | 1.19 | 0.055 | 0.060 | 1.08 | 0.24 | 0.29 | 1.17 | 19% | 17% | 11% |
| 20,000 around one, by inner product, M 32, efConstruction 500, in 5 rounds | 10 | 0.020 | 0.026 | 1.35 | 0.067 | 0.068 | 1.02 | 0.34 | 0.26 | 0.77 | 8% | 0% | 0% |
| 300 of each, moved by 0.001, M 32, efConstruction 500, while it fills | 10 | 0.180 | 0.202 | 1.12 | 0.510 | 0.593 | 1.16 | 2.10 | 2.50 | 1.19 | 17% | 0% | 9% |
| 300 of each, moved by 0.001, M 32, efConstruction 500, in 5 rounds | 10 | 0.190 | 0.212 | 1.12 | 0.581 | 0.661 | 1.14 | 2.11 | 1.47 | 0.70 | 19% | 0% | 0% |
| random, 20,000 rows of 64 values, M 32, efConstruction 500, while it fills | 10 | 0.307 | 0.308 | 1.01 | 0.750 | 0.734 | 0.98 | 2.52 | 1.54 | 0.61 | 12% | 12% | 4% |
| random, 20,000 rows of 64 values, M 32, efConstruction 500, in 5 rounds | 10 | 0.444 | 0.491 | 1.11 | 1.081 | 0.997 | 0.92 | 2.21 | 2.04 | 0.92 | 0% | 0% | 0% |

So on at least one of the 31 inputs, if they are independent, 711660e would break the line over itself in 76% of all cases, `ring` over itself in 58%, and `ring` over 711660e in 89%.

D057: the longest insert of the ring costs 0.92 to 1.90 times 711660e's, more than twice on 0 of 31 inputs. The longest insert of a run, by the median of the runs, takes 1.058 times as long in the geometric mean over the inputs, where 1.25 is the limit. It holds.

How near that is, which D057 does not judge. By any five of the runs, the same five of both versions, the longest insert of the ring costs more than twice as much:

- 400 one-hot rows, M 4, efConstruction 40: in 44% of all ways to take five, 1.99 times in the median

By the five runs in turns on draw 0, those of `slowest-second.txt` and `onehot-second.txt`, it does so on:

- 400 one-hot rows, M 4, efConstruction 40: 0.041 for 0.017, 2.39 times

## The points that each candidate breaks

By D055 as it was written. Its half of point 4 on the longest `Insert` was judged for b1694db.

- 711660e: 1 (D053, 1), 1 (D053, 2) or 3, 3, 5
- `detour-mended`: 2, 5
- `detour-split`: 5
- `ring`: 4, the longest `Insert`
