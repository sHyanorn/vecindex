# What Cosine costs, and what it leaves alone (D035)

The speed of a search by inner product and by L2 before and after the commit that added `Cosine`, 01cec70 and 506becb, on the same graph; and by `Cosine` over rows of any length against `InnerProduct` over the same rows scaled to unit length, on the graph of the latter.

Machine: a cloud machine with 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.10GHz", 16.7 GB, Linux 6.18.44-fc-v4990, go1.27.5, one search at a time on one vCPU, with nothing else running: the load average was 1.0 to 1.1, the run itself.

Data: 100,000 rows of 384 values and 1,000 queries, 32 normal factors through a random matrix with noise, each of a length of its own, log-uniform over a factor of 7.4. M 16, efConstruction 200, seed 1; k 10 at ef 124, a recall@10 of 0.9544. Each round is 10 passes over the queries, in which the two take turns every 50 queries; each has its own copy of the rows and of the graph.

| Search | Against | QPS ratio, median of 5 rounds | Lowest and highest |
|---|---|---|---|
| inner product, after | before | 0.9987 | 0.9947, 1.0036 |
| L2, after | before | 1.0047 | 1.0005, 1.0102 |
| `Cosine` | inner product, after | 0.9578 | 0.9540, 0.9632 |

Every hit of the first two equals the one before to the bit. `Cosine` rounds its scores once more than inner product over rows that were rounded when they were scaled, so its scores differ in the last bits.

`View` of the graph over the rows in memory took 21 to 25 ms by inner product and 49 to 53 ms by `Cosine`, which computes the rows' lengths, and `Cosine` kept 401,352 bytes of heap, 4 a row.

`runs.txt` is the output of the command below, on 2026-12-22 from 10:01 to 10:09 UTC:

```bash
bench-results/ann/cosine/run.sh 01cec70 506becb
```
