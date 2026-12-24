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
