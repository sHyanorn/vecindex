#### glove-100-angular

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| hnswlib | batch | 16 | 10 | 0.4937 | 31342 | 31342 to 31342 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 20 | 0.6227 | 19456 | 19456 to 19456 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 40 | 0.7293 | 12222 | 12222 to 12222 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 80 | 0.8109 | 7376 | 7376 to 7376 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 120 | 0.8492 | 5290 | 5290 to 5290 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 200 | 0.8890 | 3430 | 3430 to 3430 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 400 | 0.9328 | 1748 | 1748 to 1748 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 600 | 0.9522 | 1140 | 1140 to 1140 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 800 | 0.9632 | 874 | 874 to 874 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 10 | 0.5998 | 20969 | 20969 to 20969 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 20 | 0.7158 | 13707 | 13707 to 13707 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 40 | 0.8067 | 7649 | 7649 to 7649 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 80 | 0.8767 | 4571 | 4571 to 4571 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 120 | 0.9100 | 2815 | 2815 to 2815 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 200 | 0.9424 | 1934 | 1934 to 1934 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 400 | 0.9738 | 1033 | 1033 to 1033 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 600 | 0.9849 | 658 | 658 to 658 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 800 | 0.9908 | 502 | 502 to 502 | 0.0 | 0.0 | 1 |
| hnswlib | single | 16 | 10 | 0.4937 | 31330 | 31258 to 31962 | 29.7 | 65.1 | 3 |
| hnswlib | single | 16 | 20 | 0.6227 | 20111 | 19684 to 20615 | 46.5 | 95.5 | 3 |
| hnswlib | single | 16 | 40 | 0.7293 | 12122 | 11980 to 12464 | 78.0 | 154.2 | 3 |
| hnswlib | single | 16 | 80 | 0.8109 | 7148 | 6992 to 7255 | 134.4 | 240.2 | 3 |
| hnswlib | single | 16 | 120 | 0.8492 | 5158 | 5031 to 5317 | 187.8 | 317.4 | 3 |
| hnswlib | single | 16 | 200 | 0.8890 | 3231 | 3158 to 3301 | 302.4 | 500.5 | 3 |
| hnswlib | single | 16 | 400 | 0.9328 | 1728 | 1708 to 1735 | 574.5 | 858.6 | 3 |
| hnswlib | single | 16 | 600 | 0.9522 | 1168 | 1168 to 1190 | 850.2 | 1314.4 | 3 |
| hnswlib | single | 16 | 800 | 0.9632 | 844 | 837 to 851 | 1193.6 | 1777.7 | 2 |
| hnswlib | single | 32 | 10 | 0.5998 | 19187 | 18256 to 19421 | 48.7 | 100.5 | 3 |
| hnswlib | single | 32 | 20 | 0.7158 | 11954 | 11865 to 12539 | 79.4 | 160.4 | 3 |
| hnswlib | single | 32 | 40 | 0.8067 | 7555 | 7190 to 7658 | 128.2 | 231.2 | 3 |
| hnswlib | single | 32 | 80 | 0.8767 | 4286 | 4211 to 4325 | 228.9 | 375.2 | 3 |
| hnswlib | single | 32 | 120 | 0.9100 | 3032 | 2975 to 3044 | 327.0 | 519.4 | 3 |
| hnswlib | single | 32 | 200 | 0.9424 | 1903 | 1835 to 1954 | 524.3 | 791.1 | 3 |
| hnswlib | single | 32 | 400 | 0.9738 | 975 | 974 to 990 | 1020.7 | 1613.2 | 3 |
| hnswlib | single | 32 | 600 | 0.9849 | 659 | 643 to 662 | 1549.9 | 2336.3 | 3 |
| hnswlib | single | 32 | 800 | 0.9908 | 489 | 483 to 489 | 2100.3 | 2930.8 | 3 |
| vecindex-B0 | single | 16 | 10 | 0.4950 | 25253 | 24494 to 25893 | 36.9 | 79.0 | 3 |
| vecindex-B0 | single | 16 | 20 | 0.6238 | 15374 | 15159 to 15398 | 61.2 | 122.5 | 3 |
| vecindex-B0 | single | 16 | 40 | 0.7293 | 8948 | 8931 to 8998 | 107.4 | 198.9 | 3 |
| vecindex-B0 | single | 16 | 80 | 0.8109 | 5175 | 5100 to 5242 | 189.6 | 316.9 | 3 |
| vecindex-B0 | single | 16 | 120 | 0.8487 | 3722 | 3685 to 3732 | 266.2 | 420.4 | 3 |
| vecindex-B0 | single | 16 | 200 | 0.8886 | 2311 | 2299 to 2348 | 430.1 | 634.2 | 3 |
| vecindex-B0 | single | 16 | 400 | 0.9326 | 1264 | 1239 to 1265 | 798.5 | 1101.9 | 3 |
| vecindex-B0 | single | 16 | 600 | 0.9522 | 831 | 809 to 844 | 1214.1 | 1697.4 | 3 |
| vecindex-B0 | single | 16 | 800 | 0.9628 | 655 | 638 to 661 | 1538.3 | 2148.6 | 3 |
| vecindex-B0 | single | 32 | 10 | 0.5990 | 16102 | 15705 to 16120 | 58.3 | 122.4 | 3 |
| vecindex-B0 | single | 32 | 20 | 0.7152 | 10089 | 9771 to 10114 | 94.0 | 184.6 | 3 |
| vecindex-B0 | single | 32 | 40 | 0.8073 | 5778 | 5757 to 5920 | 167.4 | 305.2 | 3 |
| vecindex-B0 | single | 32 | 80 | 0.8776 | 3334 | 3239 to 3350 | 297.3 | 482.1 | 3 |
| vecindex-B0 | single | 32 | 120 | 0.9107 | 2291 | 2277 to 2313 | 436.0 | 705.0 | 3 |
| vecindex-B0 | single | 32 | 200 | 0.9430 | 1453 | 1434 to 1507 | 691.3 | 1045.9 | 3 |
| vecindex-B0 | single | 32 | 400 | 0.9738 | 785 | 774 to 791 | 1289.4 | 1903.0 | 3 |
| vecindex-B0 | single | 32 | 600 | 0.9849 | 542 | 535 to 545 | 1870.5 | 2748.7 | 3 |
| vecindex-B0 | single | 32 | 800 | 0.9907 | 417 | 409 to 419 | 2430.4 | 3644.2 | 3 |
| vecindex-B1 | single | 16 | 10 | 0.4950 | 28381 | 28266 to 28431 | 32.4 | 74.4 | 3 |
| vecindex-B1 | single | 16 | 20 | 0.6238 | 17328 | 17322 to 17649 | 53.7 | 112.0 | 3 |
| vecindex-B1 | single | 16 | 40 | 0.7293 | 10303 | 10243 to 10437 | 92.5 | 175.2 | 3 |
| vecindex-B1 | single | 16 | 80 | 0.8109 | 5884 | 5693 to 5971 | 164.5 | 287.5 | 3 |
| vecindex-B1 | single | 16 | 120 | 0.8487 | 4188 | 4156 to 4227 | 233.3 | 388.3 | 3 |
| vecindex-B1 | single | 16 | 200 | 0.8886 | 2682 | 2675 to 2684 | 368.5 | 563.9 | 3 |
| vecindex-B1 | single | 16 | 400 | 0.9326 | 1423 | 1409 to 1425 | 705.9 | 1018.4 | 3 |
| vecindex-B1 | single | 16 | 600 | 0.9522 | 976 | 971 to 987 | 1027.5 | 1461.6 | 3 |
| vecindex-B1 | single | 16 | 800 | 0.9628 | 755 | 753 to 765 | 1331.0 | 1869.5 | 3 |
| vecindex-B1 | single | 32 | 10 | 0.5990 | 18783 | 18296 to 18979 | 49.7 | 105.9 | 3 |
| vecindex-B1 | single | 32 | 20 | 0.7152 | 11451 | 11437 to 11626 | 82.4 | 160.8 | 3 |
| vecindex-B1 | single | 32 | 40 | 0.8073 | 6853 | 6750 to 6949 | 140.7 | 257.5 | 3 |
| vecindex-B1 | single | 32 | 80 | 0.8776 | 3853 | 3819 to 3897 | 257.9 | 413.2 | 3 |
| vecindex-B1 | single | 32 | 120 | 0.9107 | 2732 | 2732 to 2745 | 364.7 | 553.0 | 3 |
| vecindex-B1 | single | 32 | 200 | 0.9430 | 1705 | 1703 to 1739 | 588.2 | 862.2 | 3 |
| vecindex-B1 | single | 32 | 400 | 0.9738 | 917 | 914 to 921 | 1104.9 | 1543.5 | 2 |
| vecindex-B1 | single | 32 | 600 | 0.9849 | 631 | 629 to 637 | 1608.5 | 2271.0 | 3 |
| vecindex-B1 | single | 32 | 800 | 0.9907 | 486 | 484 to 488 | 2093.4 | 2983.7 | 3 |
| vecindex-B2 | single | 16 | 10 | 0.4950 | 29954 | 29904 to 30147 | 30.8 | 69.9 | 3 |
| vecindex-B2 | single | 16 | 20 | 0.6238 | 18541 | 18438 to 18547 | 50.5 | 108.2 | 3 |
| vecindex-B2 | single | 16 | 40 | 0.7293 | 11290 | 11279 to 11433 | 84.3 | 164.0 | 3 |
| vecindex-B2 | single | 16 | 80 | 0.8109 | 6734 | 6620 to 6750 | 144.4 | 259.7 | 3 |
| vecindex-B2 | single | 16 | 120 | 0.8487 | 4707 | 4654 to 4779 | 208.7 | 354.8 | 3 |
| vecindex-B2 | single | 16 | 200 | 0.8886 | 3129 | 3107 to 3146 | 318.0 | 504.4 | 3 |
| vecindex-B2 | single | 16 | 400 | 0.9326 | 1662 | 1626 to 1688 | 599.8 | 887.5 | 3 |
| vecindex-B2 | single | 16 | 600 | 0.9522 | 1164 | 1151 to 1178 | 858.4 | 1258.0 | 3 |
| vecindex-B2 | single | 16 | 800 | 0.9628 | 883 | 880 to 895 | 1134.4 | 1687.1 | 4 |
| vecindex-B2 | single | 32 | 10 | 0.5990 | 18827 | 18815 to 19027 | 49.5 | 106.9 | 3 |
| vecindex-B2 | single | 32 | 20 | 0.7152 | 11973 | 11898 to 12133 | 78.9 | 158.5 | 3 |
| vecindex-B2 | single | 32 | 40 | 0.8073 | 7349 | 7197 to 7357 | 131.8 | 241.3 | 3 |
| vecindex-B2 | single | 32 | 80 | 0.8776 | 4204 | 4175 to 4242 | 235.3 | 398.3 | 3 |
| vecindex-B2 | single | 32 | 120 | 0.9107 | 3016 | 2996 to 3018 | 331.2 | 524.2 | 3 |
| vecindex-B2 | single | 32 | 200 | 0.9430 | 1886 | 1876 to 1906 | 533.2 | 815.5 | 3 |
| vecindex-B2 | single | 32 | 400 | 0.9738 | 1032 | 1016 to 1050 | 977.9 | 1473.5 | 3 |
| vecindex-B2 | single | 32 | 600 | 0.9849 | 725 | 725 to 725 | 1399.1 | 2082.5 | 1 |
| vecindex-B2 | single | 32 | 800 | 0.9907 | 554 | 554 to 558 | 1824.9 | 2704.8 | 3 |

