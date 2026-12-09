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

#### nytimes-256-angular

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| hnswlib | batch | 16 | 10 | 0.6221 | 24839 | 24839 to 24839 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 20 | 0.7513 | 15033 | 15033 to 15033 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 40 | 0.8389 | 9025 | 9025 to 9025 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 80 | 0.8898 | 5396 | 5396 to 5396 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 120 | 0.9123 | 3797 | 3797 to 3797 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 200 | 0.9312 | 2409 | 2409 to 2409 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 600 | 0.9656 | 862 | 862 to 862 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 800 | 0.9731 | 638 | 638 to 638 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 10 | 0.7704 | 14013 | 14013 to 14013 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 20 | 0.8508 | 8814 | 8814 to 8814 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 40 | 0.8987 | 5297 | 5297 to 5297 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 80 | 0.9300 | 3018 | 3018 to 3018 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 120 | 0.9443 | 2132 | 2132 to 2132 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 200 | 0.9614 | 1294 | 1294 to 1294 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 400 | 0.9791 | 684 | 684 to 684 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 600 | 0.9873 | 460 | 460 to 460 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 800 | 0.9916 | 348 | 348 to 348 | 0.0 | 0.0 | 1 |
| hnswlib | single | 16 | 10 | 0.6221 | 22922 | 22827 to 23724 | 40.5 | 85.1 | 3 |
| hnswlib | single | 16 | 20 | 0.7513 | 14529 | 14466 to 14728 | 63.9 | 128.9 | 3 |
| hnswlib | single | 16 | 40 | 0.8389 | 8883 | 8837 to 8992 | 106.0 | 203.8 | 3 |
| hnswlib | single | 16 | 80 | 0.8898 | 5220 | 5139 to 5329 | 186.0 | 326.7 | 3 |
| hnswlib | single | 16 | 120 | 0.9123 | 3751 | 3717 to 3766 | 261.4 | 432.7 | 3 |
| hnswlib | single | 16 | 200 | 0.9312 | 2424 | 2377 to 2453 | 413.5 | 614.1 | 3 |
| hnswlib | single | 16 | 400 | 0.9540 | 1260 | 1254 to 1267 | 811.2 | 1167.8 | 3 |
| hnswlib | single | 16 | 600 | 0.9656 | 842 | 832 to 866 | 1222.7 | 1732.7 | 3 |
| hnswlib | single | 16 | 800 | 0.9731 | 636 | 632 to 639 | 1624.2 | 2364.1 | 3 |
| hnswlib | single | 32 | 10 | 0.7704 | 13389 | 13227 to 13435 | 69.9 | 143.1 | 3 |
| hnswlib | single | 32 | 20 | 0.8508 | 8515 | 8322 to 8601 | 110.3 | 221.5 | 3 |
| hnswlib | single | 32 | 40 | 0.8987 | 5172 | 5086 to 5265 | 186.4 | 341.3 | 3 |
| hnswlib | single | 32 | 80 | 0.9300 | 2939 | 2884 to 2954 | 339.4 | 528.5 | 3 |
| hnswlib | single | 32 | 120 | 0.9443 | 2075 | 2065 to 2113 | 487.0 | 725.6 | 3 |
| hnswlib | single | 32 | 200 | 0.9614 | 1288 | 1280 to 1311 | 796.8 | 1149.3 | 3 |
| hnswlib | single | 32 | 400 | 0.9791 | 679 | 664 to 680 | 1546.7 | 2302.3 | 3 |
| hnswlib | single | 32 | 600 | 0.9873 | 453 | 446 to 458 | 2319.3 | 3126.6 | 3 |
| hnswlib | single | 32 | 800 | 0.9916 | 343 | 341 to 349 | 3059.6 | 4158.5 | 3 |
| vecindex-B0 | single | 16 | 10 | 0.6272 | 21516 | 21369 to 21558 | 42.9 | 95.9 | 3 |
| vecindex-B0 | single | 16 | 20 | 0.7514 | 12690 | 12637 to 13110 | 73.3 | 149.8 | 3 |
| vecindex-B0 | single | 16 | 40 | 0.8380 | 7439 | 7411 to 7484 | 127.2 | 250.7 | 3 |
| vecindex-B0 | single | 16 | 80 | 0.8899 | 4288 | 4215 to 4304 | 226.1 | 401.4 | 3 |
| vecindex-B0 | single | 16 | 120 | 0.9099 | 3034 | 3025 to 3109 | 324.6 | 527.4 | 3 |
| vecindex-B0 | single | 16 | 200 | 0.9295 | 1939 | 1929 to 1957 | 515.8 | 792.5 | 3 |
| vecindex-B0 | single | 16 | 400 | 0.9521 | 1009 | 996 to 1017 | 1012.2 | 1460.1 | 3 |
| vecindex-B0 | single | 16 | 600 | 0.9635 | 692 | 689 to 693 | 1501.0 | 2017.2 | 3 |
| vecindex-B0 | single | 16 | 800 | 0.9714 | 520 | 516 to 523 | 2002.8 | 2605.9 | 3 |
| vecindex-B0 | single | 32 | 10 | 0.7653 | 12726 | 12571 to 12824 | 73.0 | 156.0 | 3 |
| vecindex-B0 | single | 32 | 20 | 0.8478 | 7805 | 7770 to 7861 | 120.5 | 250.2 | 3 |
| vecindex-B0 | single | 32 | 40 | 0.8967 | 4552 | 4542 to 4581 | 212.1 | 394.4 | 3 |
| vecindex-B0 | single | 32 | 80 | 0.9295 | 2591 | 2549 to 2600 | 385.7 | 617.1 | 3 |
| vecindex-B0 | single | 32 | 120 | 0.9440 | 1780 | 1764 to 1815 | 566.7 | 882.2 | 3 |
| vecindex-B0 | single | 32 | 200 | 0.9608 | 1124 | 1115 to 1132 | 913.9 | 1307.8 | 3 |
| vecindex-B0 | single | 32 | 400 | 0.9783 | 580 | 577 to 595 | 1795.6 | 2488.1 | 3 |
| vecindex-B0 | single | 32 | 600 | 0.9867 | 395 | 393 to 400 | 2642.7 | 3633.9 | 3 |
| vecindex-B0 | single | 32 | 800 | 0.9912 | 303 | 300 to 304 | 3455.7 | 4644.5 | 3 |
| vecindex-B1 | single | 16 | 10 | 0.6272 | 24319 | 24067 to 24521 | 37.8 | 87.0 | 3 |
| vecindex-B1 | single | 16 | 20 | 0.7514 | 14624 | 14613 to 14660 | 63.5 | 135.4 | 3 |
| vecindex-B1 | single | 16 | 40 | 0.8380 | 8667 | 8635 to 8674 | 108.2 | 220.9 | 3 |
| vecindex-B1 | single | 16 | 80 | 0.8899 | 4990 | 4931 to 5030 | 192.5 | 351.4 | 3 |
| vecindex-B1 | single | 16 | 120 | 0.9099 | 3545 | 3519 to 3546 | 276.6 | 474.1 | 3 |
| vecindex-B1 | single | 16 | 200 | 0.9295 | 2286 | 2283 to 2289 | 438.0 | 663.5 | 3 |
| vecindex-B1 | single | 16 | 400 | 0.9521 | 1191 | 1186 to 1197 | 859.4 | 1240.9 | 3 |
| vecindex-B1 | single | 16 | 600 | 0.9635 | 810 | 802 to 818 | 1277.0 | 1718.8 | 2 |
| vecindex-B1 | single | 16 | 800 | 0.9714 | 608 | 608 to 615 | 1701.4 | 2391.5 | 3 |
| vecindex-B1 | single | 32 | 10 | 0.7653 | 14749 | 14708 to 14793 | 62.7 | 137.6 | 3 |
| vecindex-B1 | single | 32 | 20 | 0.8478 | 9044 | 9014 to 9082 | 103.5 | 216.5 | 3 |
| vecindex-B1 | single | 32 | 40 | 0.8967 | 5363 | 5331 to 5386 | 179.3 | 336.2 | 3 |
| vecindex-B1 | single | 32 | 80 | 0.9295 | 3027 | 3014 to 3032 | 328.2 | 534.8 | 3 |
| vecindex-B1 | single | 32 | 120 | 0.9440 | 2114 | 2098 to 2121 | 475.1 | 737.5 | 3 |
| vecindex-B1 | single | 32 | 200 | 0.9608 | 1340 | 1332 to 1346 | 765.1 | 1053.5 | 3 |
| vecindex-B1 | single | 32 | 400 | 0.9783 | 695 | 691 to 695 | 1497.5 | 2086.4 | 3 |
| vecindex-B1 | single | 32 | 600 | 0.9867 | 473 | 471 to 476 | 2216.4 | 3015.7 | 3 |
| vecindex-B1 | single | 32 | 800 | 0.9912 | 359 | 358 to 361 | 2913.2 | 3877.6 | 3 |
| vecindex-B2 | single | 16 | 10 | 0.6272 | 25419 | 25418 to 25594 | 36.2 | 82.6 | 3 |
| vecindex-B2 | single | 16 | 20 | 0.7514 | 15503 | 15447 to 15610 | 59.8 | 129.3 | 3 |
| vecindex-B2 | single | 16 | 40 | 0.8380 | 9407 | 9333 to 9444 | 99.7 | 204.8 | 3 |
| vecindex-B2 | single | 16 | 80 | 0.8899 | 5449 | 5423 to 5483 | 175.8 | 334.2 | 3 |
| vecindex-B2 | single | 16 | 120 | 0.9099 | 3934 | 3914 to 3952 | 248.5 | 430.2 | 3 |
| vecindex-B2 | single | 16 | 200 | 0.9295 | 2543 | 2534 to 2558 | 394.4 | 611.7 | 3 |
| vecindex-B2 | single | 16 | 400 | 0.9521 | 1328 | 1317 to 1337 | 769.6 | 1081.7 | 3 |
| vecindex-B2 | single | 16 | 600 | 0.9635 | 905 | 885 to 907 | 1143.2 | 1658.2 | 3 |
| vecindex-B2 | single | 16 | 800 | 0.9714 | 683 | 678 to 688 | 1524.5 | 2052.0 | 3 |
| vecindex-B2 | single | 32 | 10 | 0.7653 | 15132 | 15091 to 15164 | 61.1 | 135.2 | 3 |
| vecindex-B2 | single | 32 | 20 | 0.8478 | 9431 | 9423 to 9436 | 99.3 | 210.7 | 3 |
| vecindex-B2 | single | 32 | 40 | 0.8967 | 5648 | 5620 to 5657 | 170.2 | 324.1 | 3 |
| vecindex-B2 | single | 32 | 80 | 0.9295 | 3202 | 3198 to 3241 | 309.9 | 514.6 | 3 |
| vecindex-B2 | single | 32 | 120 | 0.9440 | 2277 | 2262 to 2288 | 443.8 | 683.3 | 3 |
| vecindex-B2 | single | 32 | 200 | 0.9608 | 1435 | 1409 to 1453 | 716.7 | 1033.5 | 3 |
| vecindex-B2 | single | 32 | 400 | 0.9783 | 755 | 750 to 756 | 1386.9 | 1955.1 | 3 |
| vecindex-B2 | single | 32 | 600 | 0.9867 | 513 | 509 to 515 | 2051.5 | 2791.3 | 3 |
| vecindex-B2 | single | 32 | 800 | 0.9912 | 391 | 390 to 391 | 2702.6 | 3637.9 | 3 |

