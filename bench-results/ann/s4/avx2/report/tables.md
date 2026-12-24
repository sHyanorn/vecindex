#### glove-100-angular

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| hnswlib | batch | 16 | 400 | 0.9328 | 1221 | 1087 to 1263 | 0.0 | 0.0 | 4 |
| hnswlib | batch | 16 | 600 | 0.9522 | 852 | 836 to 865 | 0.0 | 0.0 | 3 |
| hnswlib | batch | 32 | 120 | 0.9100 | 1949 | 1599 to 2199 | 0.0 | 0.0 | 5 |
| hnswlib | batch | 32 | 400 | 0.9738 | 717 | 659 to 736 | 0.0 | 0.0 | 4 |
| hnswlib | single | 16 | 10 | 0.4937 | 20687 | 18989 to 22706 | 45.8 | 86.0 | 4 |
| hnswlib | single | 16 | 20 | 0.6227 | 13384 | 12818 to 14033 | 71.0 | 131.3 | 4 |
| hnswlib | single | 16 | 40 | 0.7293 | 8151 | 7866 to 8488 | 117.9 | 210.3 | 4 |
| hnswlib | single | 16 | 80 | 0.8109 | 4830 | 4731 to 5014 | 203.1 | 330.6 | 4 |
| hnswlib | single | 16 | 120 | 0.8492 | 3456 | 3319 to 3603 | 288.1 | 432.3 | 7 |
| hnswlib | single | 16 | 200 | 0.8890 | 2289 | 2113 to 2336 | 440.0 | 607.3 | 5 |
| hnswlib | single | 16 | 400 | 0.9328 | 1214 | 1195 to 1232 | 832.9 | 1112.5 | 4 |
| hnswlib | single | 16 | 600 | 0.9522 | 812 | 750 to 847 | 1255.7 | 1618.7 | 4 |
| hnswlib | single | 16 | 800 | 0.9632 | 619 | 614 to 644 | 1646.7 | 2086.4 | 3 |
| hnswlib | single | 32 | 10 | 0.5998 | 13481 | 12882 to 13550 | 70.8 | 130.9 | 3 |
| hnswlib | single | 32 | 20 | 0.7158 | 8780 | 8134 to 8897 | 109.2 | 202.9 | 3 |
| hnswlib | single | 32 | 40 | 0.8067 | 5271 | 5238 to 5335 | 184.7 | 322.7 | 4 |
| hnswlib | single | 32 | 80 | 0.8767 | 2970 | 2784 to 3073 | 334.3 | 537.1 | 6 |
| hnswlib | single | 32 | 120 | 0.9100 | 2035 | 1670 to 2234 | 497.1 | 747.2 | 5 |
| hnswlib | single | 32 | 200 | 0.9424 | 1329 | 1126 to 1419 | 767.7 | 1049.0 | 6 |
| hnswlib | single | 32 | 400 | 0.9738 | 713 | 588 to 739 | 1440.4 | 1902.7 | 5 |
| hnswlib | single | 32 | 600 | 0.9849 | 485 | 460 to 503 | 2096.1 | 2808.6 | 5 |
| hnswlib | single | 32 | 800 | 0.9908 | 365 | 348 to 379 | 2823.6 | 3672.5 | 6 |
| vecindex-B2 | single | 16 | 10 | 0.4950 | 21190 | 19778 to 22905 | 42.4 | 125.3 | 3 |
| vecindex-B2 | single | 16 | 20 | 0.6238 | 13618 | 12937 to 13963 | 65.9 | 203.5 | 3 |
| vecindex-B2 | single | 16 | 40 | 0.7293 | 8501 | 8027 to 8780 | 107.8 | 309.3 | 3 |
| vecindex-B2 | single | 16 | 80 | 0.8109 | 4739 | 4448 to 5087 | 198.8 | 504.4 | 4 |
| vecindex-B2 | single | 16 | 120 | 0.8487 | 3449 | 3337 to 3592 | 276.5 | 650.3 | 6 |
| vecindex-B2 | single | 16 | 200 | 0.8886 | 2393 | 2084 to 2447 | 406.2 | 800.4 | 4 |
| vecindex-B2 | single | 16 | 400 | 0.9326 | 1288 | 1170 to 1292 | 761.2 | 1509.3 | 3 |
| vecindex-B2 | single | 16 | 600 | 0.9522 | 866 | 827 to 887 | 1131.5 | 2205.9 | 3 |
| vecindex-B2 | single | 16 | 800 | 0.9628 | 658 | 638 to 697 | 1484.3 | 2996.6 | 3 |
| vecindex-B2 | single | 32 | 10 | 0.5990 | 14678 | 13622 to 15062 | 62.1 | 165.3 | 3 |
| vecindex-B2 | single | 32 | 20 | 0.7152 | 8952 | 8778 to 9271 | 101.7 | 289.6 | 3 |
| vecindex-B2 | single | 32 | 40 | 0.8073 | 5361 | 5236 to 5535 | 174.5 | 410.3 | 4 |
| vecindex-B2 | single | 32 | 80 | 0.8776 | 3129 | 3043 to 3210 | 302.7 | 603.2 | 4 |
| vecindex-B2 | single | 32 | 120 | 0.9107 | 2238 | 2119 to 2285 | 433.9 | 820.3 | 4 |
| vecindex-B2 | single | 32 | 200 | 0.9430 | 1412 | 1408 to 1417 | 695.8 | 1345.5 | 2 |
| vecindex-B2 | single | 32 | 400 | 0.9738 | 779 | 750 to 802 | 1264.5 | 2375.5 | 3 |
| vecindex-B2 | single | 32 | 600 | 0.9849 | 540 | 534 to 567 | 1853.6 | 3012.8 | 3 |
| vecindex-B2 | single | 32 | 800 | 0.9907 | 414 | 389 to 428 | 2430.2 | 3827.8 | 5 |
| vecindex-BL | single | 16 | 10 | 0.4950 | 22354 | 22247 to 24684 | 39.9 | 123.2 | 3 |
| vecindex-BL | single | 16 | 20 | 0.6238 | 13759 | 12904 to 14290 | 65.7 | 187.5 | 4 |
| vecindex-BL | single | 16 | 40 | 0.7293 | 8077 | 7748 to 9244 | 113.0 | 327.5 | 3 |
| vecindex-BL | single | 16 | 80 | 0.8109 | 4906 | 4684 to 5000 | 191.2 | 483.0 | 3 |
| vecindex-BL | single | 16 | 120 | 0.8487 | 3373 | 3111 to 3479 | 283.2 | 651.6 | 3 |
| vecindex-BL | single | 16 | 200 | 0.8886 | 2137 | 2122 to 2459 | 450.5 | 1040.6 | 3 |
| vecindex-BL | single | 16 | 400 | 0.9326 | 1337 | 1189 to 1352 | 737.4 | 1337.3 | 3 |
| vecindex-BL | single | 16 | 600 | 0.9522 | 870 | 864 to 903 | 1122.1 | 2147.2 | 3 |
| vecindex-BL | single | 16 | 800 | 0.9628 | 668 | 647 to 681 | 1480.1 | 2759.7 | 3 |
| vecindex-BL | single | 32 | 10 | 0.5990 | 14168 | 13760 to 14664 | 64.6 | 160.8 | 3 |
| vecindex-BL | single | 32 | 20 | 0.7152 | 9195 | 8946 to 9340 | 99.8 | 235.9 | 3 |
| vecindex-BL | single | 32 | 40 | 0.8073 | 5546 | 5419 to 5555 | 170.4 | 363.6 | 3 |
| vecindex-BL | single | 32 | 80 | 0.8776 | 3092 | 3026 to 3194 | 310.8 | 714.6 | 3 |
| vecindex-BL | single | 32 | 120 | 0.9107 | 2124 | 1920 to 2243 | 453.2 | 1094.1 | 3 |
| vecindex-BL | single | 32 | 200 | 0.9430 | 1452 | 1327 to 1471 | 682.2 | 1126.5 | 5 |
| vecindex-BL | single | 32 | 400 | 0.9738 | 782 | 754 to 800 | 1260.4 | 2338.8 | 3 |
| vecindex-BL | single | 32 | 600 | 0.9849 | 547 | 546 to 557 | 1795.0 | 2972.1 | 3 |
| vecindex-BL | single | 32 | 800 | 0.9907 | 408 | 388 to 420 | 2464.8 | 3723.7 | 3 |

