#### glove-100-angular

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| hnswlib | batch | 16 | 400 | 0.9328 | 1726 | 1633 to 1747 | 0.0 | 0.0 | 4 |
| hnswlib | batch | 16 | 600 | 0.9522 | 1140 | 1130 to 1170 | 0.0 | 0.0 | 3 |
| hnswlib | batch | 32 | 120 | 0.9100 | 3074 | 2929 to 3127 | 0.0 | 0.0 | 3 |
| hnswlib | batch | 32 | 400 | 0.9738 | 1005 | 991 to 1029 | 0.0 | 0.0 | 3 |
| hnswlib | single | 16 | 10 | 0.4937 | 33395 | 30795 to 33685 | 28.5 | 51.5 | 3 |
| hnswlib | single | 16 | 20 | 0.6227 | 20572 | 17756 to 20774 | 46.1 | 86.0 | 4 |
| hnswlib | single | 16 | 40 | 0.7293 | 12228 | 12066 to 12337 | 78.9 | 134.6 | 3 |
| hnswlib | single | 16 | 80 | 0.8109 | 6985 | 6917 to 7230 | 141.0 | 222.0 | 3 |
| hnswlib | single | 16 | 120 | 0.8492 | 5128 | 4844 to 5180 | 194.2 | 290.6 | 3 |
| hnswlib | single | 16 | 200 | 0.8890 | 3217 | 3016 to 3340 | 312.7 | 430.7 | 3 |
| hnswlib | single | 16 | 400 | 0.9328 | 1687 | 1649 to 1695 | 602.6 | 762.6 | 3 |
| hnswlib | single | 16 | 600 | 0.9522 | 1170 | 1137 to 1188 | 871.4 | 1080.2 | 4 |
| hnswlib | single | 16 | 800 | 0.9632 | 866 | 822 to 879 | 1177.8 | 1456.1 | 4 |
| hnswlib | single | 32 | 10 | 0.5998 | 20186 | 19858 to 20687 | 47.3 | 86.4 | 4 |
| hnswlib | single | 32 | 20 | 0.7158 | 12678 | 11990 to 13172 | 75.8 | 137.8 | 4 |
| hnswlib | single | 32 | 40 | 0.8067 | 7745 | 7235 to 7791 | 127.1 | 206.9 | 3 |
| hnswlib | single | 32 | 80 | 0.8767 | 4420 | 4098 to 4457 | 228.2 | 345.0 | 4 |
| hnswlib | single | 32 | 120 | 0.9100 | 3005 | 2936 to 3107 | 338.0 | 472.6 | 4 |
| hnswlib | single | 32 | 200 | 0.9424 | 1883 | 1874 to 1912 | 542.7 | 710.7 | 3 |
| hnswlib | single | 32 | 400 | 0.9738 | 972 | 968 to 1017 | 1060.2 | 1337.5 | 3 |
| hnswlib | single | 32 | 600 | 0.9849 | 671 | 656 to 706 | 1533.9 | 1964.3 | 3 |
| hnswlib | single | 32 | 800 | 0.9908 | 517 | 504 to 526 | 1995.9 | 2541.2 | 3 |
| vecindex-B2 | single | 16 | 10 | 0.4950 | 33939 | 31660 to 34996 | 27.7 | 54.9 | 3 |
| vecindex-B2 | single | 16 | 20 | 0.6238 | 21663 | 21165 to 21795 | 43.9 | 82.5 | 3 |
| vecindex-B2 | single | 16 | 40 | 0.7293 | 12506 | 10223 to 13175 | 77.2 | 139.0 | 4 |
| vecindex-B2 | single | 16 | 80 | 0.8109 | 6609 | 6525 to 7512 | 149.6 | 244.3 | 3 |
| vecindex-B2 | single | 16 | 120 | 0.8487 | 5298 | 4874 to 5525 | 188.8 | 289.7 | 3 |
| vecindex-B2 | single | 16 | 200 | 0.8886 | 3454 | 3270 to 3531 | 292.4 | 413.7 | 3 |
| vecindex-B2 | single | 16 | 400 | 0.9326 | 1796 | 1683 to 1855 | 564.3 | 779.8 | 4 |
| vecindex-B2 | single | 16 | 600 | 0.9522 | 1241 | 1201 to 1280 | 818.0 | 1104.1 | 4 |
| vecindex-B2 | single | 16 | 800 | 0.9628 | 922 | 892 to 923 | 1099.0 | 1494.0 | 3 |
| vecindex-B2 | single | 32 | 10 | 0.5990 | 20831 | 19333 to 22293 | 45.7 | 89.2 | 3 |
| vecindex-B2 | single | 32 | 20 | 0.7152 | 13229 | 12045 to 13907 | 72.9 | 132.5 | 4 |
| vecindex-B2 | single | 32 | 40 | 0.8073 | 7908 | 7322 to 8188 | 124.5 | 209.4 | 3 |
| vecindex-B2 | single | 32 | 80 | 0.8776 | 4602 | 4227 to 4763 | 218.1 | 332.1 | 5 |
| vecindex-B2 | single | 32 | 120 | 0.9107 | 3274 | 2922 to 3342 | 310.3 | 447.8 | 3 |
| vecindex-B2 | single | 32 | 200 | 0.9430 | 2024 | 1941 to 2154 | 504.7 | 695.4 | 4 |
| vecindex-B2 | single | 32 | 400 | 0.9738 | 1064 | 1034 to 1102 | 963.3 | 1309.2 | 3 |
| vecindex-B2 | single | 32 | 600 | 0.9849 | 772 | 705 to 794 | 1321.6 | 1881.3 | 3 |
| vecindex-B2 | single | 32 | 800 | 0.9907 | 585 | 536 to 613 | 1749.4 | 2452.4 | 4 |
| vecindex-BL | single | 16 | 10 | 0.4950 | 33286 | 30099 to 35211 | 28.4 | 55.2 | 4 |
| vecindex-BL | single | 16 | 20 | 0.6238 | 20167 | 19479 to 21498 | 47.1 | 89.7 | 3 |
| vecindex-BL | single | 16 | 40 | 0.7293 | 13040 | 12149 to 13195 | 74.1 | 131.5 | 3 |
| vecindex-BL | single | 16 | 80 | 0.8109 | 7597 | 6967 to 7610 | 130.3 | 211.4 | 3 |
| vecindex-BL | single | 16 | 120 | 0.8487 | 5241 | 4962 to 5433 | 190.5 | 295.2 | 3 |
| vecindex-BL | single | 16 | 200 | 0.8886 | 3545 | 3050 to 3566 | 285.0 | 400.7 | 3 |
| vecindex-BL | single | 16 | 400 | 0.9326 | 1788 | 1667 to 1881 | 569.4 | 754.2 | 4 |
| vecindex-BL | single | 16 | 600 | 0.9522 | 1224 | 1147 to 1284 | 830.4 | 1132.5 | 4 |
| vecindex-BL | single | 16 | 800 | 0.9628 | 935 | 874 to 956 | 1086.5 | 1470.9 | 4 |
| vecindex-BL | single | 32 | 10 | 0.5990 | 21206 | 19901 to 22361 | 44.9 | 87.0 | 3 |
| vecindex-BL | single | 32 | 20 | 0.7152 | 12599 | 12333 to 13833 | 76.6 | 138.1 | 4 |
| vecindex-BL | single | 32 | 40 | 0.8073 | 8098 | 7413 to 8181 | 121.5 | 205.8 | 3 |
| vecindex-BL | single | 32 | 80 | 0.8776 | 4748 | 4576 to 4762 | 212.3 | 319.4 | 3 |
| vecindex-BL | single | 32 | 120 | 0.9107 | 3270 | 3068 to 3399 | 310.6 | 443.0 | 3 |
| vecindex-BL | single | 32 | 200 | 0.9430 | 2125 | 2062 to 2130 | 481.0 | 665.5 | 3 |
| vecindex-BL | single | 32 | 400 | 0.9738 | 1110 | 1093 to 1146 | 921.6 | 1259.1 | 3 |
| vecindex-BL | single | 32 | 600 | 0.9849 | 736 | 698 to 798 | 1392.4 | 1919.2 | 3 |
| vecindex-BL | single | 32 | 800 | 0.9907 | 586 | 558 to 592 | 1744.5 | 2424.5 | 4 |

