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
| 10 of each, moved by 0.001, 20,900 rows, after a build | 5 | 1 | 1 | 0 |
| 100 of each, moved by 0.001, 29,900 rows, after a build | 1,766 ✗ | 839 | 839 | 124 |
| 1000 of each, moved by 0.001, 59,950 rows, after a build | 21,621 ✗ | 3,647 | 3,647 | 3,913 |
| 300 of each, moved by 0.0001, 49,900 rows, after a build | 10,832 | 2,448 | 2,448 | 2,305 |
| 300 of each, moved by 0.001, 49,900 rows, after a build | 10,833 ✗ | 2,449 | 2,449 | 2,295 |
| 300 of each, moved by 0.01, 49,900 rows, after a build | 10,778 | 2,537 | 2,537 | 2,291 |
| 300 of each, moved by 0.1, 49,900 rows, after a build | 10,526 | 3,774 | 3,774 | 3,671 |
| 300 of each, moved by 1e-06, 49,900 rows, after a build | 10,530 | 3,438 | 3,438 | 3,292 |
| 34 of each, moved by 0.001, 23,300 rows, after a build | 21 | 12 | 12 | 1 |
| 100 of each, moved by 0.001, 29,900 rows, after a build on 4 goroutines | 1,756 | 857 | 846 | 116 |
| 1000 of each, moved by 0.001, 59,950 rows, after a build on 4 goroutines | 21,626 | 921 | 948 | 3,855 |
| 300 of each, moved by 0.001, 49,900 rows, after a build on 4 goroutines | 10,841 | 2,422 | 2,451 | 2,306 |
| 300 of each, moved by 0.001, 49,900 rows, a `Mutable` after 0 rounds | 10,833 | 2,449 | 2,449 | 2,691 |
| 300 of each, moved by 0.001, 49,900 rows, a `Mutable` after 10 rounds | 21,963 ✗ | 3,571 | 3,571 | 3,651 |
| one-hot, 3,000 rows, a `Mutable` after 0 rounds | 2,944 ✗ | 1,633 | 1,633 | 175 |
| one-hot, 3,000 rows, a `Mutable` after 10 rounds | 2,944 ✗ | 1,544 | 1,544 | 79 |
| titles, 50,000 rows, after a build | 122 | 103 | 103 | 95 |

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
| 300 of each, moved by 0.001, a `Mutable` after 10 rounds | 668 ✗ | 1 | 1 | 1 |
| 300 of each, moved by 0.001, 4 goroutines insert into a `Mutable` beside searches | 321 | 0 | 0 | 0 |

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
| titles | `ring` | +0.0002 | +0.0008 | +0.0006 | +0.0000 | +0.0001 | +0.0002 | +0.0003 |
| yandex | `detour-mended` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
| yandex | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
| yandex | `ring` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |

## The same for 500 queries beside the groups

It decides nothing: rows of a group that are found take places among the `ef` results.

