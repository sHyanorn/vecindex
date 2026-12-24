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

#### yandex-200-cosine

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| hnswlib | batch | 16 | 80 | 0.9194 | 4812 | 4584 to 4945 | 0.0 | 0.0 | 5 |
| hnswlib | batch | 16 | 200 | 0.9691 | 2202 | 1971 to 2211 | 0.0 | 0.0 | 3 |
| hnswlib | batch | 32 | 80 | 0.9517 | 3283 | 3135 to 3373 | 0.0 | 0.0 | 5 |
| hnswlib | single | 16 | 10 | 0.5804 | 19300 | 18589 to 20006 | 49.4 | 88.1 | 4 |
| hnswlib | single | 16 | 20 | 0.7268 | 12714 | 12614 to 13292 | 75.0 | 135.5 | 3 |
| hnswlib | single | 16 | 40 | 0.8450 | 7738 | 7698 to 8216 | 124.5 | 216.9 | 3 |
| hnswlib | single | 16 | 80 | 0.9194 | 4696 | 4557 to 4781 | 208.1 | 357.1 | 5 |
| hnswlib | single | 16 | 120 | 0.9424 | 3439 | 3380 to 3647 | 285.6 | 479.0 | 3 |
| hnswlib | single | 16 | 200 | 0.9691 | 2245 | 2210 to 2248 | 441.2 | 705.5 | 3 |
| hnswlib | single | 16 | 400 | 0.9865 | 1202 | 1096 to 1231 | 831.5 | 1175.6 | 3 |
| hnswlib | single | 16 | 600 | 0.9928 | 855 | 825 to 874 | 1168.9 | 1615.6 | 3 |
| hnswlib | single | 32 | 10 | 0.6736 | 13199 | 13011 to 13350 | 72.0 | 140.5 | 3 |
| hnswlib | single | 32 | 20 | 0.8017 | 8814 | 8437 to 8971 | 109.2 | 199.7 | 3 |
| hnswlib | single | 32 | 40 | 0.8932 | 5413 | 5298 to 5851 | 180.8 | 315.9 | 4 |
| hnswlib | single | 32 | 80 | 0.9517 | 3316 | 3168 to 3460 | 297.5 | 489.8 | 5 |
| hnswlib | single | 32 | 120 | 0.9712 | 2362 | 2283 to 2432 | 417.6 | 655.8 | 4 |
| hnswlib | single | 32 | 200 | 0.9860 | 1541 | 1520 to 1595 | 642.0 | 986.7 | 3 |
| hnswlib | single | 32 | 400 | 0.9945 | 833 | 810 to 841 | 1193.1 | 1802.7 | 3 |
| vecindex-B2 | single | 16 | 10 | 0.5748 | 21083 | 20378 to 21993 | 41.8 | 152.3 | 4 |
| vecindex-B2 | single | 16 | 20 | 0.7185 | 12394 | 12052 to 13254 | 71.1 | 249.8 | 3 |
| vecindex-B2 | single | 16 | 40 | 0.8384 | 8041 | 7180 to 8634 | 110.8 | 368.7 | 4 |
| vecindex-B2 | single | 16 | 80 | 0.9205 | 4600 | 4546 to 4795 | 195.4 | 675.8 | 5 |
| vecindex-B2 | single | 16 | 120 | 0.9447 | 3611 | 3552 to 3791 | 253.9 | 845.8 | 3 |
| vecindex-B2 | single | 16 | 200 | 0.9688 | 2308 | 2226 to 2360 | 394.8 | 1334.4 | 3 |
| vecindex-B2 | single | 16 | 400 | 0.9888 | 1296 | 1266 to 1342 | 709.3 | 2358.8 | 4 |
| vecindex-B2 | single | 16 | 600 | 0.9942 | 932 | 876 to 954 | 993.3 | 3391.8 | 3 |
| vecindex-B2 | single | 32 | 10 | 0.6589 | 14443 | 14359 to 14737 | 61.3 | 232.0 | 3 |
| vecindex-B2 | single | 32 | 20 | 0.7956 | 9173 | 8880 to 9321 | 97.0 | 360.4 | 3 |
| vecindex-B2 | single | 32 | 40 | 0.8906 | 5808 | 5625 to 5909 | 159.0 | 573.7 | 4 |
| vecindex-B2 | single | 32 | 80 | 0.9483 | 3529 | 3369 to 3592 | 259.7 | 919.5 | 3 |
| vecindex-B2 | single | 32 | 120 | 0.9663 | 2546 | 2412 to 2692 | 360.5 | 1308.9 | 4 |
| vecindex-B2 | single | 32 | 200 | 0.9831 | 1703 | 1657 to 1720 | 545.0 | 1832.6 | 3 |
| vecindex-B2 | single | 32 | 400 | 0.9934 | 940 | 892 to 968 | 983.7 | 3499.7 | 3 |
| vecindex-BL | single | 16 | 10 | 0.5748 | 21795 | 20261 to 22489 | 40.4 | 146.8 | 3 |
| vecindex-BL | single | 16 | 20 | 0.7185 | 12972 | 12509 to 13941 | 67.9 | 244.8 | 3 |
| vecindex-BL | single | 16 | 40 | 0.8384 | 8079 | 7921 to 8117 | 109.2 | 388.9 | 3 |
| vecindex-BL | single | 16 | 80 | 0.9205 | 4795 | 4624 to 4860 | 187.4 | 638.6 | 3 |
| vecindex-BL | single | 16 | 120 | 0.9447 | 3636 | 3578 to 3800 | 251.5 | 834.1 | 3 |
| vecindex-BL | single | 16 | 200 | 0.9688 | 2336 | 2336 to 2379 | 391.6 | 1310.4 | 3 |
| vecindex-BL | single | 16 | 400 | 0.9888 | 1253 | 1158 to 1296 | 734.5 | 2509.7 | 4 |
| vecindex-BL | single | 16 | 600 | 0.9942 | 922 | 852 to 956 | 1001.1 | 3491.7 | 3 |
| vecindex-BL | single | 32 | 10 | 0.6589 | 15054 | 14675 to 15229 | 58.4 | 227.5 | 3 |
| vecindex-BL | single | 32 | 20 | 0.7956 | 9599 | 9458 to 9627 | 93.1 | 356.0 | 3 |
| vecindex-BL | single | 32 | 40 | 0.8906 | 5801 | 5709 to 6113 | 155.4 | 567.2 | 3 |
| vecindex-BL | single | 32 | 80 | 0.9483 | 3438 | 3228 to 3604 | 265.5 | 957.8 | 5 |
| vecindex-BL | single | 32 | 120 | 0.9663 | 2669 | 2407 to 2694 | 345.6 | 1239.0 | 3 |
| vecindex-BL | single | 32 | 200 | 0.9831 | 1632 | 1572 to 1712 | 562.0 | 1938.2 | 3 |
| vecindex-BL | single | 32 | 400 | 0.9934 | 919 | 884 to 961 | 1022.9 | 3028.9 | 3 |