#### sift-128-euclidean

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| hnswlib | batch | 16 | 40 | 0.9308 | 10023 | 9302 to 10167 | 0.0 | 0.0 | 6 |
| hnswlib | batch | 16 | 80 | 0.9773 | 5514 | 5431 to 5729 | 0.0 | 0.0 | 4 |
| hnswlib | batch | 32 | 20 | 0.9046 | 11272 | 10623 to 11805 | 0.0 | 0.0 | 4 |
| hnswlib | batch | 32 | 40 | 0.9679 | 6604 | 5941 to 7000 | 0.0 | 0.0 | 4 |
| hnswlib | single | 16 | 10 | 0.7133 | 22824 | 21796 to 25742 | 42.7 | 71.9 | 4 |
| hnswlib | single | 16 | 20 | 0.8438 | 15479 | 14417 to 16701 | 63.2 | 99.4 | 7 |
| hnswlib | single | 16 | 40 | 0.9308 | 9671 | 8703 to 9866 | 103.6 | 151.1 | 6 |
| hnswlib | single | 16 | 80 | 0.9773 | 5468 | 5357 to 5535 | 185.6 | 246.1 | 4 |
| hnswlib | single | 16 | 120 | 0.9898 | 3822 | 3670 to 4027 | 268.5 | 353.5 | 5 |
| hnswlib | single | 16 | 200 | 0.9969 | 2523 | 2481 to 2562 | 406.8 | 533.7 | 3 |
| hnswlib | single | 32 | 10 | 0.7946 | 16584 | 16118 to 16904 | 59.5 | 102.0 | 4 |
| hnswlib | single | 32 | 20 | 0.9046 | 10866 | 10795 to 11201 | 92.5 | 141.5 | 4 |
| hnswlib | single | 32 | 40 | 0.9679 | 6509 | 6153 to 6875 | 156.5 | 230.4 | 4 |
| hnswlib | single | 32 | 80 | 0.9923 | 3837 | 3294 to 3929 | 269.4 | 385.6 | 4 |
| vecindex-BL | single | 16 | 10 | 0.7154 | 25077 | 22862 to 26864 | 36.2 | 116.4 | 3 |
| vecindex-BL | single | 16 | 20 | 0.8443 | 15819 | 15775 to 15862 | 58.4 | 178.4 | 2 |
| vecindex-BL | single | 16 | 40 | 0.9323 | 10143 | 9467 to 10453 | 93.6 | 268.4 | 3 |
| vecindex-BL | single | 16 | 80 | 0.9781 | 5828 | 5771 to 6020 | 166.0 | 429.1 | 3 |
| vecindex-BL | single | 16 | 120 | 0.9901 | 4112 | 3924 to 4164 | 238.9 | 545.6 | 3 |
| vecindex-BL | single | 32 | 10 | 0.7963 | 18341 | 16629 to 18343 | 51.0 | 157.2 | 3 |
| vecindex-BL | single | 32 | 20 | 0.9072 | 11377 | 11282 to 11785 | 83.9 | 232.0 | 3 |
| vecindex-BL | single | 32 | 40 | 0.9691 | 6917 | 6744 to 6954 | 140.1 | 387.3 | 3 |
| vecindex-BL | single | 32 | 80 | 0.9926 | 3944 | 3930 to 3984 | 247.8 | 669.3 | 3 |

