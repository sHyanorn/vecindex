Memory of a process that has opened an `Index`, and recall@10 with float32 and with bytes:

| Set | float32 | bytes | bytes over float32 | `ef` 80 | `ef` 200 | `ef` 400 |
|---|---|---|---|---|---|---|
| sift-128 | 664 MB | 295 MB | 0.44 | 0.9742 / 0.9661 | 0.9961 / 0.9879 | 0.9994 / 0.9906 |
| laion-clip-512 | 2212 MB | 686 MB | 0.31 | 0.8346 / 0.8048 | 0.9152 / 0.8759 | 0.9480 / 0.9063 |
| ccnews-nomic-768 | 1610 MB | 473 MB | 0.29 | 0.9828 / 0.9758 | 0.9947 / 0.9862 | 0.9980 / 0.9893 |
| landmark-dino-768 | 1625 MB | 477 MB | 0.29 | 0.9804 / 0.9728 | 0.9958 / 0.9869 | 0.9985 / 0.9889 |
| agnews-mxbai-1024 | 2136 MB | 607 MB | 0.28 | 0.9902 / 0.9848 | 0.9974 / 0.9904 | 0.9991 / 0.9923 |
| simplewiki-openai-1536 | 1655 MB | 457 MB | 0.28 | 0.9795 / 0.9789 | 0.9921 / 0.9897 | 0.9950 / 0.9928 |
| simplewiki-openai-3072 | 3262 MB | 863 MB | 0.26 | 0.9792 / 0.9764 | 0.9914 / 0.9885 | 0.9953 / 0.9921 |
| glove-100 | 661 MB | 319 MB | 0.48 | 0.7916 / 0.7846 | 0.8696 / 0.8627 | 0.9148 / 0.9046 |
| nytimes-256 | 350 MB | 131 MB | 0.37 | 0.8763 / 0.8750 | 0.9195 / 0.9157 | 0.9434 / 0.9390 |
| yandex-200 | 961 MB | 372 MB | 0.39 | 0.8822 / 0.8743 | 0.9456 / 0.9300 | 0.9775 / 0.9585 |
| llama-128 | 179 MB | 84 MB | 0.47 | 0.0563 / 0.0556 | 0.0798 / 0.0778 | 0.1051 / 0.0997 |
| yi-128 | 133 MB | 64 MB | 0.48 | 0.1976 / 0.1941 | 0.2713 / 0.2725 | 0.3203 / 0.3191 |
| ada-002-1536 | 736 MB | 210 MB | 0.29 | 0.9931 / 0.9710 | 0.9984 / 0.9751 | 0.9994 / 0.9756 |

What the bytes cost and what more hits give back, as recall@10. First of an exact search by bytes, among the first 3,000 rows of a set and among all. Then of a search of the graph at `ef` 200, with float32, with bytes, and with bytes where 20, 50 or 100 hits were asked for and scored again by float32, as the caller can do with vectors of their own:

