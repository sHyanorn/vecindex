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
| sift-128-euclidean | S4-sift | 16 | 10 | none | 25077 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 20 | none | 15819 | 0, 2 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 40 | none | 10143 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 80 | none | 5828 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 120 | none | 4112 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 10 | none | 18341 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 20 | none | 11377 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 40 | none | 6917 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 80 | none | 3944 | 0, 3 | not counted |  |