#### sift-128-euclidean

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| hnswlib | batch | 16 | 40 | 0.9308 | 13025 | 12307 to 13631 | 0.0 | 0.0 | 3 |
| hnswlib | batch | 16 | 80 | 0.9773 | 7265 | 7209 to 7397 | 0.0 | 0.0 | 3 |
| hnswlib | batch | 32 | 20 | 0.9046 | 15618 | 15144 to 16269 | 0.0 | 0.0 | 4 |
| hnswlib | batch | 32 | 40 | 0.9679 | 9044 | 8901 to 9183 | 0.0 | 0.0 | 3 |
| hnswlib | single | 16 | 10 | 0.7133 | 33593 | 32398 to 34524 | 29.1 | 47.8 | 3 |
| hnswlib | single | 16 | 20 | 0.8438 | 21496 | 21479 to 21693 | 46.0 | 70.2 | 3 |
| hnswlib | single | 16 | 40 | 0.9308 | 12880 | 12423 to 13418 | 78.6 | 106.6 | 4 |
| hnswlib | single | 16 | 80 | 0.9773 | 7298 | 7010 to 7306 | 140.8 | 178.2 | 3 |
| hnswlib | single | 16 | 120 | 0.9898 | 5228 | 5113 to 5364 | 197.4 | 242.0 | 3 |
| hnswlib | single | 16 | 200 | 0.9969 | 3346 | 3188 to 3446 | 309.0 | 380.9 | 3 |
| hnswlib | single | 32 | 10 | 0.7946 | 23414 | 23074 to 24372 | 42.2 | 70.6 | 4 |
| hnswlib | single | 32 | 20 | 0.9046 | 15466 | 14484 to 15776 | 65.7 | 96.6 | 4 |
| hnswlib | single | 32 | 40 | 0.9679 | 9278 | 8667 to 9282 | 111.6 | 146.3 | 3 |
| hnswlib | single | 32 | 80 | 0.9923 | 5095 | 5003 to 5342 | 204.2 | 266.6 | 4 |
| vecindex-BL | single | 16 | 10 | 0.7154 | 37115 | 36138 to 39837 | 26.1 | 44.7 | 3 |
| vecindex-BL | single | 16 | 20 | 0.8443 | 24855 | 24694 to 25170 | 39.7 | 62.3 | 3 |
| vecindex-BL | single | 16 | 40 | 0.9323 | 14702 | 13171 to 15434 | 68.9 | 96.5 | 4 |
| vecindex-BL | single | 16 | 80 | 0.9781 | 8129 | 7972 to 8618 | 126.0 | 165.9 | 3 |
| vecindex-BL | single | 16 | 120 | 0.9901 | 6022 | 5765 to 6182 | 170.4 | 225.9 | 4 |
| vecindex-BL | single | 32 | 10 | 0.7963 | 26977 | 26604 to 28045 | 36.5 | 62.5 | 3 |
| vecindex-BL | single | 32 | 20 | 0.9072 | 18087 | 18029 to 18326 | 56.0 | 85.4 | 3 |
| vecindex-BL | single | 32 | 40 | 0.9691 | 10622 | 10065 to 10847 | 96.9 | 134.5 | 3 |
| vecindex-BL | single | 32 | 80 | 0.9926 | 5909 | 5813 to 6383 | 174.9 | 240.8 | 3 |