| Set | Version | `ef` 10 | 20 | 40 | 80 | 160 | 320 | mean |
|---|---|---|---|---|---|---|---|---|
| no groups | `detour-mended` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
| no groups | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
| no groups | `ring` | -0.0019 | +0.0008 | +0.0000 | +0.0002 | +0.0000 | +0.0000 | -0.0002 |
| 10 of each, moved by 0.001 | `detour-mended` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
| 10 of each, moved by 0.001 | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
| 10 of each, moved by 0.001 | `ring` | -0.0033 | -0.0010 | -0.0002 | -0.0000 | +0.0000 | +0.0000 | -0.0008 |
| 100 of each, moved by 0.001 | `detour-mended` | -0.0008 | -0.0011 | +0.0002 | +0.0006 | +0.0003 | +0.0008 | -0.0000 |
| 100 of each, moved by 0.001 | `detour-split` | -0.0008 | -0.0011 | +0.0002 | +0.0006 | +0.0003 | +0.0008 | -0.0000 |
| 100 of each, moved by 0.001 | `ring` | -0.0027 | +0.0022 | +0.0024 | +0.0022 | +0.0026 | +0.0030 | +0.0016 |
| 1000 of each, moved by 0.001 | `detour-mended` | -0.0111 | -0.0104 | -0.0084 | +0.0003 | +0.0003 | -0.0003 | -0.0049 |
| 1000 of each, moved by 0.001 | `detour-split` | -0.0111 | -0.0104 | -0.0084 | +0.0003 | +0.0003 | -0.0003 | -0.0049 |
| 1000 of each, moved by 0.001 | `ring` | -0.0073 | -0.0042 | -0.0041 | +0.0006 | +0.0010 | +0.0006 | -0.0022 |
| 300 of each, moved by 0.0001 | `detour-mended` | -0.0012 | +0.0002 | -0.0016 | -0.0036 | -0.0066 | +0.0056 | -0.0012 |
| 300 of each, moved by 0.0001 | `detour-split` | -0.0012 | +0.0002 | -0.0016 | -0.0036 | -0.0066 | +0.0056 | -0.0012 |
| 300 of each, moved by 0.0001 | `ring` | -0.0043 | -0.0019 | -0.0046 | -0.0069 | -0.0118 | +0.0057 | -0.0040 |
| 300 of each, moved by 0.001 | `detour-mended` | -0.0012 | -0.0000 | -0.0017 | -0.0039 | -0.0066 | +0.0056 | -0.0013 |
| 300 of each, moved by 0.001 | `detour-split` | -0.0012 | -0.0000 | -0.0017 | -0.0039 | -0.0066 | +0.0056 | -0.0013 |
| 300 of each, moved by 0.001 | `ring` | +0.0001 | +0.0085 | +0.0075 | -0.0030 | -0.0100 | +0.0055 | +0.0014 |
| 300 of each, moved by 0.01 | `detour-mended` | -0.0033 | +0.0013 | +0.0018 | +0.0001 | -0.0052 | +0.0056 | +0.0000 |
| 300 of each, moved by 0.01 | `detour-split` | -0.0033 | +0.0013 | +0.0018 | +0.0001 | -0.0052 | +0.0056 | +0.0000 |
| 300 of each, moved by 0.01 | `ring` | -0.0065 | -0.0019 | -0.0019 | -0.0017 | -0.0066 | +0.0089 | -0.0016 |
| 300 of each, moved by 0.1 | `detour-mended` | -0.0060 | +0.0008 | -0.0039 | -0.0007 | -0.0020 | +0.0036 | -0.0014 |
| 300 of each, moved by 0.1 | `detour-split` | -0.0060 | +0.0008 | -0.0039 | -0.0007 | -0.0020 | +0.0036 | -0.0014 |
| 300 of each, moved by 0.1 | `ring` | -0.0046 | +0.0013 | -0.0073 | -0.0005 | -0.0037 | +0.0050 | -0.0016 |
| 300 of each, moved by 1e-06 | `detour-mended` | -0.0001 | +0.0039 | +0.0045 | -0.0028 | -0.0064 | +0.0043 | +0.0006 |
| 300 of each, moved by 1e-06 | `detour-split` | -0.0001 | +0.0039 | +0.0045 | -0.0028 | -0.0064 | +0.0043 | +0.0006 |
| 300 of each, moved by 1e-06 | `ring` | +0.0014 | +0.0039 | -0.0024 | -0.0049 | -0.0060 | +0.0038 | -0.0007 |
| 34 of each, moved by 0.001 | `detour-mended` | +0.0000 | +0.0000 | +0.0000 | -0.0000 | +0.0000 | +0.0000 | -0.0000 |
| 34 of each, moved by 0.001 | `detour-split` | +0.0000 | +0.0000 | +0.0000 | -0.0000 | +0.0000 | +0.0000 | -0.0000 |
| 34 of each, moved by 0.001 | `ring` | -0.0002 | -0.0000 | +0.0006 | +0.0003 | -0.0000 | -0.0000 | +0.0001 |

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
|  | `ring` | +0.0005 | +0.0004 | +0.0009 | +0.0046 | +0.0071 | +0.0081 |
| around-0.15, 10 rounds | 711660e | 0.9809 | 0.9818 | 0.9837 | 0.9851 | 0.9851 | 0.9851 |
|  | `detour-mended` | -0.3563 | -0.3135 | -0.2865 | -0.1475 | -0.0896 | -0.0653 ✗ |
|  | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
|  | `ring` | +0.0016 | +0.0031 | +0.0043 | +0.0060 | +0.0071 | +0.0071 |
| around-0.3, 0 rounds | 711660e | 0.8589 | 0.8887 | 0.9210 | 0.9404 | 0.9583 | 0.9731 |
|  | `detour-mended` | -0.0336 | -0.0386 | -0.0433 | -0.0338 | -0.0282 | -0.0183 ✗ |
|  | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
|  | `ring` | +0.0019 | +0.0015 | -0.0037 | -0.0091 | -0.0090 | +0.0037 |
| around-0.3, 3 rounds | 711660e | 0.8786 | 0.9127 | 0.9396 | 0.9549 | 0.9631 | 0.9695 |
|  | `detour-mended` | -0.4690 | -0.4227 | -0.3333 | -0.2392 | -0.1334 | -0.0629 ✗ |
|  | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
|  | `ring` | -0.0018 | -0.0017 | -0.0047 | -0.0037 | -0.0022 | +0.0043 |
| around-0.3, 10 rounds | 711660e | 0.8964 | 0.9213 | 0.9353 | 0.9443 | 0.9528 | 0.9578 |
|  | `detour-mended` | -0.4705 | -0.3576 | -0.2788 | -0.2064 | -0.1333 | -0.0818 ✗ |
|  | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
|  | `ring` | +0.0026 | +0.0051 | +0.0018 | +0.0015 | +0.0077 | +0.0148 |
| lengths-16, 0 rounds | 711660e | 0.8365 | 0.9367 | 0.9838 | 0.9968 | 0.9994 | 0.9999 |
|  | `detour-mended` | -0.0378 | -0.0238 | -0.0112 | -0.0036 | -0.0008 | -0.0001 ✗ |
|  | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
|  | `ring` | +0.0006 | +0.0005 | +0.0003 | +0.0002 | +0.0001 | +0.0000 |
| lengths-16, 3 rounds | 711660e | 0.8573 | 0.9507 | 0.9876 | 0.9969 | 0.9990 | 0.9995 |
|  | `detour-mended` | -0.1800 | -0.1096 | -0.0469 | -0.0163 | -0.0048 | -0.0015 ✗ |
|  | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
|  | `ring` | -0.0000 | +0.0001 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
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
|  | `ring` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | -0.0000 | +0.0000 |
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
|  | `ring` | -0.0002 | -0.0002 | -0.0002 | -0.0001 | +0.0000 | +0.0000 |
| lengths-64, 10 rounds | 711660e | 0.6593 | 0.8192 | 0.9322 | 0.9825 | 0.9960 | 0.9990 |
|  | `detour-mended` | -0.0640 | -0.0481 | -0.0275 | -0.0100 | -0.0029 | -0.0003 ✗ |
|  | `detour-split` | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 | +0.0000 |
|  | `ring` | -0.0002 | -0.0002 | -0.0002 | -0.0001 | -0.0001 | -0.0000 |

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
| sift | 2.37 s | 1.009 | 0.958 to 1.127 | 1.05 |
| glove | 3.56 s | 1.027 | 0.930 to 1.087 | 1.05 |
| yandex | 3.86 s | 0.987 | 0.942 to 1.066 | 1.05 |
| titles | 4.60 s | 0.956 | 0.834 to 1.184 | 1.25 |
| 300 of each, moved by 0.001 | 4.82 s | 0.929 | 0.807 to 1.147 | 1.25 |
| nytimes | 7.20 s | 1.006 | 0.930 to 1.097 |  |
| 10,000 around one, ip, efConstruction 200 | 0.10 s | 1.472 | 1.343 to 1.719 |  |
| rows of any length | 2.00 s | 1.038 | 0.835 to 1.194 |  |
| sift on 4 goroutines | 0.80 s | 1.021 | 0.958 to 1.088 |  |
| glove on 4 goroutines | 1.11 s | 1.035 | 1.002 to 1.085 |  |
| titles on 4 goroutines | 1.23 s | 1.030 | 0.875 to 1.067 |  |
| 300 of each, moved by 0.001 on 4 goroutines | 1.31 s | 1.206 | 1.147 to 1.265 |  |
| repair of sift | 0.17 s | 1.087 | 1.053 to 1.147 |  |
| repair of glove | 0.32 s | 1.034 | 1.015 to 1.095 |  |
| repair of titles | 0.21 s | 1.039 | 1.013 to 1.048 |  |
| repair of sift-1M | 6.64 s | 1.104 | 1.045 to 1.152 |  |
| searches of sift, ef 40 | 63.53 µs a query | 1.023 | 0.921 to 1.182 |  |
| searches of sift, ef 160 | 202.12 µs a query | 0.981 | 0.865 to 1.088 |  |
| searches of glove, ef 40 | 71.09 µs a query | 1.050 | 0.914 to 1.139 |  |
| searches of glove, ef 160 | 228.45 µs a query | 1.044 | 0.971 to 1.089 |  |
| searches of titles, ef 40 | 108.46 µs a query | 1.039 | 0.915 to 1.251 |  |
| searches of titles, ef 160 | 305.51 µs a query | 1.113 | 1.032 to 1.178 |  |

