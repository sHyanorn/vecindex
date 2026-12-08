#### d1

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| hnswlib | single | 16 | 40 | 0.9200 | 700 | 690 to 710 | 1428.6 | 4285.7 | 3 |
| vecindex-B0 | single | 16 | 10 | 0.9050 | 1000 | 990 to 1010 | 1000.0 | 3000.0 | 3 |
| vecindex-B0 | single | 16 | 20 | 0.9100 | 800 | 790 to 810 | 1250.0 | 3750.0 | 3 |
| vecindex-B0 | single | 16 | 40 | 0.9200 | 600 | 600 to 600 | 1666.7 | 5000.0 | 1 |
| vecindex-B0 | single | 16 | 80 | 0.9400 | 400 | 395 to 405 | 2500.0 | 7500.0 | 3 |
| vecindex-B1 | single | 16 | 10 | 0.9050 | 1100 | 1090 to 1110 | 909.1 | 2727.3 | 3 |
| vecindex-B1 | single | 16 | 20 | 0.9100 | 840 | 830 to 850 | 1190.5 | 3571.4 | 3 |
| vecindex-B1 | single | 16 | 40 | 0.9200 | 630 | 620 to 640 | 1587.3 | 4761.9 | 3 |
| vecindex-B1 | single | 16 | 80 | 0.9400 | 420 | 415 to 425 | 2381.0 | 7142.9 | 3 |
| vecindex-B2 | single | 16 | 10 | 0.9050 | 1120 | 1100 to 1130 | 892.9 | 2678.6 | 3 |
| vecindex-B2 | single | 16 | 20 | 0.9100 | 850 | 850 to 860 | 1176.5 | 3529.4 | 3 |
| vecindex-B2 | single | 16 | 40 | 0.9200 | 650 | 645 to 655 | 1538.5 | 4615.4 | 3 |
| vecindex-B2 | single | 16 | 80 | 0.9400 | 410 | 405 to 415 | 2439.0 | 7317.1 | 3 |

#### d2

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| hnswlib | single | 16 | 10 | 0.9050 | 600 | 590 to 610 | 1666.7 | 5000.0 | 3 |
| vecindex-B0 | single | 16 | 10 | 0.9050 | 500 | 495 to 505 | 2000.0 | 6000.0 | 3 |
| vecindex-B0 | single | 16 | 20 | 0.9100 | 300 | 297 to 303 | 3333.3 | 10000.0 | 3 |
| vecindex-B1 | single | 16 | 10 | 0.9050 | 540 | 535 to 545 | 1851.9 | 5555.6 | 3 |
| vecindex-B1 | single | 16 | 20 | 0.9100 | 306 | 303 to 309 | 3268.0 | 9803.9 | 3 |
| vecindex-B2 | single | 16 | 10 | 0.9050 | 545 | 540 to 550 | 1834.9 | 5504.6 | 3 |
| vecindex-B2 | single | 16 | 20 | 0.9100 | 310 | 308 to 312 | 3225.8 | 9677.4 | 3 |

#### QPS at recall

| Dataset | Implementation | QPS at 0.90 | QPS at 0.95 |
|---|---|---|---|
| d1 | hnswlib | 700 (single, M 16, ef 40) | not reached |
| d1 | vecindex-B0 | 1000 (single, M 16, ef 10) | not reached |
| d1 | vecindex-B1 | 1100 (single, M 16, ef 10) | not reached |
| d1 | vecindex-B2 | 1120 (single, M 16, ef 10) | not reached |
| d1 | vecindex-B0 / hnswlib | 1.43 (1.39 to 1.46) | not reached |
| d1 | vecindex-B1 / hnswlib | 1.57 (1.54 to 1.61) | not reached |
| d1 | vecindex-B2 / hnswlib | 1.60 (1.55 to 1.64) | not reached |
| d2 | hnswlib | 600 (single, M 16, ef 10) | not reached |
| d2 | vecindex-B0 | 500 (single, M 16, ef 10) | not reached |
| d2 | vecindex-B1 | 540 (single, M 16, ef 10) | not reached |
| d2 | vecindex-B2 | 545 (single, M 16, ef 10) | not reached |
| d2 | vecindex-B0 / hnswlib | 0.83 (0.81 to 0.86) | not reached |
| d2 | vecindex-B1 / hnswlib | 0.90 (0.88 to 0.92) | not reached |
| d2 | vecindex-B2 / hnswlib | 0.91 (0.89 to 0.93) | not reached |

#### Builds

| Build | vecindex commit | bench/ commit | SHA-256 of its annbench |
|---|---|---|---|
| B0 | a000000000000000000000000000000000000000 | f000000000000000000000000000000000000000 | sha-of-b0 |
| B1 | b111111111111111111111111111111111111111 | f000000000000000000000000000000000000000 | sha-of-b1 |
| B2 | c222222222222222222222222222222222222222 | f000000000000000000000000000000000000000 | sha-of-b2 |

#### C1: B1 against B0

| Dataset | Slot | M | ef | B0 QPS | B1 QPS | Valid passes | r | Separated |
|---|---|---|---|---|---|---|---|---|
| d1 | S3-A | 16 | 10 | 1000 | 1100 | 3, 3 | 1.100 | yes |
| d1 | S3-A | 16 | 20 | 800 | 840 | 3, 3 | 1.050 | yes |
| d1 | S3-A | 16 | 40 | 600 | 630 | 1, 3 | not counted |  |
| d1 | S3-A | 16 | 80 | 400 | 420 | 3, 3 | 1.050 | yes |
| d2 | S3-B | 16 | 10 | 500 | 540 | 3, 3 | 1.080 | yes |
| d2 | S3-B | 16 | 20 | 300 | 306 | 3, 3 | 1.020 | no |

C1, B1 against B0: 5 of 6 points counted; median r 1.050 (at least 1.03: yes); 4 of 5 separated (at least two thirds: yes); median r per dataset d1 1.050, d2 1.050 (each at least 1.00: yes); under half of their points counted: none. Outcome: accepted.

#### C2: B2 against B1

| Dataset | Slot | M | ef | B1 QPS | B2 QPS | Valid passes | r | Separated |
|---|---|---|---|---|---|---|---|---|
| d1 | S3-A | 16 | 10 | 1100 | 1120 | 3, 3 | 1.018 | no |
| d1 | S3-A | 16 | 20 | 840 | 850 | 3, 3 | 1.012 | no |
| d1 | S3-A | 16 | 40 | 630 | 650 | 3, 3 | 1.032 | yes |
| d1 | S3-A | 16 | 80 | 420 | 410 | 3, 3 | 0.976 | no |
| d2 | S3-B | 16 | 10 | 540 | 545 | 3, 3 | 1.009 | no |
| d2 | S3-B | 16 | 20 | 306 | 310 | 3, 3 | 1.013 | no |

C2, B2 against B1: 6 of 6 points counted; median r 1.012 (at least 1.03: no); 1 of 6 separated (at least two thirds: no); median r per dataset d1 1.015, d2 1.011 (each at least 1.00: yes); under half of their points counted: none. Outcome: rejected.