#### yandex-200-cosine

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| hnswlib | batch | 16 | 10 | 0.5804 | 23829 | 23829 to 23829 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 20 | 0.7268 | 16029 | 16029 to 16029 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 40 | 0.8450 | 9859 | 9859 to 9859 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 80 | 0.9194 | 6026 | 6026 to 6026 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 120 | 0.9424 | 4301 | 4301 to 4301 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 200 | 0.9691 | 2821 | 2821 to 2821 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 400 | 0.9865 | 1547 | 1547 to 1547 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 600 | 0.9928 | 1063 | 1063 to 1063 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 10 | 0.6736 | 16029 | 16029 to 16029 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 20 | 0.8017 | 10944 | 10944 to 10944 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 40 | 0.8932 | 6971 | 6971 to 6971 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 80 | 0.9517 | 4137 | 4137 to 4137 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 120 | 0.9712 | 2755 | 2755 to 2755 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 400 | 0.9945 | 1031 | 1031 to 1031 | 0.0 | 0.0 | 1 |
| hnswlib | single | 16 | 10 | 0.5804 | 23408 | 23255 to 23409 | 40.1 | 81.2 | 3 |
| hnswlib | single | 16 | 20 | 0.7268 | 15362 | 15333 to 15762 | 60.6 | 120.0 | 3 |
| hnswlib | single | 16 | 40 | 0.8450 | 9722 | 9499 to 9785 | 97.9 | 184.4 | 3 |
| hnswlib | single | 16 | 80 | 0.9194 | 5864 | 5711 to 5982 | 165.2 | 295.2 | 3 |
| hnswlib | single | 16 | 120 | 0.9424 | 4199 | 4086 to 4309 | 232.2 | 405.0 | 3 |
| hnswlib | single | 16 | 200 | 0.9691 | 2743 | 2719 to 2787 | 357.8 | 603.7 | 3 |
| hnswlib | single | 16 | 400 | 0.9865 | 1476 | 1471 to 1524 | 668.3 | 1112.8 | 3 |
| hnswlib | single | 16 | 600 | 0.9928 | 1062 | 1055 to 1068 | 939.8 | 1338.7 | 3 |
| hnswlib | single | 32 | 10 | 0.6736 | 15940 | 15914 to 16212 | 59.0 | 123.3 | 3 |
| hnswlib | single | 32 | 20 | 0.8017 | 10630 | 10381 to 10881 | 90.4 | 167.0 | 3 |
| hnswlib | single | 32 | 40 | 0.8932 | 6618 | 6604 to 6640 | 146.7 | 268.4 | 3 |
| hnswlib | single | 32 | 80 | 0.9517 | 3987 | 3956 to 4050 | 245.0 | 427.3 | 3 |
| hnswlib | single | 32 | 120 | 0.9712 | 2834 | 2754 to 2912 | 346.1 | 579.3 | 4 |
| hnswlib | single | 32 | 200 | 0.9860 | 1851 | 1831 to 1875 | 529.0 | 871.9 | 3 |
| hnswlib | single | 32 | 400 | 0.9945 | 1038 | 1026 to 1040 | 954.4 | 1540.1 | 3 |
| vecindex-B0 | single | 16 | 10 | 0.5748 | 22896 | 22371 to 22935 | 40.4 | 88.5 | 3 |
| vecindex-B0 | single | 16 | 20 | 0.7185 | 14339 | 14307 to 14548 | 65.1 | 133.4 | 3 |
| vecindex-B0 | single | 16 | 40 | 0.8384 | 8703 | 8538 to 8794 | 109.0 | 209.7 | 3 |
| vecindex-B0 | single | 16 | 80 | 0.9205 | 4968 | 4907 to 5026 | 194.3 | 360.9 | 3 |
| vecindex-B0 | single | 16 | 120 | 0.9447 | 3532 | 3397 to 3583 | 275.2 | 481.9 | 3 |
| vecindex-B0 | single | 16 | 200 | 0.9688 | 2318 | 2274 to 2320 | 424.5 | 706.1 | 3 |
| vecindex-B0 | single | 16 | 400 | 0.9888 | 1258 | 1221 to 1272 | 782.9 | 1310.4 | 3 |
| vecindex-B0 | single | 16 | 600 | 0.9942 | 888 | 851 to 889 | 1115.9 | 1742.9 | 3 |
| vecindex-B0 | single | 32 | 10 | 0.6589 | 16388 | 15720 to 16411 | 57.2 | 126.8 | 3 |
| vecindex-B0 | single | 32 | 20 | 0.7956 | 10379 | 10364 to 10462 | 91.7 | 179.6 | 3 |
| vecindex-B0 | single | 32 | 40 | 0.8906 | 6354 | 6263 to 6360 | 153.0 | 276.5 | 3 |
| vecindex-B0 | single | 32 | 80 | 0.9483 | 3652 | 3587 to 3653 | 268.3 | 466.1 | 3 |
| vecindex-B0 | single | 32 | 120 | 0.9663 | 2587 | 2545 to 2589 | 379.7 | 616.5 | 3 |
| vecindex-B0 | single | 32 | 200 | 0.9831 | 1685 | 1676 to 1695 | 584.0 | 1018.9 | 3 |
| vecindex-B0 | single | 32 | 400 | 0.9934 | 914 | 907 to 921 | 1080.2 | 1724.6 | 3 |
| vecindex-B1 | single | 16 | 10 | 0.5748 | 24126 | 23974 to 24203 | 38.1 | 85.2 | 3 |
| vecindex-B1 | single | 16 | 20 | 0.7185 | 15237 | 15088 to 15381 | 60.9 | 125.9 | 3 |
| vecindex-B1 | single | 16 | 40 | 0.8384 | 9325 | 9215 to 9398 | 101.2 | 205.9 | 3 |
| vecindex-B1 | single | 16 | 80 | 0.9205 | 5454 | 5359 to 5458 | 177.0 | 326.5 | 3 |
| vecindex-B1 | single | 16 | 120 | 0.9447 | 3845 | 3833 to 3910 | 254.0 | 433.4 | 3 |
| vecindex-B1 | single | 16 | 200 | 0.9688 | 2481 | 2462 to 2509 | 395.0 | 660.3 | 3 |
| vecindex-B1 | single | 16 | 400 | 0.9888 | 1372 | 1366 to 1379 | 720.2 | 1202.9 | 3 |
| vecindex-B1 | single | 16 | 600 | 0.9942 | 957 | 947 to 968 | 1040.6 | 1520.1 | 2 |
| vecindex-B1 | single | 32 | 10 | 0.6589 | 17374 | 17271 to 17592 | 53.6 | 122.1 | 3 |
| vecindex-B1 | single | 32 | 20 | 0.7956 | 11249 | 11116 to 11277 | 84.6 | 167.7 | 3 |
| vecindex-B1 | single | 32 | 40 | 0.8906 | 6910 | 6876 to 6948 | 140.4 | 259.4 | 3 |
| vecindex-B1 | single | 32 | 80 | 0.9483 | 3975 | 3941 to 3985 | 248.2 | 426.7 | 3 |
| vecindex-B1 | single | 32 | 120 | 0.9663 | 2830 | 2790 to 2865 | 347.5 | 568.7 | 3 |
| vecindex-B1 | single | 32 | 200 | 0.9831 | 1838 | 1820 to 1858 | 535.7 | 927.4 | 3 |
| vecindex-B1 | single | 32 | 400 | 0.9934 | 998 | 995 to 1012 | 994.3 | 1494.0 | 3 |
| vecindex-B2 | single | 16 | 10 | 0.5748 | 24896 | 24857 to 25112 | 37.0 | 83.5 | 3 |
| vecindex-B2 | single | 16 | 20 | 0.7185 | 16191 | 15963 to 16385 | 57.9 | 119.4 | 3 |
| vecindex-B2 | single | 16 | 40 | 0.8384 | 10253 | 10125 to 10274 | 92.2 | 184.9 | 3 |
| vecindex-B2 | single | 16 | 80 | 0.9205 | 6059 | 5955 to 6070 | 159.3 | 306.1 | 3 |
| vecindex-B2 | single | 16 | 120 | 0.9447 | 4427 | 4394 to 4461 | 221.2 | 384.7 | 3 |
| vecindex-B2 | single | 16 | 200 | 0.9688 | 2900 | 2891 to 2910 | 337.6 | 591.3 | 3 |
| vecindex-B2 | single | 16 | 400 | 0.9888 | 1623 | 1605 to 1640 | 608.8 | 960.4 | 2 |
| vecindex-B2 | single | 16 | 600 | 0.9942 | 1154 | 1148 to 1157 | 862.6 | 1266.7 | 3 |
| vecindex-B2 | single | 32 | 10 | 0.6589 | 17949 | 17782 to 18195 | 51.9 | 119.0 | 3 |
| vecindex-B2 | single | 32 | 20 | 0.7956 | 11782 | 11548 to 11850 | 81.1 | 160.1 | 3 |
| vecindex-B2 | single | 32 | 40 | 0.8906 | 7308 | 7257 to 7337 | 132.3 | 249.1 | 3 |
| vecindex-B2 | single | 32 | 80 | 0.9483 | 4319 | 4308 to 4346 | 226.6 | 400.7 | 3 |
| vecindex-B2 | single | 32 | 120 | 0.9663 | 3148 | 3100 to 3173 | 313.6 | 518.0 | 3 |
| vecindex-B2 | single | 32 | 200 | 0.9831 | 2071 | 2040 to 2103 | 472.6 | 850.0 | 3 |
| vecindex-B2 | single | 32 | 400 | 0.9934 | 1164 | 1159 to 1181 | 847.6 | 1374.8 | 3 |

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
| nytimes-256-angular | hnswlib | 3751 (single, M 16, ef 120) | 1288 (single, M 32, ef 200) |
| nytimes-256-angular | vecindex-B0 | 3034 (single, M 16, ef 120) | 1124 (single, M 32, ef 200) |
| nytimes-256-angular | vecindex-B1 | 3545 (single, M 16, ef 120) | 1340 (single, M 32, ef 200) |
| nytimes-256-angular | vecindex-B2 | 3934 (single, M 16, ef 120) | 1435 (single, M 32, ef 200) |
| nytimes-256-angular | vecindex-B0 / hnswlib | 0.81 (0.80 to 0.84) | 0.87 (0.85 to 0.88) |
| nytimes-256-angular | vecindex-B1 / hnswlib | 0.95 (0.93 to 0.95) | 1.04 (1.02 to 1.05) |
| nytimes-256-angular | vecindex-B2 / hnswlib | 1.05 (1.04 to 1.06) | 1.11 (1.07 to 1.14) |
| yandex-200-cosine | hnswlib | 5864 (single, M 16, ef 80) | 4137 (batch, M 32, ef 80) |
| yandex-200-cosine | vecindex-B0 | 4968 (single, M 16, ef 80) | 2587 (single, M 32, ef 120) |
| yandex-200-cosine | vecindex-B1 | 5454 (single, M 16, ef 80) | 2830 (single, M 32, ef 120) |
| yandex-200-cosine | vecindex-B2 | 6059 (single, M 16, ef 80) | 3148 (single, M 32, ef 120) |
| yandex-200-cosine | vecindex-B0 / hnswlib | 0.85 (0.82 to 0.88) | 0.63 (0.62 to 0.63) |
| yandex-200-cosine | vecindex-B1 / hnswlib | 0.93 (0.90 to 0.96) | 0.68 (0.67 to 0.69) |
| yandex-200-cosine | vecindex-B2 / hnswlib | 1.03 (1.00 to 1.06) | 0.76 (0.75 to 0.77) |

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
| nytimes-256-angular | S3-B | 16 | 10 | 21516 | 24319 | 3, 3 | 1.130 | yes |
| nytimes-256-angular | S3-B | 16 | 20 | 12690 | 14624 | 3, 3 | 1.152 | yes |
| nytimes-256-angular | S3-B | 16 | 40 | 7439 | 8667 | 3, 3 | 1.165 | yes |
| nytimes-256-angular | S3-B | 16 | 80 | 4288 | 4990 | 3, 3 | 1.164 | yes |
| nytimes-256-angular | S3-B | 16 | 120 | 3034 | 3545 | 3, 3 | 1.168 | yes |
| nytimes-256-angular | S3-B | 16 | 200 | 1939 | 2286 | 3, 3 | 1.179 | yes |
| nytimes-256-angular | S3-B | 16 | 400 | 1009 | 1191 | 3, 3 | 1.180 | yes |
| nytimes-256-angular | S3-B | 16 | 600 | 692 | 810 | 3, 2 | 1.171 | yes |
| nytimes-256-angular | S3-B | 16 | 800 | 520 | 608 | 3, 3 | 1.171 | yes |
| nytimes-256-angular | S3-B | 32 | 10 | 12726 | 14749 | 3, 3 | 1.159 | yes |
| nytimes-256-angular | S3-B | 32 | 20 | 7805 | 9044 | 3, 3 | 1.159 | yes |
| nytimes-256-angular | S3-B | 32 | 40 | 4552 | 5363 | 3, 3 | 1.178 | yes |
| nytimes-256-angular | S3-B | 32 | 80 | 2591 | 3027 | 3, 3 | 1.168 | yes |
| nytimes-256-angular | S3-B | 32 | 120 | 1780 | 2114 | 3, 3 | 1.188 | yes |
| nytimes-256-angular | S3-B | 32 | 200 | 1124 | 1340 | 3, 3 | 1.192 | yes |
| nytimes-256-angular | S3-B | 32 | 400 | 580 | 695 | 3, 3 | 1.199 | yes |
| nytimes-256-angular | S3-B | 32 | 600 | 395 | 473 | 3, 3 | 1.196 | yes |
| nytimes-256-angular | S3-B | 32 | 800 | 303 | 359 | 3, 3 | 1.185 | yes |
| yandex-200-cosine | S3-B | 16 | 10 | 22896 | 24126 | 3, 3 | 1.054 | yes |
| yandex-200-cosine | S3-B | 16 | 20 | 14339 | 15237 | 3, 3 | 1.063 | yes |
| yandex-200-cosine | S3-B | 16 | 40 | 8703 | 9325 | 3, 3 | 1.071 | yes |
| yandex-200-cosine | S3-B | 16 | 80 | 4968 | 5454 | 3, 3 | 1.098 | yes |
| yandex-200-cosine | S3-B | 16 | 120 | 3532 | 3845 | 3, 3 | 1.089 | yes |
| yandex-200-cosine | S3-B | 16 | 200 | 2318 | 2481 | 3, 3 | 1.070 | yes |
| yandex-200-cosine | S3-B | 16 | 400 | 1258 | 1372 | 3, 3 | 1.091 | yes |
| yandex-200-cosine | S3-B | 16 | 600 | 888 | 957 | 3, 2 | 1.078 | yes |
| yandex-200-cosine | S3-B | 32 | 10 | 16388 | 17374 | 3, 3 | 1.060 | yes |
| yandex-200-cosine | S3-B | 32 | 20 | 10379 | 11249 | 3, 3 | 1.084 | yes |
| yandex-200-cosine | S3-B | 32 | 40 | 6354 | 6910 | 3, 3 | 1.087 | yes |
| yandex-200-cosine | S3-B | 32 | 80 | 3652 | 3975 | 3, 3 | 1.089 | yes |
| yandex-200-cosine | S3-B | 32 | 120 | 2587 | 2830 | 3, 3 | 1.094 | yes |
| yandex-200-cosine | S3-B | 32 | 200 | 1685 | 1838 | 3, 3 | 1.091 | yes |
| yandex-200-cosine | S3-B | 32 | 400 | 914 | 998 | 3, 3 | 1.093 | yes |