#### QPS at recall

| Dataset | Implementation | QPS at 0.90 | QPS at 0.95 |
|---|---|---|---|
| glove-100-angular | hnswlib | 2035 (single, M 32, ef 120) | 852 (batch, M 16, ef 600) |
| glove-100-angular | vecindex-B2 | 2238 (single, M 32, ef 120) | 866 (single, M 16, ef 600) |
| glove-100-angular | vecindex-BL | 2124 (single, M 32, ef 120) | 870 (single, M 16, ef 600) |
| glove-100-angular | vecindex-B2 / hnswlib | 1.10 (0.95 to 1.37) | 1.02 (0.96 to 1.06) |
| glove-100-angular | vecindex-BL / hnswlib | 1.04 (0.86 to 1.34) | 1.02 (1.00 to 1.08) |
| sift-128-euclidean | hnswlib | 11272 (batch, M 32, ef 20) | 6509 (single, M 32, ef 40) |
| sift-128-euclidean | vecindex-BL | 11377 (single, M 32, ef 20) | 6917 (single, M 32, ef 40) |
| sift-128-euclidean | vecindex-BL / hnswlib | 1.01 (0.96 to 1.11) | 1.06 (0.98 to 1.13) |

#### Builds

| Build | vecindex commit | bench/ commit | SHA-256 of its annbench |
|---|---|---|---|
| B2 | 8c689cca49650cd32fce8b496413411fa0e8718e | 9abae61d23d64f2790d2d4f66f89b8e725fb1772+heap | fe7d5e5d9bfd69bb7d287e4b942c6149d42cb171b3c1704bbe754cbda4bb031a |
| BL | 8fc27829760bacdaaf9d371bf3a8c683752b792a | 9abae61d23d64f2790d2d4f66f89b8e725fb1772+heap | 41dd0ec566b7e85962e633f83e0f22e8b09f9354bec0586499271f41be9080cf |

