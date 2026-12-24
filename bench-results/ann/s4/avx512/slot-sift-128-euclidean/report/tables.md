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
| sift-128-euclidean | S4-sift | 16 | 10 | none | 37115 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 20 | none | 24855 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 40 | none | 14702 | 0, 4 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 80 | none | 8129 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 120 | none | 6022 | 0, 4 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 10 | none | 26977 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 20 | none | 18087 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 40 | none | 10622 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 80 | none | 5909 | 0, 3 | not counted |  |
