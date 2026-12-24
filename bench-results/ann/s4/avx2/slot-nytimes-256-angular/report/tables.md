#### nytimes-256-angular

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| hnswlib | batch | 16 | 120 | 0.9123 | 2735 | 2720 to 2842 | 0.0 | 0.0 | 3 |
| hnswlib | batch | 16 | 400 | 0.9540 | 933 | 878 to 953 | 0.0 | 0.0 | 4 |
| hnswlib | batch | 32 | 80 | 0.9300 | 2148 | 2076 to 2188 | 0.0 | 0.0 | 4 |
| hnswlib | batch | 32 | 200 | 0.9614 | 942 | 840 to 976 | 0.0 | 0.0 | 3 |
| hnswlib | single | 16 | 10 | 0.6221 | 16715 | 16011 to 17053 | 56.7 | 108.4 | 4 |
| hnswlib | single | 16 | 20 | 0.7513 | 10064 | 9946 to 10913 | 94.1 | 177.9 | 3 |
| hnswlib | single | 16 | 40 | 0.8389 | 6199 | 5934 to 6698 | 153.7 | 286.5 | 4 |
| hnswlib | single | 16 | 80 | 0.8898 | 3923 | 3503 to 3949 | 249.0 | 421.9 | 5 |
| hnswlib | single | 16 | 120 | 0.9123 | 2647 | 2505 to 2862 | 374.5 | 592.1 | 4 |
| hnswlib | single | 16 | 200 | 0.9312 | 1761 | 1733 to 1794 | 572.1 | 833.0 | 3 |
| hnswlib | single | 16 | 400 | 0.9540 | 986 | 969 to 992 | 1047.0 | 1322.8 | 3 |
| hnswlib | single | 16 | 600 | 0.9656 | 632 | 602 to 671 | 1649.3 | 2003.5 | 4 |
| hnswlib | single | 16 | 800 | 0.9731 | 482 | 384 to 507 | 2167.3 | 2583.0 | 4 |
| hnswlib | single | 32 | 10 | 0.7704 | 9844 | 9417 to 10156 | 96.3 | 184.5 | 3 |
| hnswlib | single | 32 | 20 | 0.8508 | 6510 | 6214 to 6972 | 146.6 | 277.4 | 4 |
| hnswlib | single | 32 | 40 | 0.8987 | 3872 | 3756 to 4065 | 252.0 | 441.3 | 4 |
| hnswlib | single | 32 | 80 | 0.9300 | 2122 | 2084 to 2278 | 472.9 | 722.3 | 3 |
| hnswlib | single | 32 | 120 | 0.9443 | 1542 | 1515 to 1592 | 661.6 | 921.0 | 3 |
| hnswlib | single | 32 | 200 | 0.9614 | 963 | 937 to 993 | 1077.3 | 1446.5 | 3 |
| hnswlib | single | 32 | 400 | 0.9791 | 520 | 513 to 532 | 2017.8 | 2460.6 | 4 |
| hnswlib | single | 32 | 600 | 0.9873 | 350 | 308 to 358 | 3010.8 | 3610.9 | 5 |
| hnswlib | single | 32 | 800 | 0.9916 | 271 | 259 to 275 | 3879.1 | 4679.0 | 3 |
| vecindex-B2 | single | 16 | 10 | 0.6272 | 19870 | 19102 to 20681 | 46.3 | 113.7 | 4 |
| vecindex-B2 | single | 16 | 20 | 0.7514 | 12173 | 11810 to 12929 | 76.1 | 169.0 | 3 |
| vecindex-B2 | single | 16 | 40 | 0.8380 | 7871 | 7129 to 7882 | 118.7 | 257.7 | 3 |
| vecindex-B2 | single | 16 | 80 | 0.8899 | 4595 | 4199 to 4651 | 207.7 | 394.8 | 4 |
| vecindex-B2 | single | 16 | 120 | 0.9099 | 3222 | 3171 to 3303 | 300.1 | 562.2 | 3 |
| vecindex-B2 | single | 16 | 200 | 0.9295 | 1993 | 1963 to 2103 | 492.7 | 928.2 | 3 |
| vecindex-B2 | single | 16 | 400 | 0.9521 | 1124 | 1062 to 1140 | 907.0 | 1257.1 | 4 |
| vecindex-B2 | single | 16 | 600 | 0.9635 | 734 | 702 to 752 | 1392.2 | 2031.2 | 4 |
| vecindex-B2 | single | 16 | 800 | 0.9714 | 577 | 544 to 581 | 1780.7 | 2395.6 | 3 |
| vecindex-B2 | single | 32 | 10 | 0.7653 | 12030 | 11808 to 13237 | 76.9 | 171.0 | 3 |
| vecindex-B2 | single | 32 | 20 | 0.8478 | 7686 | 7466 to 8122 | 121.2 | 262.4 | 4 |
| vecindex-B2 | single | 32 | 40 | 0.8967 | 4536 | 4474 to 4577 | 210.1 | 423.8 | 3 |
| vecindex-B2 | single | 32 | 80 | 0.9295 | 2654 | 2555 to 2745 | 372.1 | 639.8 | 4 |
| vecindex-B2 | single | 32 | 120 | 0.9440 | 1863 | 1800 to 1911 | 533.4 | 908.5 | 4 |
| vecindex-B2 | single | 32 | 200 | 0.9608 | 1140 | 1111 to 1202 | 895.6 | 1302.1 | 3 |
| vecindex-B2 | single | 32 | 400 | 0.9783 | 631 | 615 to 633 | 1650.6 | 2296.0 | 3 |
| vecindex-B2 | single | 32 | 600 | 0.9867 | 416 | 407 to 422 | 2528.6 | 3163.3 | 3 |
| vecindex-B2 | single | 32 | 800 | 0.9912 | 322 | 312 to 326 | 3255.4 | 4084.1 | 3 |
| vecindex-BL | single | 16 | 10 | 0.6505 | 18881 | 18654 to 19334 | 48.7 | 115.9 | 3 |
| vecindex-BL | single | 16 | 20 | 0.7665 | 11419 | 10731 to 11903 | 80.7 | 178.5 | 3 |
| vecindex-BL | single | 16 | 40 | 0.8472 | 7254 | 6682 to 7307 | 128.7 | 273.4 | 3 |
| vecindex-BL | single | 16 | 80 | 0.8964 | 4297 | 4294 to 4376 | 222.5 | 433.3 | 3 |
| vecindex-BL | single | 16 | 120 | 0.9151 | 2958 | 2871 to 3040 | 329.7 | 588.6 | 3 |
| vecindex-BL | single | 16 | 200 | 0.9340 | 1909 | 1899 to 1953 | 519.9 | 905.0 | 3 |
| vecindex-BL | single | 16 | 400 | 0.9562 | 1045 | 983 to 1056 | 979.5 | 1366.0 | 3 |
| vecindex-BL | single | 16 | 600 | 0.9683 | 705 | 659 to 706 | 1450.3 | 2204.1 | 3 |
| vecindex-BL | single | 16 | 800 | 0.9764 | 507 | 431 to 546 | 2049.4 | 2566.1 | 3 |
| vecindex-BL | single | 32 | 10 | 0.7838 | 11127 | 9057 to 12066 | 83.0 | 182.8 | 3 |
| vecindex-BL | single | 32 | 20 | 0.8586 | 7414 | 6918 to 7564 | 125.7 | 269.1 | 3 |
| vecindex-BL | single | 32 | 40 | 0.9056 | 4413 | 4191 to 4523 | 218.8 | 413.1 | 3 |
| vecindex-BL | single | 32 | 80 | 0.9344 | 2492 | 2376 to 2559 | 401.3 | 635.0 | 4 |
| vecindex-BL | single | 32 | 120 | 0.9488 | 1709 | 1664 to 1794 | 592.0 | 889.6 | 4 |
| vecindex-BL | single | 32 | 200 | 0.9644 | 1040 | 1019 to 1111 | 978.2 | 1579.1 | 3 |
| vecindex-BL | single | 32 | 400 | 0.9817 | 576 | 554 to 595 | 1804.5 | 2488.6 | 4 |
| vecindex-BL | single | 32 | 600 | 0.9892 | 392 | 391 to 393 | 2668.2 | 3516.8 | 3 |
| vecindex-BL | single | 32 | 800 | 0.9932 | 298 | 290 to 303 | 3521.8 | 4373.2 | 3 |