## The longest single `Insert` in ms, the median of five runs

Point 4: at most twice 711660e's. The last two columns are of the run in the middle, for the ring's lost rows see `Unreachable` there.

| Input | 711660e | `ring` | over it | 711660e, all inserts | `ring`, all inserts |
|---|---|---|---|---|---|
| one-hot, 800 rows, M 16, efConstruction 200, while it fills | 2.07 | 3.58 | 1.73 | median 584 µs, 99% 944 µs, 750 lost | median 586 µs, 99% 1172 µs, 0 lost |
| one-hot, 800 rows, M 16, efConstruction 200, in 5 rounds | 2.14 | 4.11 | 1.92 | median 938 µs, 99% 1613 µs, 750 lost | median 1256 µs, 99% 2205 µs, 0 lost |
| one-hot, 3,000 rows, M 16, efConstruction 200, while it fills | 7.44 | 11.98 | 1.61 | median 1973 µs, 99% 3984 µs, 2943 lost | median 3339 µs, 99% 6183 µs, 0 lost |
| one-hot, 3,000 rows, M 16, efConstruction 200, in 5 rounds | 14.17 | 15.61 | 1.10 | median 4598 µs, 99% 8706 µs, 2943 lost | median 5918 µs, 99% 9244 µs, 0 lost |
| 0 or 1, 20,000 rows of 64 values, M 16, efConstruction 200, while it fills | 5.26 | 5.79 | 1.10 | median 254 µs, 99% 580 µs, 0 lost | median 257 µs, 99% 608 µs, 0 lost |
| 0 or 1, 20,000 rows of 64 values, M 16, efConstruction 200, in 5 rounds | 4.63 | 6.27 | 1.35 | median 475 µs, 99% 895 µs, 0 lost | median 527 µs, 99% 998 µs, 0 lost |
| two 1s, 20,000 rows of 256 values, M 16, efConstruction 200, while it fills | 6.03 | 7.08 | 1.17 | median 433 µs, 99% 915 µs, 7953 lost | median 532 µs, 99% 1061 µs, 0 lost |
| two 1s, 20,000 rows of 256 values, M 16, efConstruction 200, in 5 rounds | 5.20 | 6.51 | 1.25 | median 719 µs, 99% 1416 µs, 11250 lost | median 830 µs, 99% 1545 µs, 0 lost |
| 20,000 around one, by inner product, M 16, efConstruction 200, while it fills | 1.03 | 1.73 | 1.68 | median 11 µs, 99% 35 µs, 19930 lost | median 12 µs, 99% 34 µs, 0 lost |
| 20,000 around one, by inner product, M 16, efConstruction 200, in 5 rounds | 0.15 | 0.32 ✗ | 2.16 | median 14 µs, 99% 47 µs, 19931 lost | median 19 µs, 99% 54 µs, 0 lost |
| 300 of each, moved by 0.001, M 16, efConstruction 200, while it fills | 7.32 | 3.09 | 0.42 | median 93 µs, 99% 279 µs, 9168 lost | median 118 µs, 99% 314 µs, 0 lost |
| 300 of each, moved by 0.001, M 16, efConstruction 200, in 5 rounds | 3.74 | 3.56 | 0.95 | median 105 µs, 99% 312 µs, 14648 lost | median 125 µs, 99% 338 µs, 0 lost |
| random, 20,000 rows of 64 values, M 16, efConstruction 200, while it fills | 3.92 | 3.25 | 0.83 | median 214 µs, 99% 485 µs, 17 lost | median 231 µs, 99% 520 µs, 0 lost |
| random, 20,000 rows of 64 values, M 16, efConstruction 200, in 5 rounds | 5.39 | 3.60 | 0.67 | median 331 µs, 99% 645 µs, 99 lost | median 332 µs, 99% 676 µs, 0 lost |
| one-hot, 800 rows, M 32, efConstruction 500, while it fills | 8.00 | 8.78 | 1.10 | median 3758 µs, 99% 6599 µs, 706 lost | median 4412 µs, 99% 6847 µs, 0 lost |
| one-hot, 800 rows, M 32, efConstruction 500, in 5 rounds | 17.09 | 17.50 | 1.02 | median 8633 µs, 99% 12421 µs, 706 lost | median 7443 µs, 99% 13077 µs, 0 lost |
| one-hot, 3,000 rows, M 32, efConstruction 500, while it fills | 37.90 | 42.17 | 1.11 | median 17548 µs, 99% 25740 µs, 2904 lost | median 18365 µs, 99% 27871 µs, 0 lost |
| one-hot, 3,000 rows, M 32, efConstruction 500, in 5 rounds | 57.25 | 71.29 | 1.25 | median 37155 µs, 99% 50034 µs, 2904 lost | median 36169 µs, 99% 52307 µs, 0 lost |
| 0 or 1, 20,000 rows of 64 values, M 32, efConstruction 500, while it fills | 4.65 | 5.42 | 1.16 | median 508 µs, 99% 1082 µs, 0 lost | median 586 µs, 99% 1085 µs, 0 lost |
| 0 or 1, 20,000 rows of 64 values, M 32, efConstruction 500, in 5 rounds | 5.93 | 6.81 | 1.15 | median 1161 µs, 99% 1977 µs, 0 lost | median 1064 µs, 99% 2020 µs, 0 lost |
| two 1s, 20,000 rows of 256 values, M 32, efConstruction 500, while it fills | 8.19 | 11.95 | 1.46 | median 1952 µs, 99% 3702 µs, 2552 lost | median 2055 µs, 99% 4104 µs, 0 lost |
| two 1s, 20,000 rows of 256 values, M 32, efConstruction 500, in 5 rounds | 20.00 | 12.77 | 0.64 | median 3701 µs, 99% 7141 µs, 6012 lost | median 3750 µs, 99% 6823 µs, 0 lost |
| 20,000 around one, by inner product, M 32, efConstruction 500, while it fills | 0.52 | 2.16 ✗ | 4.13 | median 40 µs, 99% 92 µs, 19847 lost | median 29 µs, 99% 74 µs, 0 lost |
| 20,000 around one, by inner product, M 32, efConstruction 500, in 5 rounds | 0.47 | 1.66 ✗ | 3.53 | median 36 µs, 99% 83 µs, 19880 lost | median 28 µs, 99% 89 µs, 0 lost |
| 300 of each, moved by 0.001, M 32, efConstruction 500, while it fills | 6.78 | 3.49 | 0.51 | median 271 µs, 99% 613 µs, 4750 lost | median 290 µs, 99% 625 µs, 0 lost |
| 300 of each, moved by 0.001, M 32, efConstruction 500, in 5 rounds | 5.41 | 3.88 | 0.72 | median 305 µs, 99% 737 µs, 11025 lost | median 305 µs, 99% 712 µs, 0 lost |
| random, 20,000 rows of 64 values, M 32, efConstruction 500, while it fills | 5.22 | 5.67 | 1.09 | median 429 µs, 99% 902 µs, 1 lost | median 513 µs, 99% 1040 µs, 0 lost |
| random, 20,000 rows of 64 values, M 32, efConstruction 500, in 5 rounds | 4.02 | 3.75 | 0.93 | median 736 µs, 99% 1333 µs, 13 lost | median 740 µs, 99% 1442 µs, 0 lost |
| 400 one-hot rows, M 8, efConstruction 40 | 0.30 | 2.00 ✗ | 6.67 | 372 lost at the most, after round 0 | 0 lost at the most, after round 0 |
| 800 one-hot rows, M 16, efConstruction 200 | 3.60 | 3.40 | 0.94 | 750 lost at the most, after round 0 | 0 lost at the most, after round 0 |
| 400 one-hot rows, M 4, efConstruction 40 | 0.20 | 0.30 | 1.50 | 382 lost at the most, after round 0 | 0 lost at the most, after round 0 |

## Rows lost after opening a `Mutable` of v0.11.1

Point 5: none, with nothing called after `ReadMutable`.

| Set | 711660e | `detour-mended` | `detour-split` | `ring` |
|---|---|---|---|---|
| 100 of each, moved by 0.001, 29,900 rows | 1,271 ✗ | 1,271 ✗ | 1,271 ✗ | 0 |

## The points that each candidate breaks

- 711660e: 1 (D053, 1), 1 (D053, 2) or 3, 3, 5
- `detour-mended`: 2, 5
- `detour-split`: 5
- `ring`: 4