C1, B1 against B0: 51 of 51 points counted; median r 1.155 (at least 1.03: yes); 51 of 51 separated (at least two thirds: yes); median r per dataset glove-100-angular 1.158, nytimes-256-angular 1.171, yandex-200-cosine 1.087 (each at least 1.00: yes); under half of their points counted: none. Outcome: accepted.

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
| nytimes-256-angular | S3-B | 16 | 10 | 24319 | 25419 | 3, 3 | 1.045 | yes |
| nytimes-256-angular | S3-B | 16 | 20 | 14624 | 15503 | 3, 3 | 1.060 | yes |
| nytimes-256-angular | S3-B | 16 | 40 | 8667 | 9407 | 3, 3 | 1.085 | yes |
| nytimes-256-angular | S3-B | 16 | 80 | 4990 | 5449 | 3, 3 | 1.092 | yes |
| nytimes-256-angular | S3-B | 16 | 120 | 3545 | 3934 | 3, 3 | 1.110 | yes |
| nytimes-256-angular | S3-B | 16 | 200 | 2286 | 2543 | 3, 3 | 1.113 | yes |
| nytimes-256-angular | S3-B | 16 | 400 | 1191 | 1328 | 3, 3 | 1.115 | yes |
| nytimes-256-angular | S3-B | 16 | 600 | 810 | 905 | 2, 3 | 1.117 | yes |
| nytimes-256-angular | S3-B | 16 | 800 | 608 | 683 | 3, 3 | 1.124 | yes |
| nytimes-256-angular | S3-B | 32 | 10 | 14749 | 15132 | 3, 3 | 1.026 | yes |
| nytimes-256-angular | S3-B | 32 | 20 | 9044 | 9431 | 3, 3 | 1.043 | yes |
| nytimes-256-angular | S3-B | 32 | 40 | 5363 | 5648 | 3, 3 | 1.053 | yes |
| nytimes-256-angular | S3-B | 32 | 80 | 3027 | 3202 | 3, 3 | 1.058 | yes |
| nytimes-256-angular | S3-B | 32 | 120 | 2114 | 2277 | 3, 3 | 1.077 | yes |
| nytimes-256-angular | S3-B | 32 | 200 | 1340 | 1435 | 3, 3 | 1.071 | yes |
| nytimes-256-angular | S3-B | 32 | 400 | 695 | 755 | 3, 3 | 1.086 | yes |
| nytimes-256-angular | S3-B | 32 | 600 | 473 | 513 | 3, 3 | 1.086 | yes |
| nytimes-256-angular | S3-B | 32 | 800 | 359 | 391 | 3, 3 | 1.087 | yes |
| yandex-200-cosine | S3-B | 16 | 10 | 24126 | 24896 | 3, 3 | 1.032 | yes |
| yandex-200-cosine | S3-B | 16 | 20 | 15237 | 16191 | 3, 3 | 1.063 | yes |
| yandex-200-cosine | S3-B | 16 | 40 | 9325 | 10253 | 3, 3 | 1.100 | yes |
| yandex-200-cosine | S3-B | 16 | 80 | 5454 | 6059 | 3, 3 | 1.111 | yes |
| yandex-200-cosine | S3-B | 16 | 120 | 3845 | 4427 | 3, 3 | 1.151 | yes |
| yandex-200-cosine | S3-B | 16 | 200 | 2481 | 2900 | 3, 3 | 1.169 | yes |
| yandex-200-cosine | S3-B | 16 | 400 | 1372 | 1623 | 3, 2 | 1.182 | yes |
| yandex-200-cosine | S3-B | 16 | 600 | 957 | 1154 | 2, 3 | 1.205 | yes |
| yandex-200-cosine | S3-B | 32 | 10 | 17374 | 17949 | 3, 3 | 1.033 | yes |
| yandex-200-cosine | S3-B | 32 | 20 | 11249 | 11782 | 3, 3 | 1.047 | yes |
| yandex-200-cosine | S3-B | 32 | 40 | 6910 | 7308 | 3, 3 | 1.058 | yes |
| yandex-200-cosine | S3-B | 32 | 80 | 3975 | 4319 | 3, 3 | 1.086 | yes |
| yandex-200-cosine | S3-B | 32 | 120 | 2830 | 3148 | 3, 3 | 1.112 | yes |
| yandex-200-cosine | S3-B | 32 | 200 | 1838 | 2071 | 3, 3 | 1.127 | yes |
| yandex-200-cosine | S3-B | 32 | 400 | 998 | 1164 | 3, 3 | 1.166 | yes |

C2, B2 against B1: 50 of 51 points counted; median r 1.094 (at least 1.03: yes); 49 of 50 separated (at least two thirds: yes); median r per dataset glove-100-angular 1.107, nytimes-256-angular 1.086, yandex-200-cosine 1.111 (each at least 1.00: yes); under half of their points counted: none. Outcome: accepted.