#### QPS at recall

| Dataset | Implementation | QPS at 0.90 | QPS at 0.95 |
|---|---|---|---|
| glove-100-angular | hnswlib | 3032 (single, M 32, ef 120) | 1168 (single, M 16, ef 600) |
| glove-100-angular | vecindex-B0 | 2291 (single, M 32, ef 120) | 831 (single, M 16, ef 600) |
| glove-100-angular | vecindex-B1 | 2732 (single, M 32, ef 120) | 976 (single, M 16, ef 600) |
| glove-100-angular | vecindex-B2 | 3016 (single, M 32, ef 120) | 1164 (single, M 16, ef 600) |
| glove-100-angular | vecindex-B0 / hnswlib | 0.76 (0.75 to 0.78) | 0.71 (0.68 to 0.72) |
| glove-100-angular | vecindex-B1 / hnswlib | 0.90 (0.90 to 0.92) | 0.84 (0.82 to 0.85) |
| glove-100-angular | vecindex-B2 / hnswlib | 0.99 (0.98 to 1.01) | 1.00 (0.97 to 1.01) |

#### Builds

| Build | vecindex commit | bench/ commit | SHA-256 of its annbench |
|---|---|---|---|
| B0 | 30ece5f455edea9f780d6dbd8c9c79678bf22941 | 9abae61d23d64f2790d2d4f66f89b8e725fb1772 | d484d7dcb2b3c559cbfdbd957435fe9d777ea3429c4aded1edeb17d126f2cec0 |
| B1 | b49d6a7fb389e34e124a63da4a8f35820515b925 | 9abae61d23d64f2790d2d4f66f89b8e725fb1772 | da17d713e129e07daa288e41ba95456a8700f9ae0be9548601496dd6cc4b4414 |
| B2 | 8c689cca49650cd32fce8b496413411fa0e8718e | 9abae61d23d64f2790d2d4f66f89b8e725fb1772 | d4e395385de79fab62f5233a499d1487de65132dfaddc45b8f788292b3fb3cec |

