| Machine | CPU | Rows | Recall | vecindex | go | hnswlib | faiss | usearch | vecindex over go | over hnswlib | over the best |
|---|---|---|---|---|---|---|---|---|---|---|---|
| linux-1 | Neoverse-N2 | 1,000,000 | 0.95 | 2536 |  | 3433 | 7270 | 1977 |  | 0.75 (0.69 to 0.83) | faiss, 0.35 (0.32 to 0.38) |
| linux-1 | Neoverse-N2 | 1,000,000 | 0.99 | 1239 |  | 1679 | 3332 | 947 |  | 0.75 (0.67 to 0.80) | faiss, 0.39 (0.35 to 0.41) |
| linux-2 | Neoverse-N2 | 1,000,000 | 0.95 | 2462 |  | 3266 | 7025 | 1939 |  | 0.76 (0.75 to 0.77) | faiss, 0.35 (0.34 to 0.36) |
| linux-2 | Neoverse-N2 | 1,000,000 | 0.99 | 1202 |  | 1598 | 3185 | 911 |  | 0.75 (0.70 to 0.81) | faiss, 0.38 (0.37 to 0.38) |
| linux-3 | Neoverse-N2 | 1,000,000 | 0.95 | 2590 |  | 3492 | 7640 | 2000 |  | 0.74 (0.67 to 0.78) | faiss, 0.35 (0.32 to 0.38) |
| linux-3 | Neoverse-N2 | 1,000,000 | 0.99 | 1280 |  | 1692 | 3365 | 1049 |  | 0.74 (0.68 to 0.83) | faiss, 0.37 (0.35 to 0.43) |

| Machine | vecindex | go | hnswlib | faiss | usearch |
|---|---|---|---|---|---|
| linux-1 | 946 s |  | 803 s | 456 s | 1184 s |
| linux-2 | 1152 s |  | 892 s | 551 s | 1319 s |
| linux-3 | 919 s |  | 785 s | 456 s | 1148 s |