#### QPS at recall

| Dataset | Implementation | QPS at 0.90 | QPS at 0.95 |
|---|---|---|---|
| glove-100-angular | hnswlib | 2035 (single, M 32, ef 120) | 852 (batch, M 16, ef 600) |
| glove-100-angular | vecindex-B2 | 2238 (single, M 32, ef 120) | 866 (single, M 16, ef 600) |
| glove-100-angular | vecindex-BL | 2124 (single, M 32, ef 120) | 870 (single, M 16, ef 600) |
| glove-100-angular | vecindex-B2 / hnswlib | 1.10 (0.95 to 1.37) | 1.02 (0.96 to 1.06) |
| glove-100-angular | vecindex-BL / hnswlib | 1.04 (0.86 to 1.34) | 1.02 (1.00 to 1.08) |
| nytimes-256-angular | hnswlib | 2735 (batch, M 16, ef 120) | 986 (single, M 16, ef 400) |
| nytimes-256-angular | vecindex-B2 | 3222 (single, M 16, ef 120) | 1140 (single, M 32, ef 200) |
| nytimes-256-angular | vecindex-BL | 4413 (single, M 32, ef 40) | 1045 (single, M 16, ef 400) |
| nytimes-256-angular | vecindex-B2 / hnswlib | 1.18 (1.12 to 1.21) | 1.16 (1.12 to 1.24) |
| nytimes-256-angular | vecindex-BL / hnswlib | 1.61 (1.47 to 1.66) | 1.06 (0.99 to 1.09) |
| sift-128-euclidean | hnswlib | 11272 (batch, M 32, ef 20) | 6509 (single, M 32, ef 40) |
| sift-128-euclidean | vecindex-BL | 11377 (single, M 32, ef 20) | 6917 (single, M 32, ef 40) |
| sift-128-euclidean | vecindex-BL / hnswlib | 1.01 (0.96 to 1.11) | 1.06 (0.98 to 1.13) |
| yandex-200-cosine | hnswlib | 4696 (single, M 16, ef 80) | 3316 (single, M 32, ef 80) |
| yandex-200-cosine | vecindex-B2 | 4600 (single, M 16, ef 80) | 2546 (single, M 32, ef 120) |
| yandex-200-cosine | vecindex-BL | 4795 (single, M 16, ef 80) | 2669 (single, M 32, ef 120) |
| yandex-200-cosine | vecindex-B2 / hnswlib | 0.98 (0.95 to 1.05) | 0.77 (0.70 to 0.85) |
| yandex-200-cosine | vecindex-BL / hnswlib | 1.02 (0.97 to 1.07) | 0.80 (0.70 to 0.85) |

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
| sift-128-euclidean | S4-sift | 16 | 10 | none | 25077 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 20 | none | 15819 | 0, 2 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 40 | none | 10143 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 80 | none | 5828 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 120 | none | 4112 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 10 | none | 18341 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 20 | none | 11377 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 40 | none | 6917 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 80 | none | 3944 | 0, 3 | not counted |  |
| yandex-200-cosine | S4-yandex | 16 | 10 | 21083 | 21795 | 4, 3 | 1.034 | no |
| yandex-200-cosine | S4-yandex | 16 | 20 | 12394 | 12972 | 3, 3 | 1.047 | no |
| yandex-200-cosine | S4-yandex | 16 | 40 | 8041 | 8079 | 4, 3 | 1.005 | no |
| yandex-200-cosine | S4-yandex | 16 | 80 | 4600 | 4795 | 5, 3 | 1.042 | no |
| yandex-200-cosine | S4-yandex | 16 | 120 | 3611 | 3636 | 3, 3 | 1.007 | no |
| yandex-200-cosine | S4-yandex | 16 | 200 | 2308 | 2336 | 3, 3 | 1.012 | no |
| yandex-200-cosine | S4-yandex | 16 | 400 | 1296 | 1253 | 4, 4 | 0.966 | no |
| yandex-200-cosine | S4-yandex | 16 | 600 | 932 | 922 | 3, 3 | 0.989 | no |
| yandex-200-cosine | S4-yandex | 32 | 10 | 14443 | 15054 | 3, 3 | 1.042 | no |
| yandex-200-cosine | S4-yandex | 32 | 20 | 9173 | 9599 | 3, 3 | 1.046 | yes |
| yandex-200-cosine | S4-yandex | 32 | 40 | 5808 | 5801 | 4, 3 | 0.999 | no |
| yandex-200-cosine | S4-yandex | 32 | 80 | 3529 | 3438 | 3, 5 | 0.974 | no |
| yandex-200-cosine | S4-yandex | 32 | 120 | 2546 | 2669 | 4, 3 | 1.049 | no |
| yandex-200-cosine | S4-yandex | 32 | 200 | 1703 | 1632 | 3, 3 | 0.958 | no |
| yandex-200-cosine | S4-yandex | 32 | 400 | 940 | 919 | 3, 3 | 0.977 | no |