#### C1: B1 against B0

| Dataset | Slot | M | ef | B0 QPS | B1 QPS | Valid passes | r | Separated |
|---|---|---|---|---|---|---|---|---|
| glove-100-angular | S3-A | 16 | 10 | 25253 | 28381 | 3, 3 | 1.124 | yes |
| glove-100-angular | S3-A | 16 | 20 | 15374 | 17328 | 3, 3 | 1.127 | yes |
| glove-100-angular | S3-A | 16 | 40 | 8948 | 10303 | 3, 3 | 1.151 | yes |
| glove-100-angular | S3-A | 16 | 80 | 5175 | 5884 | 3, 3 | 1.137 | yes |
| glove-100-angular | S3-A | 16 | 120 | 3722 | 4188 | 3, 3 | 1.125 | yes |
| glove-100-angular | S3-A | 16 | 200 | 2311 | 2682 | 3, 3 | 1.161 | yes |
| glove-100-angular | S3-A | 16 | 400 | 1264 | 1423 | 3, 3 | 1.126 | yes |
| glove-100-angular | S3-A | 16 | 600 | 831 | 976 | 3, 3 | 1.175 | yes |
| glove-100-angular | S3-A | 16 | 800 | 655 | 755 | 3, 3 | 1.152 | yes |
| glove-100-angular | S3-A | 32 | 10 | 16102 | 18783 | 3, 3 | 1.167 | yes |
| glove-100-angular | S3-A | 32 | 20 | 10089 | 11451 | 3, 3 | 1.135 | yes |
| glove-100-angular | S3-A | 32 | 40 | 5778 | 6853 | 3, 3 | 1.186 | yes |
| glove-100-angular | S3-A | 32 | 80 | 3334 | 3853 | 3, 3 | 1.155 | yes |
| glove-100-angular | S3-A | 32 | 120 | 2291 | 2732 | 3, 3 | 1.193 | yes |
| glove-100-angular | S3-A | 32 | 200 | 1453 | 1705 | 3, 3 | 1.174 | yes |
| glove-100-angular | S3-A | 32 | 400 | 785 | 917 | 3, 2 | 1.169 | yes |
| glove-100-angular | S3-A | 32 | 600 | 542 | 631 | 3, 3 | 1.165 | yes |
| glove-100-angular | S3-A | 32 | 800 | 417 | 486 | 3, 3 | 1.166 | yes |