#### QPS at recall

| Dataset | Implementation | QPS at 0.90 | QPS at 0.95 |
|---|---|---|---|
| glove-100-angular | hnswlib | 3005 (single, M 32, ef 120) | 1170 (single, M 16, ef 600) |
| glove-100-angular | vecindex-B2 | 3274 (single, M 32, ef 120) | 1241 (single, M 16, ef 600) |
| glove-100-angular | vecindex-BL | 3270 (single, M 32, ef 120) | 1224 (single, M 16, ef 600) |
| glove-100-angular | vecindex-B2 / hnswlib | 1.09 (0.94 to 1.14) | 1.06 (1.01 to 1.13) |
| glove-100-angular | vecindex-BL / hnswlib | 1.09 (0.99 to 1.16) | 1.05 (0.97 to 1.13) |
| sift-128-euclidean | hnswlib | 15466 (single, M 32, ef 20) | 9278 (single, M 32, ef 40) |
| sift-128-euclidean | vecindex-BL | 18087 (single, M 32, ef 20) | 10622 (single, M 32, ef 40) |
| sift-128-euclidean | vecindex-BL / hnswlib | 1.17 (1.14 to 1.27) | 1.14 (1.08 to 1.25) |

#### Builds

| Build | vecindex commit | bench/ commit | SHA-256 of its annbench |
|---|---|---|---|
| B2 | 8c689cca49650cd32fce8b496413411fa0e8718e | 9abae61d23d64f2790d2d4f66f89b8e725fb1772+heap | fe7d5e5d9bfd69bb7d287e4b942c6149d42cb171b3c1704bbe754cbda4bb031a |
| BL | 8fc27829760bacdaaf9d371bf3a8c683752b792a | 9abae61d23d64f2790d2d4f66f89b8e725fb1772+heap | 41dd0ec566b7e85962e633f83e0f22e8b09f9354bec0586499271f41be9080cf |

