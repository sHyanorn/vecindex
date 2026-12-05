#### glove-100-angular

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| hnswlib | batch | 16 | 40 | 0.9100 | 6100 | 6100 to 6100 | 163.9 | 491.8 | 1 |
| hnswlib | batch | 16 | 120 | 0.9600 | 3200 | 3200 to 3200 | 312.5 | 937.5 | 1 |
| hnswlib | single | 16 | 40 | 0.9100 | 6000 | 5900 to 6100 | 166.7 | 500.0 | 3 |
| hnswlib | single | 16 | 120 | 0.9600 | 3000 | 2900 to 3100 | 333.3 | 1000.0 | 3 |
| vecindex | single | 16 | 10 | 0.8000 | 9000 | 8900 to 9100 | 111.1 | 333.3 | 3 |
| vecindex | single | 16 | 40 | 0.9000 | 5000 | 4800 to 5200 | 200.0 | 600.0 | 3 |
| vecindex | single | 32 | 40 | 0.9500 | 4000 | 3900 to 4100 | 250.0 | 750.0 | 3 |
| vecindex | single | 32 | 80 | 0.9700 | 4500 | 4400 to 4600 | 222.2 | 666.7 | 3 |

#### QPS at recall

| Dataset | Implementation | QPS at 0.90 | QPS at 0.95 |
|---|---|---|---|
| glove-100-angular | hnswlib | 6000 (single, M 16, ef 40) | 3200 (batch, M 16, ef 120) |
| glove-100-angular | vecindex | 5000 (single, M 16, ef 40) | 4500 (single, M 32, ef 80) |
| glove-100-angular | vecindex / hnswlib | 0.83 (0.79 to 0.88) | 1.41 (1.38 to 1.44) |