#### C1: BL against B2

| Dataset | Slot | M | ef | B2 QPS | BL QPS | Valid passes | r | Separated |
|---|---|---|---|---|---|---|---|---|
| glove-100-angular | S4-glove | 16 | 10 | 21190 | 22354 | 3, 3 | 1.055 | no |
| glove-100-angular | S4-glove | 16 | 20 | 13618 | 13759 | 3, 4 | 1.010 | no |
| glove-100-angular | S4-glove | 16 | 40 | 8501 | 8077 | 3, 3 | 0.950 | no |
| glove-100-angular | S4-glove | 16 | 80 | 4739 | 4906 | 4, 3 | 1.035 | no |
| glove-100-angular | S4-glove | 16 | 120 | 3449 | 3373 | 6, 3 | 0.978 | no |
| glove-100-angular | S4-glove | 16 | 200 | 2393 | 2137 | 4, 3 | 0.893 | no |
| glove-100-angular | S4-glove | 16 | 400 | 1288 | 1337 | 3, 3 | 1.039 | no |
| glove-100-angular | S4-glove | 16 | 600 | 866 | 870 | 3, 3 | 1.004 | no |
| glove-100-angular | S4-glove | 16 | 800 | 658 | 668 | 3, 3 | 1.015 | no |
| glove-100-angular | S4-glove | 32 | 10 | 14678 | 14168 | 3, 3 | 0.965 | no |
| glove-100-angular | S4-glove | 32 | 20 | 8952 | 9195 | 3, 3 | 1.027 | no |
| glove-100-angular | S4-glove | 32 | 40 | 5361 | 5546 | 4, 3 | 1.035 | no |
| glove-100-angular | S4-glove | 32 | 80 | 3129 | 3092 | 4, 3 | 0.988 | no |
| glove-100-angular | S4-glove | 32 | 120 | 2238 | 2124 | 4, 3 | 0.949 | no |
| glove-100-angular | S4-glove | 32 | 200 | 1412 | 1452 | 2, 5 | 1.028 | no |
| glove-100-angular | S4-glove | 32 | 400 | 779 | 782 | 3, 3 | 1.005 | no |
| glove-100-angular | S4-glove | 32 | 600 | 540 | 547 | 3, 3 | 1.014 | no |
| glove-100-angular | S4-glove | 32 | 800 | 414 | 408 | 5, 3 | 0.986 | no |
| sift-128-euclidean | S4-sift | 16 | 10 | none | 25077 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 20 | none | 15819 | 0, 2 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 40 | none | 10143 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 80 | none | 5828 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 120 | none | 4112 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 10 | none | 18341 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 20 | none | 11377 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 40 | none | 6917 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 80 | none | 3944 | 0, 3 | not counted |  |

C1, BL against B2: 18 of 27 points counted; median r 1.008 (at least 1.03: no); 0 of 18 separated (at least two thirds: no); median r per dataset glove-100-angular 1.008, nytimes-256-angular none, sift-128-euclidean none, yandex-200-cosine none (each at least 1.00: no); under half of their points counted: sift-128-euclidean. Outcome: pending, nytimes-256-angular, yandex-200-cosine not run; sift-128-euclidean to run once more (rule 4).
