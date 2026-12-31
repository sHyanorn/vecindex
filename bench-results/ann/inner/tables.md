# Graphs by inner product

Made by `tables.py`.

## The sets

The lengths are over the median. The cosines are medians: of a query to its nearest row, and of a row to its nearest other.

| Set | Rows | Values | Length, 1st percentile | 99th | Longest | Cosine of a query | Of a row | Mahalanobis' distance of queries over that of rows | Of the ten best, among the ten by cosine | Rows that are the answers to 1,000 queries |
|---|---|---|---|---|---|---|---|---|---|---|
| llama-128 | 256921 | 128 | 0.769 | 1.143 | 1.251 | 0.079 | 0.966 | 13.64 | 0.481 | 1635 |
| yi-128 | 187843 | 128 | 0.825 | 1.154 | 1.392 | 0.051 | 0.971 | 7.98 | 0.812 | 3223 |
| msmarco-tasb-768 | 100000 | 768 | 0.950 | 1.078 | 1.177 | 0.840 | 0.856 | 1.21 | 0.568 | 8869 |
| msmarco-mpnet-768 | 100000 | 768 | 0.867 | 1.049 | 1.073 | 0.587 | 0.630 | 1.09 | 0.837 | 8967 |
| yambda-als-128 | 200000 | 128 | 0.218 | 10.888 | 28.894 | 0.701 | 0.885 | 3.20 | 0.140 | 1982 |

## Recall@10 by `InnerProduct`

On the rows as they are / scaled to length 1, which 0.12.0 was not run on. M 16, and FAISS's `HNSW32` with twice the links.

| Set | `ef` | vecindex | 0.12.0 | hnswlib 0.9.0 | FAISS `HNSW16` | FAISS `HNSW32` |
|---|---|---|---|---|---|---|
| llama-128 | 80 | 0.0563 / 0.5439 | 0.0527 | 0.0516 / 0.6080 | 0.0376 / 0.5959 | 0.0574 / 0.6413 |
| llama-128 | 200 | 0.0798 / 0.7399 | 0.0699 | 0.0668 / 0.7753 | 0.0495 / 0.7673 | 0.0723 / 0.8153 |
| llama-128 | 400 | 0.1051 / 0.8635 | 0.0833 | 0.0808 / 0.8758 | 0.0637 / 0.8742 | 0.0906 / 0.9075 |
| llama-128 | 2560 | 0.1830 / 0.9912 | 0.1507 | 0.1474 / 0.9911 | 0.0975 / 0.9879 | 0.1535 / 0.9966 |
| yi-128 | 80 | 0.1976 / 0.5858 | 0.1791 | 0.1746 / 0.6154 | 0.1213 / 0.4868 | 0.1648 / 0.5169 |
| yi-128 | 200 | 0.2713 / 0.7704 | 0.2431 | 0.2406 / 0.7799 | 0.1678 / 0.6500 | 0.2192 / 0.6914 |
| yi-128 | 400 | 0.3203 / 0.8739 | 0.2788 | 0.2776 / 0.8771 | 0.2025 / 0.7672 | 0.2630 / 0.7977 |
| yi-128 | 2560 | 0.4484 / 0.9878 | 0.3596 | 0.3598 / 0.9873 | 0.2723 / 0.9667 | 0.3492 / 0.9728 |
| msmarco-tasb-768 | 80 | 0.9448 / 0.9396 | 0.9448 | 0.9446 / 0.9397 | 0.9519 / 0.9405 | 0.9728 / 0.9655 |
| msmarco-tasb-768 | 200 | 0.9758 / 0.9742 | 0.9758 | 0.9751 / 0.9743 | 0.9788 / 0.9738 | 0.9908 / 0.9849 |
| msmarco-tasb-768 | 400 | 0.9884 / 0.9874 | 0.9884 | 0.9888 / 0.9875 | 0.9904 / 0.9861 | 0.9962 / 0.9921 |
| msmarco-tasb-768 | 2560 | 0.9980 / 0.9979 | 0.9980 | 0.9980 / 0.9976 | 0.9981 / 0.9964 | 0.9995 / 0.9987 |
| msmarco-mpnet-768 | 80 | 0.9535 / 0.9570 | 0.9535 | 0.9535 / 0.9553 | 0.9584 / 0.9622 | 0.9812 / 0.9782 |
| msmarco-mpnet-768 | 200 | 0.9834 / 0.9840 | 0.9834 | 0.9834 / 0.9839 | 0.9859 / 0.9873 | 0.9940 / 0.9947 |
| msmarco-mpnet-768 | 400 | 0.9931 / 0.9931 | 0.9931 | 0.9931 / 0.9934 | 0.9951 / 0.9945 | 0.9986 / 0.9980 |
| msmarco-mpnet-768 | 2560 | 0.9997 / 0.9998 | 0.9997 | 0.9997 / 0.9999 | 0.9997 / 0.9995 | 1.0000 / 0.9998 |
| yambda-als-128 | 80 | 0.9864 / 0.9793 | 0.9857 | 0.9822 / 0.9746 | 0.9839 / 0.9748 | 0.9836 / 0.9782 |
| yambda-als-128 | 200 | 0.9964 / 0.9900 | 0.9962 | 0.9958 / 0.9900 | 0.9947 / 0.9904 | 0.9964 / 0.9885 |
| yambda-als-128 | 400 | 0.9986 / 0.9957 | 0.9985 | 0.9984 / 0.9959 | 0.9968 / 0.9934 | 0.9973 / 0.9950 |
| yambda-als-128 | 2560 | 0.9992 / 0.9997 | 0.9992 | 0.9991 / 0.9995 | 0.9973 / 0.9992 | 0.9987 / 0.9995 |