#### QPS at recall

| Dataset | Implementation | QPS at 0.90 | QPS at 0.95 |
|---|---|---|---|
| nytimes-256-angular | hnswlib | 2735 (batch, M 16, ef 120) | 986 (single, M 16, ef 400) |
| nytimes-256-angular | vecindex-B2 | 3222 (single, M 16, ef 120) | 1140 (single, M 32, ef 200) |
| nytimes-256-angular | vecindex-BL | 4413 (single, M 32, ef 40) | 1045 (single, M 16, ef 400) |
| nytimes-256-angular | vecindex-B2 / hnswlib | 1.18 (1.12 to 1.21) | 1.16 (1.12 to 1.24) |
| nytimes-256-angular | vecindex-BL / hnswlib | 1.61 (1.47 to 1.66) | 1.06 (0.99 to 1.09) |

#### Builds

| Build | vecindex commit | bench/ commit | SHA-256 of its annbench |
|---|---|---|---|
| B2 | 8c689cca49650cd32fce8b496413411fa0e8718e | 9abae61d23d64f2790d2d4f66f89b8e725fb1772+heap | fe7d5e5d9bfd69bb7d287e4b942c6149d42cb171b3c1704bbe754cbda4bb031a |
| BL | 8fc27829760bacdaaf9d371bf3a8c683752b792a | 9abae61d23d64f2790d2d4f66f89b8e725fb1772+heap | 41dd0ec566b7e85962e633f83e0f22e8b09f9354bec0586499271f41be9080cf |