| Set | Rows | exact, 3,000 rows | exact, all rows | of 20 | of 50 | graph, float32 | graph, bytes | of 20 | of 50 | of 100 |
|---|---|---|---|---|---|---|---|---|---|---|
| sift-128 | 1,000,000 | 0.9928 | 0.9912 | 1.0000 | 1.0000 | 0.9961 | 0.9879 | 0.9964 | 0.9964 | 0.9964 |
| laion-clip-512 | 1,000,448 | 0.9660 | 0.9477 | 0.9998 | 1.0000 | 0.9152 | 0.8759 | 0.9108 | 0.9110 | 0.9110 |
| ccnews-nomic-768 | 495,328 | 0.9918 | 0.9913 | 1.0000 | 1.0000 | 0.9947 | 0.9862 | 0.9946 | 0.9946 | 0.9946 |
| landmark-dino-768 | 500,000 | 0.9942 | 0.9903 | 1.0000 | 1.0000 | 0.9958 | 0.9869 | 0.9960 | 0.9960 | 0.9960 |
| agnews-mxbai-1024 | 500,000 | 0.9943 | 0.9931 | 1.0000 | 1.0000 | 0.9974 | 0.9904 | 0.9971 | 0.9971 | 0.9971 |
| simplewiki-openai-1536 | 260,372 | 0.9960 | 0.9969 | 1.0000 | 1.0000 | 0.9921 | 0.9897 | 0.9922 | 0.9922 | 0.9922 |
| simplewiki-openai-3072 | 260,372 | 0.9966 | 0.9966 | 1.0000 | 1.0000 | 0.9914 | 0.9885 | 0.9918 | 0.9918 | 0.9918 |
| glove-100 | 1,183,514 | 0.9888 | 0.9851 | 1.0000 | 1.0000 | 0.8696 | 0.8627 | 0.8690 | 0.8690 | 0.8690 |
| nytimes-256 | 289,761 | 0.9889 | 0.9938 | 1.0000 | 1.0000 | 0.9195 | 0.9157 | 0.9188 | 0.9188 | 0.9188 |
| yandex-200 | 1,000,000 | 0.9914 | 0.9816 | 1.0000 | 1.0000 | 0.9456 | 0.9300 | 0.9441 | 0.9441 | 0.9441 |
| llama-128 | 256,921 | 0.9202 | 0.8496 | 0.9887 | 1.0000 | 0.0798 | 0.0778 | 0.0778 | 0.0778 | 0.0778 |
| yi-128 | 187,843 | 0.9526 | 0.9337 | 1.0000 | 1.0000 | 0.2713 | 0.2725 | 0.2730 | 0.2730 | 0.2730 |
| ada-002-1536 | 114,386 | 0.9774 | 0.9762 | 1.0000 | 1.0000 | 0.9984 | 0.9751 | 0.9986 | 0.9986 | 0.9986 |
| covertype-10 | 100,000 | 0.9729 | 0.9488 | 0.9999 | 1.0000 |  |  |  |  |  |
| covertype-10-scaled | 100,000 | 0.9925 | 0.9854 | 1.0000 | 1.0000 |  |  |  |  |  |
| covertype-54 | 100,000 | 0.9717 | 0.9444 | 1.0000 | 1.0000 |  |  |  |  |  |
| covertype-54-scaled | 100,000 | 0.9936 | 0.9800 | 1.0000 | 1.0000 |  |  |  |  |  |

Memory of a process with a store of 200,000 documents without texts, once it is open, and in use, after a tenth of them was put again beside searches:

| Set | float32, open | float32, in use | bytes, open | bytes, in use |
|---|---|---|---|---|
| sift-128 | 203 MB | 365 MB | 124 MB | 240 MB |
| ccnews-nomic-768 | 828 MB | 1518 MB | 261 MB | 504 MB |

Queries a second on one thread, each index at its least `ef` for the recall, with the median and the range of the ratios over 15 rounds:

| Set | Recall | Index | `ef` | Queries/s | over float32 | over FAISS `HNSW32,SQ8` |
|---|---|---|---|---|---|---|
| sift-128 | 0.95 | vecindex, float32 | 56 | 5977 |  | 1.13 (0.84 to 1.27) |
| sift-128 | 0.95 | vecindex, bytes | 59 | 9542 | 1.59 (1.39 to 2.20) | 1.84 (1.52 to 2.04) |
| sift-128 | 0.95 | FAISS `HNSW16,SQ8` | 62 | 5211 | 0.90 (0.69 to 1.22) | 1.02 (0.79 to 1.18) |
| sift-128 | 0.95 | FAISS `HNSW32,SQ8` | 46 | 5371 | 0.89 (0.79 to 1.19) |  |
| sift-128 | 0.98 | vecindex, float32 | 96 | 3781 |  | 1.41 (1.10 to 2.04) |
| sift-128 | 0.98 | vecindex, bytes | 120 | 5453 | 1.46 (1.17 to 1.78) | 2.01 (1.44 to 2.86) |
| sift-128 | 0.98 | FAISS `HNSW16,SQ8` | 142 | 2550 | 0.70 (0.54 to 0.81) | 0.93 (0.79 to 1.24) |
| sift-128 | 0.98 | FAISS `HNSW32,SQ8` | 97 | 2701 | 0.71 (0.49 to 0.91) |  |
| laion-clip-512 | 0.95 | vecindex, float32 | 415 | 469 |  | 0.99 (0.90 to 1.22) |
| laion-clip-512 | 0.95 | vecindex, bytes |  | not reached |  |  |
| laion-clip-512 | 0.95 | FAISS `HNSW16,SQ8` | 790 | 327 | 0.70 (0.62 to 0.89) | 0.74 (0.63 to 0.93) |
| laion-clip-512 | 0.95 | FAISS `HNSW32,SQ8` | 485 | 451 | 1.01 (0.82 to 1.11) |  |
| laion-clip-512 | 0.98 | vecindex, float32 | 1420 | 140 |  |  |
| laion-clip-512 | 0.98 | vecindex, bytes |  | not reached |  |  |
| laion-clip-512 | 0.98 | FAISS `HNSW16,SQ8` |  | not reached |  |  |
| laion-clip-512 | 0.98 | FAISS `HNSW32,SQ8` |  | not reached |  |  |
| ccnews-nomic-768 | 0.95 | vecindex, float32 | 31 | 3062 |  | 0.68 (0.47 to 0.87) |
| ccnews-nomic-768 | 0.95 | vecindex, bytes | 37 | 7342 | 2.57 (2.02 to 3.24) | 1.80 (1.31 to 1.96) |
| ccnews-nomic-768 | 0.95 | FAISS `HNSW16,SQ8` | 37 | 4429 | 1.50 (1.31 to 2.15) | 1.04 (0.87 to 1.19) |
| ccnews-nomic-768 | 0.95 | FAISS `HNSW32,SQ8` | 27 | 4305 | 1.46 (1.14 to 2.12) |  |
| ccnews-nomic-768 | 0.98 | vecindex, float32 | 72 | 1541 |  | 0.92 (0.80 to 1.20) |
| ccnews-nomic-768 | 0.98 | vecindex, bytes | 105 | 3340 | 2.14 (1.79 to 2.26) | 1.96 (1.68 to 2.35) |
| ccnews-nomic-768 | 0.98 | FAISS `HNSW16,SQ8` | 102 | 1989 | 1.22 (0.88 to 1.45) | 1.09 (0.87 to 1.33) |
| ccnews-nomic-768 | 0.98 | FAISS `HNSW32,SQ8` | 82 | 1752 | 1.09 (0.84 to 1.24) |  |
| landmark-dino-768 | 0.95 | vecindex, float32 | 42 | 2201 |  |  |
| landmark-dino-768 | 0.95 | vecindex, bytes | 46 | 5797 | 2.67 (2.35 to 3.10) |  |
| landmark-dino-768 | 0.98 | vecindex, float32 | 78 | 1342 |  |  |
| landmark-dino-768 | 0.98 | vecindex, bytes | 112 | 2938 | 2.16 (1.76 to 2.72) |  |
| agnews-mxbai-1024 | 0.95 | vecindex, float32 | 25 | 2824 |  |  |
| agnews-mxbai-1024 | 0.95 | vecindex, bytes | 29 | 6386 | 2.40 (1.66 to 2.90) |  |
| agnews-mxbai-1024 | 0.98 | vecindex, float32 | 50 | 1723 |  |  |
| agnews-mxbai-1024 | 0.98 | vecindex, bytes | 64 | 3664 | 2.09 (1.92 to 2.68) |  |
| simplewiki-openai-1536 | 0.95 | vecindex, float32 | 33 | 1774 |  | 0.50 (0.37 to 0.56) |
| simplewiki-openai-1536 | 0.95 | vecindex, bytes | 35 | 4255 | 2.46 (2.32 to 3.32) | 1.21 (1.06 to 1.44) |
| simplewiki-openai-1536 | 0.95 | FAISS `HNSW16,SQ8` | 33 | 3521 | 1.96 (1.68 to 2.63) | 0.98 (0.74 to 1.22) |
| simplewiki-openai-1536 | 0.95 | FAISS `HNSW32,SQ8` | 21 | 3618 | 2.01 (1.77 to 2.72) |  |
| simplewiki-openai-1536 | 0.98 | vecindex, float32 | 82 | 826 |  | 0.49 (0.43 to 0.54) |
| simplewiki-openai-1536 | 0.98 | vecindex, bytes | 88 | 2180 | 2.55 (1.89 to 2.95) | 1.21 (0.94 to 1.49) |
| simplewiki-openai-1536 | 0.98 | FAISS `HNSW16,SQ8` | 83 | 1534 | 1.84 (1.48 to 2.18) | 0.90 (0.68 to 1.08) |
| simplewiki-openai-1536 | 0.98 | FAISS `HNSW32,SQ8` | 51 | 1743 | 2.05 (1.85 to 2.31) |  |
| simplewiki-openai-3072 | 0.95 | vecindex, float32 | 34 | 1021 |  |  |
| simplewiki-openai-3072 | 0.95 | vecindex, bytes | 36 | 2488 | 2.38 (2.14 to 3.38) |  |
| simplewiki-openai-3072 | 0.98 | vecindex, float32 | 83 | 546 |  |  |
| simplewiki-openai-3072 | 0.98 | vecindex, bytes | 99 | 1226 | 2.25 (1.68 to 2.78) |  |

Queries with bytes on GitHub's arm64 machines, over sift-128. Each line is one run on one machine, with the ratios over 20 rounds. Line 5 of D073 is judged by the second. On the last three machines the code of 15e47ee and that of the line also ran in turns, over 30 rounds at recall 0.98:

| CPU | Code | over float32 at 0.95 | over float32 at 0.98 | over FAISS `HNSW32,SQ8` at 0.98 | 15e47ee in turns, over float32 | this code in turns, over float32 |
|---|---|---|---|---|---|---|
| Neoverse-N2 | 15e47ee | 1.16 (1.08 to 1.28) | 1.01 (0.94 to 1.25) | 1.64 (1.53 to 1.93) |  |  |
| Neoverse-N2 | cc0d758 | 1.03 (0.99 to 1.05) | 0.89 (0.88 to 0.91) | 1.31 (1.29 to 1.44) |  |  |
| Neoverse-V3 | 15a2180 | 0.87 (0.84 to 0.95) | 0.76 (0.68 to 0.81) | 1.34 (1.21 to 1.45) | 0.77 (0.70 to 0.83) | 0.76 (0.69 to 0.80) |
| Neoverse-V3 | 15a2180 | 0.93 (0.90 to 0.98) | 0.81 (0.79 to 1.07) | 1.53 (1.50 to 1.56) | 0.82 (0.77 to 0.92) | 0.81 (0.78 to 0.90) |
| Neoverse-N2 | 15a2180 | 1.33 (1.15 to 1.48) | 1.07 (1.03 to 1.29) | 1.55 (1.48 to 1.86) | 1.16 (0.99 to 1.31) | 1.06 (0.96 to 1.25) |

The same over the first 100,000 rows of ccnews-nomic-768:

| CPU | Code | over float32 at 0.95 | over float32 at 0.98 | over FAISS `HNSW32,SQ8` at 0.98 |
|---|---|---|---|---|
| Neoverse-N2 | a36680f | 2.19 (2.05 to 2.69) | 1.93 (1.56 to 2.09) | 2.36 (1.91 to 2.61) |
| Neoverse-N2 | a36680f | 2.32 (2.19 to 2.70) | 1.95 (1.77 to 2.16) | 2.32 (2.11 to 2.56) |
| Neoverse-N2 | a36680f | 2.11 (1.99 to 2.29) | 1.70 (1.63 to 1.82) | 2.07 (1.96 to 2.14) |

Recall@10 of an exact search by float32 and by bytes, over the first 100,000 rows of ccnews-nomic-768, whose first value was made so many times as large as the largest of the others, in the queries too:

| First value over the largest other | Its share of the squared length | `L2` | `Cosine` | `InnerProduct` |
|---|---|---|---|---|
| as given | 0.001 | 1.0000 / 0.9910 | 1.0000 / 0.9915 | 1.0000 / 0.9869 |
| 1 | 0.038 | 1.0000 / 0.9888 | 1.0000 / 0.9893 | 1.0000 / 0.9822 |
| 2 | 0.137 | 1.0000 / 0.9820 | 1.0000 / 0.9806 | 1.0000 / 0.9761 |
| 5 | 0.498 | 1.0000 / 0.9703 | 1.0000 / 0.9662 | 1.0000 / 0.9542 |
| 10 | 0.799 | 1.0000 / 0.9446 | 1.0000 / 0.9406 | 1.0000 / 0.9726 |
| 30 | 0.973 | 1.0000 / 0.8587 | 0.9999 / 0.8411 | 1.0000 / 0.9823 |
| 100 | 0.997 | 1.0000 / 0.5705 | 0.9977 / 0.5472 | 1.0000 / 1.0000 |

Time with bytes over that with float32, to build an `Index` over 50,000 rows on one goroutine, and to fill a store with 200,000 rows on 4 cores:

| Set | `Index`, float32 | bytes over float32 | store, float32 | bytes over float32 |
|---|---|---|---|---|
| sift-128 | 6.9 s | 0.935 (0.788 to 1.027) | 16.3 s | 0.871 (0.806 to 0.989) |
| laion-clip-512 | 23.9 s | 0.435 (0.408 to 0.496) |  |  |
| ccnews-nomic-768 | 42.9 s | 0.358 (0.333 to 0.370) | 83.2 s | 0.460 (0.418 to 0.501) |
| landmark-dino-768 | 37.8 s | 0.370 (0.332 to 0.413) |  |  |
| agnews-mxbai-1024 | 57.0 s | 0.340 (0.332 to 0.380) |  |  |
| simplewiki-openai-1536 | 86.6 s | 0.335 (0.314 to 0.357) |  |  |
| simplewiki-openai-3072 | 187.0 s | 0.300 (0.280 to 0.329) |  |  |