## What a user can do

Queries a second on one thread, and over the scan's with the lowest and highest of the rounds. 0.12.0 was not timed.

| Set | Way | `ef` | Recall | 0.12.0's | Queries/s | Over the scan |
|---|---|---|---|---|---|---|
| llama-128 | scan |  | 1.0000 |  | 77 |  |
| llama-128 | `InnerProduct` | 80 | 0.0563 | 0.0527 | 16327 | 219 (197 to 318) |
| llama-128 | `InnerProduct` | 200 | 0.0798 | 0.0699 | 7435 | 97.6 (87.4 to 134) |
| llama-128 | `InnerProduct` | 400 | 0.1051 | 0.0833 | 4762 | 60.9 (44.4 to 79.2) |
| llama-128 | `InnerProduct` | 2560 | 0.1830 | 0.1507 | 787 | 10.1 (8.17 to 11.9) |
| llama-128 | one more value, `L2` | 80 | 0.4667 | 0.4661 | 7767 | 97.6 (83.3 to 128) |
| llama-128 | one more value, `L2` | 200 | 0.6580 | 0.6583 | 3537 | 46 (37.9 to 51.2) |
| llama-128 | one more value, `L2` | 400 | 0.8074 | 0.8075 | 1886 | 23.9 (20.3 to 29.9) |
| llama-128 | one more value, `L2` | 2560 | 0.9832 | 0.9831 | 332 | 4.41 (3.92 to 4.7) |
| llama-128 | one more value, `Cosine` | 80 | 0.4676 |  | 7663 | 102 (83 to 115) |
| llama-128 | one more value, `Cosine` | 200 | 0.6581 |  | 3268 | 42.2 (33.4 to 51.5) |
| llama-128 | one more value, `Cosine` | 400 | 0.8075 |  | 1715 | 22.3 (19 to 30.3) |
| llama-128 | one more value, `Cosine` | 2560 | 0.9831 |  | 329 | 4.43 (3.24 to 4.78) |
| llama-128 | length 1, the order by cosine | 80 | 0.5439 |  | 7859 | 108 (95.7 to 132) |
| llama-128 | length 1, the order by cosine | 200 | 0.7399 |  | 3604 | 51.4 (43 to 63.3) |
| llama-128 | length 1, the order by cosine | 400 | 0.8635 |  | 2104 | 28.1 (22.5 to 32.7) |
| llama-128 | length 1, the order by cosine | 2560 | 0.9912 |  | 361 | 5 (3.7 to 5.33) |
| yi-128 | scan |  | 1.0000 |  | 95 |  |
| yi-128 | `InnerProduct` | 80 | 0.1976 | 0.1791 | 11696 | 127 (78.2 to 148) |
| yi-128 | `InnerProduct` | 200 | 0.2713 | 0.2431 | 5634 | 55.6 (44 to 75.1) |
| yi-128 | `InnerProduct` | 400 | 0.3203 | 0.2788 | 3646 | 37.7 (22.8 to 45.3) |
| yi-128 | `InnerProduct` | 2560 | 0.4484 | 0.3596 | 644 | 6.41 (4.83 to 7.65) |
| yi-128 | one more value, `L2` | 80 | 0.5767 | 0.5764 | 7561 | 78.2 (47 to 98.2) |
| yi-128 | one more value, `L2` | 200 | 0.7475 | 0.7474 | 3687 | 37.7 (24.9 to 49.6) |
| yi-128 | one more value, `L2` | 400 | 0.8535 | 0.8528 | 2036 | 19.4 (15.4 to 24.8) |
| yi-128 | one more value, `L2` | 2560 | 0.9787 | 0.9785 | 367 | 3.54 (2.61 to 4.61) |
| yi-128 | one more value, `Cosine` | 80 | 0.5763 |  | 8475 | 85 (49.3 to 102) |
| yi-128 | one more value, `Cosine` | 200 | 0.7469 |  | 3673 | 34.8 (24.4 to 51.2) |
| yi-128 | one more value, `Cosine` | 400 | 0.8528 |  | 2048 | 21.1 (15.1 to 23.1) |
| yi-128 | one more value, `Cosine` | 2560 | 0.9791 |  | 399 | 3.98 (2.72 to 4.52) |
| yi-128 | length 1, the order by cosine | 80 | 0.5858 |  | 7407 | 74.8 (63.2 to 101) |
| yi-128 | length 1, the order by cosine | 200 | 0.7704 |  | 3933 | 41.3 (30.4 to 48.9) |
| yi-128 | length 1, the order by cosine | 400 | 0.8739 |  | 1887 | 21 (16.6 to 24.7) |
| yi-128 | length 1, the order by cosine | 2560 | 0.9878 |  | 363 | 3.63 (3.06 to 4.65) |
| msmarco-tasb-768 | scan |  | 1.0000 |  | 38 |  |
| msmarco-tasb-768 | `InnerProduct` | 80 | 0.9448 | 0.9448 | 1997 | 53.4 (48.2 to 63.9) |
| msmarco-tasb-768 | `InnerProduct` | 200 | 0.9758 | 0.9758 | 984 | 26.6 (22.9 to 28.6) |
| msmarco-tasb-768 | `InnerProduct` | 400 | 0.9884 | 0.9884 | 531 | 14 (11.3 to 16) |
| msmarco-tasb-768 | `InnerProduct` | 2560 | 0.9980 | 0.9980 | 110 | 2.93 (2.65 to 3.16) |
| msmarco-tasb-768 | one more value, `L2` | 80 | 0.8689 | 0.8678 | 2182 | 57.9 (53.3 to 67.4) |
| msmarco-tasb-768 | one more value, `L2` | 200 | 0.9270 | 0.9254 | 1111 | 29.3 (24.6 to 33.2) |
| msmarco-tasb-768 | one more value, `L2` | 400 | 0.9534 | 0.9518 | 574 | 15.1 (12.9 to 17.4) |
| msmarco-tasb-768 | one more value, `L2` | 2560 | 0.9885 | 0.9862 | 121 | 3.15 (2.76 to 3.35) |
| msmarco-tasb-768 | one more value, `Cosine` | 80 | 0.8689 |  | 2206 | 58.5 (48.1 to 70.1) |
| msmarco-tasb-768 | one more value, `Cosine` | 200 | 0.9267 |  | 1086 | 29 (23.4 to 33.7) |
| msmarco-tasb-768 | one more value, `Cosine` | 400 | 0.9537 |  | 641 | 16.7 (15.4 to 18.5) |
| msmarco-tasb-768 | one more value, `Cosine` | 2560 | 0.9883 |  | 128 | 3.39 (3.24 to 3.67) |
| msmarco-tasb-768 | length 1, the order by cosine | 80 | 0.9396 |  | 2023 | 54.5 (50.9 to 61.8) |
| msmarco-tasb-768 | length 1, the order by cosine | 200 | 0.9742 |  | 983 | 27 (24.8 to 28.1) |
| msmarco-tasb-768 | length 1, the order by cosine | 400 | 0.9874 |  | 512 | 13.9 (13 to 15) |
| msmarco-tasb-768 | length 1, the order by cosine | 2560 | 0.9979 |  | 102 | 2.75 (2.56 to 2.96) |
| msmarco-mpnet-768 | scan |  | 1.0000 |  | 38 |  |
| msmarco-mpnet-768 | `InnerProduct` | 80 | 0.9535 | 0.9535 | 1946 | 51.6 (29.8 to 60.4) |
| msmarco-mpnet-768 | `InnerProduct` | 200 | 0.9834 | 0.9834 | 1043 | 26.3 (24.3 to 29.1) |
| msmarco-mpnet-768 | `InnerProduct` | 400 | 0.9931 | 0.9931 | 564 | 14.7 (12.8 to 16) |
| msmarco-mpnet-768 | `InnerProduct` | 2560 | 0.9997 | 0.9997 | 114 | 2.88 (2.46 to 3.28) |
| msmarco-mpnet-768 | one more value, `L2` | 80 | 0.9453 | 0.9453 | 1847 | 47.9 (44.5 to 53.1) |
| msmarco-mpnet-768 | one more value, `L2` | 200 | 0.9804 | 0.9804 | 892 | 23.5 (21.2 to 27.1) |
| msmarco-mpnet-768 | one more value, `L2` | 400 | 0.9906 | 0.9906 | 461 | 12.4 (11 to 14.5) |
| msmarco-mpnet-768 | one more value, `L2` | 2560 | 0.9996 | 0.9996 | 103 | 2.71 (2.41 to 2.94) |
| msmarco-mpnet-768 | one more value, `Cosine` | 80 | 0.9453 |  | 1937 | 50.3 (46.6 to 61.5) |
| msmarco-mpnet-768 | one more value, `Cosine` | 200 | 0.9804 |  | 1034 | 26.5 (22 to 29.5) |
| msmarco-mpnet-768 | one more value, `Cosine` | 400 | 0.9906 |  | 547 | 14 (11.2 to 15.6) |
| msmarco-mpnet-768 | one more value, `Cosine` | 2560 | 0.9996 |  | 108 | 2.84 (2.58 to 3.12) |
| msmarco-mpnet-768 | length 1, the order by cosine | 80 | 0.9570 |  | 2357 | 60.7 (54.1 to 72.9) |
| msmarco-mpnet-768 | length 1, the order by cosine | 200 | 0.9840 |  | 1096 | 27.6 (24.9 to 33.4) |
| msmarco-mpnet-768 | length 1, the order by cosine | 400 | 0.9931 |  | 601 | 15.4 (14.6 to 16.5) |
| msmarco-mpnet-768 | length 1, the order by cosine | 2560 | 0.9998 |  | 117 | 2.95 (2.62 to 3.29) |
| yambda-als-128 | scan |  | 1.0000 |  | 113 |  |
| yambda-als-128 | `InnerProduct` | 80 | 0.9864 | 0.9857 | 8734 | 73.9 (63.1 to 129) |
| yambda-als-128 | `InnerProduct` | 200 | 0.9964 | 0.9962 | 4000 | 34.2 (29.6 to 59.3) |
| yambda-als-128 | `InnerProduct` | 400 | 0.9986 | 0.9985 | 2317 | 21 (13 to 29.5) |
| yambda-als-128 | `InnerProduct` | 2560 | 0.9992 | 0.9992 | 455 | 4.14 (3.29 to 5.86) |
| yambda-als-128 | one more value, `L2` | 80 | 0.9072 | 0.9026 | 14870 | 132 (102 to 163) |
| yambda-als-128 | one more value, `L2` | 200 | 0.9691 | 0.9681 | 6494 | 59.1 (51.3 to 90) |
| yambda-als-128 | one more value, `L2` | 400 | 0.9880 | 0.9873 | 3887 | 36.7 (27.1 to 40.1) |
| yambda-als-128 | one more value, `L2` | 2560 | 0.9984 | 0.9984 | 613 | 5.58 (4.55 to 8.27) |
| yambda-als-128 | one more value, `Cosine` | 80 | 0.8989 |  | 12500 | 125 (90.3 to 148) |
| yambda-als-128 | one more value, `Cosine` | 200 | 0.9694 |  | 6536 | 59 (46.9 to 77.3) |
| yambda-als-128 | one more value, `Cosine` | 400 | 0.9878 |  | 3428 | 30.4 (25.4 to 47.3) |
| yambda-als-128 | one more value, `Cosine` | 2560 | 0.9985 |  | 596 | 5.41 (3.81 to 7.96) |
| yambda-als-128 | length 1, the order by cosine | 80 | 0.9793 |  | 9569 | 102 (90.1 to 130) |
| yambda-als-128 | length 1, the order by cosine | 200 | 0.9900 |  | 4711 | 51.6 (41.1 to 68.2) |
| yambda-als-128 | length 1, the order by cosine | 400 | 0.9957 |  | 2509 | 27.7 (22 to 33.9) |
| yambda-als-128 | length 1, the order by cosine | 2560 | 0.9997 |  | 450 | 4.83 (3.57 to 5.26) |