#### C1: BL against B2

| Dataset | Slot | M | ef | B2 QPS | BL QPS | Valid passes | r | Separated |
|---|---|---|---|---|---|---|---|---|
| nytimes-256-angular | S4-nytimes | 16 | 10 | 19870 | 18881 | 4, 3 | 0.950 | no |
| nytimes-256-angular | S4-nytimes | 16 | 20 | 12173 | 11419 | 3, 3 | 0.938 | no |
| nytimes-256-angular | S4-nytimes | 16 | 40 | 7871 | 7254 | 3, 3 | 0.922 | no |
| nytimes-256-angular | S4-nytimes | 16 | 80 | 4595 | 4297 | 4, 3 | 0.935 | no |
| nytimes-256-angular | S4-nytimes | 16 | 120 | 3222 | 2958 | 3, 3 | 0.918 | no |
| nytimes-256-angular | S4-nytimes | 16 | 200 | 1993 | 1909 | 3, 3 | 0.958 | no |
| nytimes-256-angular | S4-nytimes | 16 | 400 | 1124 | 1045 | 4, 3 | 0.930 | no |
| nytimes-256-angular | S4-nytimes | 16 | 600 | 734 | 705 | 4, 3 | 0.960 | no |
| nytimes-256-angular | S4-nytimes | 16 | 800 | 577 | 507 | 3, 3 | 0.878 | no |
| nytimes-256-angular | S4-nytimes | 32 | 10 | 12030 | 11127 | 3, 3 | 0.925 | no |
| nytimes-256-angular | S4-nytimes | 32 | 20 | 7686 | 7414 | 4, 3 | 0.965 | no |
| nytimes-256-angular | S4-nytimes | 32 | 40 | 4536 | 4413 | 3, 3 | 0.973 | no |
| nytimes-256-angular | S4-nytimes | 32 | 80 | 2654 | 2492 | 4, 4 | 0.939 | no |
| nytimes-256-angular | S4-nytimes | 32 | 120 | 1863 | 1709 | 4, 4 | 0.918 | no |
| nytimes-256-angular | S4-nytimes | 32 | 200 | 1140 | 1040 | 3, 3 | 0.913 | no |
| nytimes-256-angular | S4-nytimes | 32 | 400 | 631 | 576 | 3, 4 | 0.913 | no |
| nytimes-256-angular | S4-nytimes | 32 | 600 | 416 | 392 | 3, 3 | 0.943 | no |
| nytimes-256-angular | S4-nytimes | 32 | 800 | 322 | 298 | 3, 3 | 0.926 | no |
