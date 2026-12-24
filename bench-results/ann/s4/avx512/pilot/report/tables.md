#### pilot

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| vecindex | single | 16 | 40 | 0.1433 | 11553 | 11391 to 11692 | 84.6 | 122.3 | 6 |
| vecindex | single | 16 | 200 | 0.4517 | 2734 | 2713 to 2775 | 361.4 | 430.6 | 6 |

#### QPS at recall

| Dataset | Implementation | QPS at 0.90 | QPS at 0.95 |
|---|---|---|---|
| pilot | vecindex | not reached | not reached |
| pilot | vecindex / hnswlib | not reached | not reached |