#### C1: BL against B2

| Dataset | Slot | M | ef | B2 QPS | BL QPS | Valid passes | r | Separated |
|---|---|---|---|---|---|---|---|---|
| glove-100-angular | S4-glove | 16 | 10 | 33939 | 33286 | 3, 4 | 0.981 | no |
| glove-100-angular | S4-glove | 16 | 20 | 21663 | 20167 | 3, 3 | 0.931 | no |
| glove-100-angular | S4-glove | 16 | 40 | 12506 | 13040 | 4, 3 | 1.043 | no |
| glove-100-angular | S4-glove | 16 | 80 | 6609 | 7597 | 3, 3 | 1.150 | no |
| glove-100-angular | S4-glove | 16 | 120 | 5298 | 5241 | 3, 3 | 0.989 | no |
| glove-100-angular | S4-glove | 16 | 200 | 3454 | 3545 | 3, 3 | 1.026 | no |
| glove-100-angular | S4-glove | 16 | 400 | 1796 | 1788 | 4, 4 | 0.995 | no |
| glove-100-angular | S4-glove | 16 | 600 | 1241 | 1224 | 4, 4 | 0.986 | no |
| glove-100-angular | S4-glove | 16 | 800 | 922 | 935 | 3, 4 | 1.014 | no |
| glove-100-angular | S4-glove | 32 | 10 | 20831 | 21206 | 3, 3 | 1.018 | no |
| glove-100-angular | S4-glove | 32 | 20 | 13229 | 12599 | 4, 4 | 0.952 | no |
| glove-100-angular | S4-glove | 32 | 40 | 7908 | 8098 | 3, 3 | 1.024 | no |
| glove-100-angular | S4-glove | 32 | 80 | 4602 | 4748 | 5, 3 | 1.032 | no |
| glove-100-angular | S4-glove | 32 | 120 | 3274 | 3270 | 3, 3 | 0.999 | no |
| glove-100-angular | S4-glove | 32 | 200 | 2024 | 2125 | 4, 3 | 1.050 | no |
| glove-100-angular | S4-glove | 32 | 400 | 1064 | 1110 | 3, 3 | 1.044 | no |
| glove-100-angular | S4-glove | 32 | 600 | 772 | 736 | 3, 3 | 0.953 | no |
| glove-100-angular | S4-glove | 32 | 800 | 585 | 586 | 4, 4 | 1.003 | no |
| sift-128-euclidean | S4-sift | 16 | 10 | none | 37115 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 20 | none | 24855 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 40 | none | 14702 | 0, 4 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 80 | none | 8129 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 120 | none | 6022 | 0, 4 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 10 | none | 26977 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 20 | none | 18087 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 40 | none | 10622 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 80 | none | 5909 | 0, 3 | not counted |  |

C1, BL against B2: 18 of 27 points counted; median r 1.008 (at least 1.03: no); 0 of 18 separated (at least two thirds: no); median r per dataset glove-100-angular 1.008, nytimes-256-angular none, sift-128-euclidean none, yandex-200-cosine none (each at least 1.00: no); under half of their points counted: sift-128-euclidean. Outcome: pending, nytimes-256-angular, yandex-200-cosine not run; sift-128-euclidean to run once more (rule 4).