#### C2: B2 against B1

| Dataset | Slot | M | ef | B1 QPS | B2 QPS | Valid passes | r | Separated |
|---|---|---|---|---|---|---|---|---|
| glove-100-angular | S3-A | 16 | 10 | 28381 | 29954 | 3, 3 | 1.055 | yes |
| glove-100-angular | S3-A | 16 | 20 | 17328 | 18541 | 3, 3 | 1.070 | yes |
| glove-100-angular | S3-A | 16 | 40 | 10303 | 11290 | 3, 3 | 1.096 | yes |
| glove-100-angular | S3-A | 16 | 80 | 5884 | 6734 | 3, 3 | 1.144 | yes |
| glove-100-angular | S3-A | 16 | 120 | 4188 | 4707 | 3, 3 | 1.124 | yes |
| glove-100-angular | S3-A | 16 | 200 | 2682 | 3129 | 3, 3 | 1.167 | yes |
| glove-100-angular | S3-A | 16 | 400 | 1423 | 1662 | 3, 3 | 1.168 | yes |
| glove-100-angular | S3-A | 16 | 600 | 976 | 1164 | 3, 3 | 1.192 | yes |
| glove-100-angular | S3-A | 16 | 800 | 755 | 883 | 3, 4 | 1.169 | yes |
| glove-100-angular | S3-A | 32 | 10 | 18783 | 18827 | 3, 3 | 1.002 | no |
| glove-100-angular | S3-A | 32 | 20 | 11451 | 11973 | 3, 3 | 1.046 | yes |
| glove-100-angular | S3-A | 32 | 40 | 6853 | 7349 | 3, 3 | 1.072 | yes |
| glove-100-angular | S3-A | 32 | 80 | 3853 | 4204 | 3, 3 | 1.091 | yes |
| glove-100-angular | S3-A | 32 | 120 | 2732 | 3016 | 3, 3 | 1.104 | yes |
| glove-100-angular | S3-A | 32 | 200 | 1705 | 1886 | 3, 3 | 1.107 | yes |
| glove-100-angular | S3-A | 32 | 400 | 917 | 1032 | 2, 3 | 1.125 | yes |
| glove-100-angular | S3-A | 32 | 600 | 631 | 725 | 3, 1 | not counted |  |
| glove-100-angular | S3-A | 32 | 800 | 486 | 554 | 3, 3 | 1.139 | yes |
