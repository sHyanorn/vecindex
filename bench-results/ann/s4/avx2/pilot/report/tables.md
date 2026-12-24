#### pilot

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| vecindex | single | 16 | 40 | 0.1433 | 8128 | 7854 to 8417 | 119.2 | 196.4 | 5 |
| vecindex | single | 16 | 200 | 0.4517 | 1941 | 1874 to 1955 | 501.5 | 730.9 | 6 |

#### QPS at recall

| Dataset | Implementation | QPS at 0.90 | QPS at 0.95 |
|---|---|---|---|
| pilot | vecindex | not reached | not reached |
| pilot | vecindex / hnswlib | not reached | not reached |
