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
