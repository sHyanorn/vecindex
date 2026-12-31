# Tables of D071

Made by `tables.py`.

## Recall of a scan, the ten nearest of ten scored

The query in float32 / coded as the rows are.

| Set | one | one-offset | dim | row | row-offset |
|---|---|---|---|---|---|
| sift-128 | 0.9718 / 0.9673 | 0.9854 / 0.9821 | 0.9892 / 0.9874 | 0.9877 / 0.9832 | 0.9946 / 0.9921 |
| glove-100 | 0.9648 / 0.9625 | 0.9701 / 0.9697 | 0.9810 / 0.9750 | 0.9871 / 0.9823 | 0.9892 / 0.9855 |
| nytimes-256 | 0.9901 / 0.9890 | 0.9917 / 0.9917 | 0.9925 / 0.9909 | 0.9945 / 0.9923 | 0.9954 / 0.9946 |
| yandex-200 | 0.9701 / 0.9684 | 0.9682 / 0.9676 | 0.9777 / 0.9727 | 0.9835 / 0.9798 | 0.9853 / 0.9812 |
| laion-clip-512 | 0.8962 / 0.8935 | 0.9212 / 0.9199 | 0.9844 / 0.8539 | 0.9298 / 0.9252 | 0.9521 / 0.9498 |
| ccnews-nomic-768 | 0.9853 / 0.9840 | 0.9860 / 0.9848 | 0.9944 / 0.9933 | 0.9920 / 0.9893 | 0.9928 / 0.9899 |
| landmark-dino-768 | 0.9816 / 0.9801 | 0.9816 / 0.9812 | 0.9926 / 0.9883 | 0.9912 / 0.9885 | 0.9932 / 0.9906 |
| agnews-mxbai-1024 | 0.9895 / 0.9867 | 0.9915 / 0.9892 | 0.9952 / 0.9941 | 0.9911 / 0.9900 | 0.9936 / 0.9921 |
| simplewiki-openai-1536 | 0.9934 / 0.9932 | 0.9937 / 0.9932 | 0.9955 / 0.9950 | 0.9974 / 0.9963 | 0.9966 / 0.9959 |
| simplewiki-openai-3072 | 0.9939 / 0.9936 | 0.9946 / 0.9949 | 0.9973 / 0.9964 | 0.9976 / 0.9966 | 0.9969 / 0.9966 |
| llama-128 | 0.7661 / 0.7593 | 0.8008 / 0.7930 | 0.9544 / 0.0085 | 0.8115 / 0.8028 | 0.8507 / 0.8430 |

## Recall of graphs at `ef` 200

| Set | float32 | linked by float32, searched by bytes | linked and searched by bytes | less float32 | the second, 20 scored again | the third, 20 scored again | linked by float32, searched by `dim` | less float32 |
|---|---|---|---|---|---|---|---|---|
| sift-128 | 0.9961 | 0.9876 | 0.9879 | -0.0082 | 0.9961 | 0.9964 | 0.9861 | -0.0100 |
| glove-100 | 0.8696 | 0.8643 | 0.8628 | -0.0068 | 0.8707 | 0.8691 |  |  |
| nytimes-256 | 0.9195 | 0.9160 | 0.9149 | -0.0046 | 0.9191 | 0.9180 |  |  |
| yandex-200 | 0.9456 | 0.9308 | 0.9300 | -0.0156 | 0.9450 | 0.9441 |  |  |
| laion-clip-512 | 0.9152 | 0.8784 | 0.8762 | -0.0390 | 0.9147 | 0.9111 | 0.9058 | -0.0094 |
| ccnews-nomic-768 | 0.9947 | 0.9861 | 0.9862 | -0.0085 | 0.9944 | 0.9946 | 0.9896 | -0.0051 |
| landmark-dino-768 | 0.9958 | 0.9868 | 0.9869 | -0.0089 | 0.9959 | 0.9960 | 0.9885 | -0.0073 |
| agnews-mxbai-1024 | 0.9974 | 0.9909 | 0.9906 | -0.0068 | 0.9975 | 0.9972 | 0.9927 | -0.0047 |
| simplewiki-openai-1536 | 0.9921 | 0.9895 | 0.9897 | -0.0024 | 0.9921 | 0.9922 | 0.9878 | -0.0043 |
| simplewiki-openai-3072 | 0.9914 | 0.9881 | 0.9885 | -0.0029 | 0.9914 | 0.9918 | 0.9887 | -0.0027 |
| llama-128 | 0.0798 | 0.0767 | 0.0778 | -0.0020 | 0.0767 | 0.0778 |  |  |

## Recall of FAISS and USearch at `ef` 200 / 800

| Set | float32 | byte | faiss16 | faiss32 | usearch |
|---|---|---|---|---|---|
| sift-128 | 0.9961 / 0.9999 | 0.9879 / 0.9911 | 0.9832 / 0.9867 | 0.9859 / 0.9867 | 0.9135 / 0.9175 |
| ccnews-nomic-768 | 0.9947 / 0.9988 | 0.9862 / 0.9901 | 0.9869 / 0.9902 | 0.9879 / 0.9904 | 0.9265 / 0.9290 |
| simplewiki-openai-1536 | 0.9921 / 0.9975 | 0.9897 / 0.9950 | 0.9893 / 0.9937 | 0.9916 / 0.9946 | 0.9403 / 0.9445 |
| laion-clip-512 | 0.9152 / 0.9686 | 0.8762 / 0.9230 | 0.8957 / 0.9502 | 0.9158 / 0.9603 | 0.7483 / 0.7843 |

## What the forms do not fit: a scan, the ten nearest of ten scored

100,000 rows of ccnews-nomic-768, changed. The query is coded as the rows are. By L2 / Cosine / InnerProduct.

| Rows | one | one-offset | dim | row | row-offset |
|---|---|---|---|---|---|
| as given | 0.9825 / 0.9856 / 0.9776 | 0.9868 / 0.9879 / 0.9810 | 0.9940 / 0.9939 / 0.9897 | 0.9885 / 0.9892 / 0.9830 | 0.9901 / 0.9902 / 0.9868 |
| grows tenfold, range of all | 0.9381 / 0.9856 / 0.9842 | 0.9486 / 0.9879 / 0.9864 | 0.9785 / 0.9939 / 0.9861 | 0.9880 / 0.9892 / 0.9865 | 0.9923 / 0.9902 / 0.9904 |
| grows tenfold, range of the first 1% | 0.8091 / 0.9838 / 0.4889 | 0.7520 / 0.9896 / 0.4385 | 0.5680 / 0.9911 / 0.2508 | 0.9880 / 0.9892 / 0.9865 | 0.9923 / 0.9902 / 0.9904 |
| one value x100 in one row | 0.7770 / 0.9588 / 0.7574 | 0.8827 / 0.9729 / 0.8627 | 0.9908 / 0.9939 / 0.9871 | 0.9885 / 0.9892 / 0.9827 | 0.9901 / 0.9902 / 0.9868 |
| one value x100 in 1% of rows | 0.0523 / 0.9566 / 0.8931 | 0.5430 / 0.9575 / 0.9094 | 0.8941 / 0.9751 / 0.8342 | 0.9886 / 0.9891 / 0.9462 | 0.9902 / 0.9902 / 0.9763 |
| one dimension x30 | 0.8139 / 0.9389 / 0.9415 | 0.8239 / 0.9386 / 0.9318 | 0.9633 / 0.9851 / 0.9553 | 0.9612 / 0.9509 / 0.9524 | 0.9748 / 0.9711 / 0.9725 |
| lengths exp(N(0,1)) | 0.0555 / 0.9856 / 0.9923 | 0.3937 / 0.9879 / 0.9961 | 0.8448 / 0.9939 / 0.9738 | 0.9878 / 0.9892 / 0.9966 | 0.9920 / 0.9902 / 0.9963 |
| far from zero, all values + 1 | 0.9375 / 0.9376 / 0.1375 | 0.9869 / 0.9873 / 0.6689 | 0.9940 / 0.9935 / 0.8438 | 0.9382 / 0.9385 / 0.1540 | 0.9901 / 0.9903 / 0.7632 |

## Memory, MB resident

| Set | float32 | byte | byte, M 32 | faiss16 | faiss32 | usearch | byte over float32 |
|---|---|---|---|---|---|---|---|
| sift-128 | 662 | 294 | 422 | 273 | 401 | 374 | 0.444 |
| laion-clip-512 | 2211 | 684 |  | 657 | 785 | 759 | 0.309 |
| ccnews-nomic-768 | 1608 | 471 | 535 | 453 | 516 | 503 | 0.293 |
| landmark-dino-768 | 1623 | 476 |  |  |  |  | 0.293 |
| agnews-mxbai-1024 | 2135 | 605 |  |  |  |  | 0.283 |
| simplewiki-openai-1536 | 1653 | 455 | 488 | 438 | 471 | 464 | 0.275 |
| simplewiki-openai-3072 | 3261 | 861 |  |  |  |  | 0.264 |

## Queries a second on one thread, each at its least `ef` for the recall

With the median and the range over the rounds of the ratio to float32, and to FAISS `HNSW32,SQ8`.

| Set | Recall wanted | Index | `ef` | Recall | Queries/s | Over float32 | Over faiss32 |
|---|---|---|---|---|---|---|---|
| sift-128 | 0.95 | float32 | 56 | 0.9519 | 7418 |  | 1.08 (0.93 to 1.33) |
| sift-128 | 0.95 | byte | 59 | 0.9501 | 10406 | 1.41 (1.15 to 1.48) | 1.50 (1.19 to 1.97) |
| sift-128 | 0.95 | byte, 20 again by mmap | 54 | 0.9501 | 10707 | 1.43 (1.13 to 1.70) | 1.60 (1.26 to 1.84) |
| sift-128 | 0.95 | byte, 20 again by read | 54 | 0.9501 | 8889 | 1.20 (0.98 to 1.39) | 1.31 (1.01 to 1.52) |
| sift-128 | 0.95 | faiss16 | 62 | 0.9507 | 6627 | 0.91 (0.75 to 1.06) | 0.99 (0.79 to 1.14) |
| sift-128 | 0.95 | faiss32 | 46 | 0.9513 | 6729 | 0.92 (0.75 to 1.08) |  |
| sift-128 | 0.95 | usearch |  | not reached |  |  |  |
| sift-128 | 0.98 | float32 | 96 | 0.9801 | 4708 |  | 1.33 (1.13 to 1.44) |
| sift-128 | 0.98 | byte | 120 | 0.9802 | 5848 | 1.23 (0.95 to 1.37) | 1.63 (1.25 to 1.90) |
| sift-128 | 0.98 | byte, 20 again by mmap | 94 | 0.9801 | 6878 | 1.45 (1.20 to 1.56) | 1.93 (1.50 to 2.23) |
| sift-128 | 0.98 | byte, 20 again by read | 94 | 0.9801 | 6098 | 1.28 (1.14 to 1.40) | 1.68 (1.48 to 1.99) |
| sift-128 | 0.98 | faiss16 | 142 | 0.9801 | 3189 | 0.66 (0.64 to 0.80) | 0.90 (0.86 to 0.99) |
| sift-128 | 0.98 | faiss32 | 97 | 0.9801 | 3568 | 0.75 (0.69 to 0.88) |  |
| sift-128 | 0.98 | usearch |  | not reached |  |  |  |
| ccnews-nomic-768 | 0.95 | float32 | 31 | 0.9501 | 3469 |  | 0.66 (0.60 to 0.70) |
| ccnews-nomic-768 | 0.95 | byte | 37 | 0.9505 | 8547 | 2.52 (2.25 to 2.66) | 1.65 (1.35 to 1.81) |
| ccnews-nomic-768 | 0.95 | byte, 20 again by mmap | 32 | 0.9516 | 8425 | 2.44 (2.00 to 2.69) | 1.61 (1.32 to 1.69) |
| ccnews-nomic-768 | 0.95 | byte, 20 again by read | 32 | 0.9516 | 6485 | 1.90 (1.41 to 2.20) | 1.26 (0.93 to 1.42) |
| ccnews-nomic-768 | 0.95 | faiss16 | 37 | 0.9520 | 5269 | 1.54 (1.30 to 1.65) | 1.03 (0.88 to 1.07) |
| ccnews-nomic-768 | 0.95 | faiss32 | 27 | 0.9505 | 5147 | 1.51 (1.42 to 1.66) |  |
| ccnews-nomic-768 | 0.95 | usearch |  | not reached |  |  |  |
| ccnews-nomic-768 | 0.98 | float32 | 72 | 0.9804 | 1764 |  | 0.84 (0.76 to 1.22) |
| ccnews-nomic-768 | 0.98 | byte | 107 | 0.9802 | 3723 | 2.09 (1.95 to 2.32) | 1.79 (1.53 to 2.64) |
| ccnews-nomic-768 | 0.98 | byte, 20 again by mmap | 71 | 0.9801 | 4560 | 2.56 (2.10 to 2.96) | 2.15 (1.60 to 3.21) |
| ccnews-nomic-768 | 0.98 | byte, 20 again by read | 71 | 0.9801 | 4155 | 2.25 (1.71 to 2.59) | 2.03 (1.54 to 2.38) |
| ccnews-nomic-768 | 0.98 | faiss16 | 102 | 0.9804 | 2168 | 1.20 (0.91 to 1.40) | 1.04 (0.85 to 1.36) |
| ccnews-nomic-768 | 0.98 | faiss32 | 82 | 0.9800 | 2124 | 1.20 (0.82 to 1.31) |  |
| ccnews-nomic-768 | 0.98 | usearch |  | not reached |  |  |  |
| simplewiki-openai-1536 | 0.95 | float32 | 33 | 0.9503 | 1862 |  | 0.47 (0.40 to 0.55) |
| simplewiki-openai-1536 | 0.95 | byte | 36 | 0.9509 | 5227 | 2.90 (1.93 to 3.61) | 1.39 (0.92 to 1.71) |
| simplewiki-openai-1536 | 0.95 | byte, 20 again by mmap | 34 | 0.9503 | 4724 | 2.49 (2.27 to 3.19) | 1.24 (1.07 to 1.39) |
| simplewiki-openai-1536 | 0.95 | byte, 20 again by read | 34 | 0.9503 | 4237 | 2.21 (1.74 to 2.73) | 1.08 (0.82 to 1.36) |
| simplewiki-openai-1536 | 0.95 | faiss16 | 33 | 0.9508 | 3894 | 2.10 (1.75 to 2.50) | 0.97 (0.93 to 1.09) |
| simplewiki-openai-1536 | 0.95 | faiss32 | 21 | 0.9510 | 3998 | 2.13 (1.80 to 2.52) |  |
| simplewiki-openai-1536 | 0.95 | usearch |  | not reached |  |  |  |
| simplewiki-openai-1536 | 0.98 | float32 | 82 | 0.9803 | 1016 |  | 0.47 (0.35 to 0.50) |
| simplewiki-openai-1536 | 0.98 | byte | 88 | 0.9800 | 3053 | 2.99 (2.90 to 3.52) | 1.42 (1.21 to 1.50) |
| simplewiki-openai-1536 | 0.98 | byte, 20 again by mmap | 77 | 0.9804 | 3126 | 3.07 (2.53 to 3.47) | 1.44 (1.02 to 1.52) |
| simplewiki-openai-1536 | 0.98 | byte, 20 again by read | 77 | 0.9804 | 2872 | 2.84 (2.60 to 3.49) | 1.33 (1.19 to 1.44) |
| simplewiki-openai-1536 | 0.98 | faiss16 | 83 | 0.9803 | 1973 | 1.94 (1.84 to 2.68) | 0.90 (0.86 to 0.95) |
| simplewiki-openai-1536 | 0.98 | faiss32 | 51 | 0.9800 | 2148 | 2.14 (1.98 to 2.83) |  |
| simplewiki-openai-1536 | 0.98 | usearch |  | not reached |  |  |  |
| laion-clip-512 | 0.95 | float32 | 415 | 0.9503 | 647 |  | 1.04 (0.84 to 1.20) |
| laion-clip-512 | 0.95 | byte |  | not reached |  |  |  |
| laion-clip-512 | 0.95 | byte, 20 again by mmap | 430 | 0.9502 | 1356 | 2.10 (2.02 to 2.60) | 2.18 (2.09 to 2.46) |
| laion-clip-512 | 0.95 | byte, 20 again by read | 430 | 0.9502 | 1304 | 2.02 (1.65 to 2.61) | 2.13 (1.72 to 2.36) |
| laion-clip-512 | 0.95 | faiss16 | 790 | 0.9500 | 455 | 0.71 (0.56 to 0.93) | 0.74 (0.60 to 0.78) |
| laion-clip-512 | 0.95 | faiss32 | 485 | 0.9502 | 613 | 0.96 (0.83 to 1.20) |  |
| laion-clip-512 | 0.95 | usearch |  | not reached |  |  |  |
| laion-clip-512 | 0.98 | float32 | 1420 | 0.9808 | 218 |  |  |
| laion-clip-512 | 0.98 | byte |  | not reached |  |  |  |
| laion-clip-512 | 0.98 | byte, 20 again by mmap | 1500 | 0.9801 | 447 | 2.02 (1.94 to 2.41) |  |
| laion-clip-512 | 0.98 | byte, 20 again by read | 1500 | 0.9801 | 441 | 2.00 (1.93 to 2.38) |  |
| laion-clip-512 | 0.98 | faiss16 |  | not reached |  |  |  |
| laion-clip-512 | 0.98 | faiss32 |  | not reached |  |  |  |
| laion-clip-512 | 0.98 | usearch |  | not reached |  |  |  |
| landmark-dino-768 | 0.95 | float32 | 42 | 0.9521 | 2899 |  |  |
| landmark-dino-768 | 0.95 | byte | 46 | 0.9515 | 7800 | 2.70 (2.47 to 2.94) |  |
| landmark-dino-768 | 0.95 | byte, 20 again by mmap | 42 | 0.9520 | 7278 | 2.55 (2.38 to 2.73) |  |
| landmark-dino-768 | 0.95 | byte, 20 again by read | 42 | 0.9520 | 6545 | 2.26 (2.07 to 2.46) |  |
| landmark-dino-768 | 0.98 | float32 | 78 | 0.9800 | 1797 |  |  |
| landmark-dino-768 | 0.98 | byte | 113 | 0.9801 | 3818 | 2.17 (1.98 to 2.34) |  |
| landmark-dino-768 | 0.98 | byte, 20 again by mmap | 76 | 0.9801 | 4822 | 2.73 (2.42 to 2.96) |  |
| landmark-dino-768 | 0.98 | byte, 20 again by read | 76 | 0.9801 | 4376 | 2.48 (2.15 to 2.65) |  |
| agnews-mxbai-1024 | 0.95 | float32 | 25 | 0.9505 | 3330 |  |  |
| agnews-mxbai-1024 | 0.95 | byte | 29 | 0.9534 | 8584 | 2.58 (2.25 to 2.82) |  |
| agnews-mxbai-1024 | 0.95 | byte, 20 again by mmap | 26 | 0.9504 | 8026 | 2.40 (2.17 to 2.67) |  |
| agnews-mxbai-1024 | 0.95 | byte, 20 again by read | 26 | 0.9504 | 6729 | 2.05 (1.80 to 2.11) |  |
| agnews-mxbai-1024 | 0.98 | float32 | 50 | 0.9800 | 1996 |  |  |
| agnews-mxbai-1024 | 0.98 | byte | 64 | 0.9802 | 4805 | 2.40 (2.18 to 2.58) |  |
| agnews-mxbai-1024 | 0.98 | byte, 20 again by mmap | 50 | 0.9800 | 5348 | 2.66 (2.37 to 2.98) |  |
| agnews-mxbai-1024 | 0.98 | byte, 20 again by read | 50 | 0.9800 | 4728 | 2.33 (2.22 to 2.49) |  |
| simplewiki-openai-3072 | 0.95 | float32 | 34 | 0.9506 | 1165 |  |  |
| simplewiki-openai-3072 | 0.95 | byte | 36 | 0.9506 | 3209 | 2.80 (2.41 to 3.93) |  |
| simplewiki-openai-3072 | 0.95 | byte, 20 again by mmap | 35 | 0.9520 | 2919 | 2.53 (2.34 to 3.47) |  |
| simplewiki-openai-3072 | 0.95 | byte, 20 again by read | 35 | 0.9520 | 2659 | 2.30 (2.18 to 3.19) |  |
| simplewiki-openai-3072 | 0.98 | float32 | 83 | 0.9801 | 624 |  |  |
| simplewiki-openai-3072 | 0.98 | byte | 99 | 0.9800 | 1592 | 2.56 (2.47 to 2.69) |  |
| simplewiki-openai-3072 | 0.98 | byte, 20 again by mmap | 83 | 0.9806 | 1719 | 2.76 (2.64 to 2.84) |  |
| simplewiki-openai-3072 | 0.98 | byte, 20 again by read | 83 | 0.9806 | 1662 | 2.64 (2.40 to 2.78) |  |
| sift-128 | 0.95 | byte, M 32 | 40 | 0.9513 | 11521 | 1.58 (1.05 to 2.02) | 1.71 (1.23 to 1.84) |
| sift-128 | 0.95 | byte, 20 again by mmap, M 32 | 37 | 0.9502 | 10870 | 1.48 (1.12 to 1.68) | 1.63 (1.24 to 1.85) |
| sift-128 | 0.95 | byte, 20 again by read, M 32 | 37 | 0.9502 | 8945 | 1.25 (1.01 to 1.41) | 1.34 (1.04 to 1.44) |
| sift-128 | 0.95 | faiss32 | 46 | 0.9513 | 6739 | 0.95 (0.81 to 1.12) |  |
| sift-128 | 0.98 | byte, M 32 | 82 | 0.9802 | 6766 | 1.37 (1.15 to 1.52) | 1.88 (1.58 to 2.30) |
| sift-128 | 0.98 | byte, 20 again by mmap, M 32 | 63 | 0.9805 | 7812 | 1.57 (1.10 to 1.72) | 2.14 (1.54 to 2.73) |
| sift-128 | 0.98 | byte, 20 again by read, M 32 | 63 | 0.9805 | 6887 | 1.36 (1.20 to 1.50) | 1.90 (1.59 to 2.08) |
| sift-128 | 0.98 | faiss32 | 97 | 0.9801 | 3676 | 0.74 (0.60 to 0.79) |  |
| ccnews-nomic-768 | 0.95 | byte, M 32 | 24 | 0.9508 | 9506 | 2.48 (2.37 to 2.83) | 1.75 (1.63 to 1.87) |
| ccnews-nomic-768 | 0.95 | byte, 20 again by mmap, M 32 | 22 | 0.9520 | 8850 | 2.36 (2.16 to 2.55) | 1.63 (1.48 to 1.71) |
| ccnews-nomic-768 | 0.95 | byte, 20 again by read, M 32 | 22 | 0.9520 | 7391 | 1.98 (1.83 to 2.24) | 1.35 (1.28 to 1.44) |
| ccnews-nomic-768 | 0.95 | faiss32 | 27 | 0.9505 | 5470 | 1.43 (1.34 to 1.60) |  |
| ccnews-nomic-768 | 0.98 | byte, M 32 | 66 | 0.9801 | 4450 | 2.21 (2.04 to 2.44) | 1.98 (1.60 to 2.17) |
| ccnews-nomic-768 | 0.98 | byte, 20 again by mmap, M 32 | 48 | 0.9801 | 5394 | 2.68 (2.18 to 3.18) | 2.35 (2.03 to 2.56) |
| ccnews-nomic-768 | 0.98 | byte, 20 again by read, M 32 | 48 | 0.9801 | 4600 | 2.29 (1.90 to 2.49) | 2.03 (1.72 to 2.13) |
| ccnews-nomic-768 | 0.98 | faiss32 | 82 | 0.9800 | 2308 | 1.13 (1.05 to 1.31) |  |
| simplewiki-openai-1536 | 0.95 | byte, M 32 | 23 | 0.9508 | 5574 | 2.82 (2.63 to 3.32) | 1.35 (1.22 to 1.87) |
| simplewiki-openai-1536 | 0.95 | byte, 20 again by mmap, M 32 | 23 | 0.9525 | 4953 | 2.51 (2.34 to 2.98) | 1.21 (1.13 to 1.66) |
| simplewiki-openai-1536 | 0.95 | byte, 20 again by read, M 32 | 23 | 0.9525 | 4338 | 2.23 (1.99 to 2.67) | 1.07 (0.98 to 1.54) |
| simplewiki-openai-1536 | 0.95 | faiss32 | 21 | 0.9510 | 4108 | 2.10 (1.41 to 2.48) |  |
| simplewiki-openai-1536 | 0.98 | byte, M 32 | 48 | 0.9810 | 3285 | 3.26 (3.00 to 3.93) | 1.54 (1.28 to 1.73) |
| simplewiki-openai-1536 | 0.98 | byte, 20 again by mmap, M 32 | 44 | 0.9802 | 3312 | 3.29 (2.68 to 3.68) | 1.54 (1.30 to 1.86) |
| simplewiki-openai-1536 | 0.98 | byte, 20 again by read, M 32 | 44 | 0.9802 | 3062 | 3.02 (2.42 to 3.52) | 1.40 (1.18 to 1.62) |
| simplewiki-openai-1536 | 0.98 | faiss32 | 51 | 0.9800 | 2160 | 2.14 (1.81 to 2.37) |  |
| sift-128 | 0.95 | float32, without AVX-512 | 56 | 0.9519 | 7440 |  |  |
| sift-128 | 0.95 | byte, without AVX-512 | 59 | 0.9501 | 12987 | 1.74 (1.50 to 1.82) |  |
| sift-128 | 0.98 | float32, without AVX-512 | 96 | 0.9801 | 4854 |  |  |
| sift-128 | 0.98 | byte, without AVX-512 | 120 | 0.9802 | 7342 | 1.52 (1.44 to 1.58) |  |
| ccnews-nomic-768 | 0.95 | float32, without AVX-512 | 31 | 0.9501 | 3535 |  |  |
| ccnews-nomic-768 | 0.95 | byte, without AVX-512 | 37 | 0.9505 | 9242 | 2.61 (2.43 to 2.94) |  |
| ccnews-nomic-768 | 0.98 | float32, without AVX-512 | 72 | 0.9804 | 1926 |  |  |
| ccnews-nomic-768 | 0.98 | byte, without AVX-512 | 107 | 0.9802 | 4132 | 2.15 (2.02 to 2.29) |  |
| simplewiki-openai-1536 | 0.95 | float32, without AVX-512 | 33 | 0.9503 | 1891 |  |  |
| simplewiki-openai-1536 | 0.95 | byte, without AVX-512 | 36 | 0.9509 | 4815 | 2.57 (2.46 to 2.72) |  |
| simplewiki-openai-1536 | 0.98 | float32, without AVX-512 | 82 | 0.9803 | 1005 |  |  |
| simplewiki-openai-1536 | 0.98 | byte, without AVX-512 | 88 | 0.9800 | 2690 | 2.66 (2.57 to 2.79) |  |

## What 20 rows scored again cost, each at its least `ef` for the recall

The queries of the second over those of the first. The file is in the page cache.

| Set | Recall wanted | M | Bytes alone, then by read | By read, then by mmap |
|---|---|---|---|---|
| sift-128 | 0.95 | 16 | 0.85 (0.69 to 1.09) | 1.21 (0.94 to 1.49) |
| sift-128 | 0.98 | 16 | 1.03 (0.86 to 1.34) | 1.14 (0.86 to 1.25) |
| ccnews-nomic-768 | 0.95 | 16 | 0.77 (0.56 to 0.88) | 1.30 (1.14 to 1.70) |
| ccnews-nomic-768 | 0.98 | 16 | 1.08 (0.79 to 1.32) | 1.12 (0.87 to 1.54) |
| simplewiki-openai-1536 | 0.95 | 16 | 0.85 (0.60 to 1.28) | 1.15 (0.86 to 1.56) |
| simplewiki-openai-1536 | 0.98 | 16 | 0.94 (0.86 to 1.02) | 1.09 (0.83 to 1.19) |
| laion-clip-512 | 0.95 | 16 |  | 1.04 (1.00 to 1.26) |
| laion-clip-512 | 0.98 | 16 |  | 1.01 (0.98 to 1.05) |
| landmark-dino-768 | 0.95 | 16 | 0.84 (0.79 to 0.90) | 1.13 (1.05 to 1.23) |
| landmark-dino-768 | 0.98 | 16 | 1.13 (1.03 to 1.21) | 1.10 (1.05 to 1.24) |
| agnews-mxbai-1024 | 0.95 | 16 | 0.79 (0.69 to 0.88) | 1.19 (1.10 to 1.40) |
| agnews-mxbai-1024 | 0.98 | 16 | 0.98 (0.91 to 1.11) | 1.13 (0.99 to 1.29) |
| simplewiki-openai-3072 | 0.95 | 16 | 0.83 (0.78 to 0.97) | 1.09 (1.02 to 1.20) |
| simplewiki-openai-3072 | 0.98 | 16 | 1.02 (0.97 to 1.08) | 1.03 (0.99 to 1.14) |
| sift-128 | 0.95 | 32 | 0.79 (0.65 to 0.96) | 1.17 (0.89 to 1.56) |
| sift-128 | 0.98 | 32 | 1.02 (0.86 to 1.18) | 1.14 (0.81 to 1.35) |
| ccnews-nomic-768 | 0.95 | 32 | 0.78 (0.74 to 0.84) | 1.18 (1.06 to 1.29) |
| ccnews-nomic-768 | 0.98 | 32 | 1.03 (0.82 to 1.18) | 1.16 (1.03 to 1.44) |
| simplewiki-openai-1536 | 0.95 | 32 | 0.80 (0.74 to 0.84) | 1.14 (1.05 to 1.21) |
| simplewiki-openai-1536 | 0.98 | 32 | 0.93 (0.76 to 1.10) | 1.08 (0.93 to 1.35) |

With the file not in the page cache, the median of a query in ms, the lowest and highest of three rounds:

| Set | Bytes alone | By read | By mmap |
|---|---|---|---|
| sift-128 | 0.28 to 0.45 | 2.04 to 2.08 | 4.12 to 5.09 |
| simplewiki-openai-1536 | 0.66 to 0.84 | 2.77 to 2.87 | 5.44 to 6.88 |

## Kernels, ns a row of 32 rows scored in one call

The median of five. `int16` is `DotInt8` of today's `vec`, a row of int8 with a query of int16. In brackets how many times as fast as float32.

| CPU | Values | Rows held | float32 | int16 | byte |
|---|---|---|---|---|---|
| AVX-512 | 128 | 32 KB | 7.2 | 5.9 (1.21) | 3.5 (2.07) |
| AVX-512 | 128 | 512 MB | 32.3 | 19.9 (1.62) | 14.9 (2.16) |
| AVX-512 | 512 | 32 KB | 25.0 | 12.7 (1.96) | 8.5 (2.92) |
| AVX-512 | 512 | 512 MB | 142.4 | 53.3 (2.67) | 33.7 (4.23) |
| AVX-512 | 768 | 32 KB | 38.0 | 17.7 (2.15) | 12.2 (3.11) |
| AVX-512 | 768 | 512 MB | 324.6 | 180.8 (1.80) | 60.9 (5.33) |
| AVX-512 | 1536 | 32 KB | 80.8 | 31.5 (2.57) | 22.7 (3.56) |
| AVX-512 | 1536 | 512 MB | 582.1 | 263.2 (2.21) | 107.0 (5.44) |
| AVX2 | 128 | 32 KB | 8.1 | 8.0 (1.01) | 3.7 (2.20) |
| AVX2 | 128 | 512 MB | 35.5 | 26.1 (1.36) | 16.7 (2.13) |
| AVX2 | 512 | 32 KB | 26.0 | 28.0 (0.93) | 11.3 (2.31) |
| AVX2 | 512 | 512 MB | 222.6 | 184.5 (1.21) | 39.1 (5.69) |
| AVX2 | 768 | 32 KB | 55.6 | 37.3 (1.49) | 16.4 (3.38) |
| AVX2 | 768 | 512 MB | 336.1 | 250.6 (1.34) | 64.9 (5.18) |
| AVX2 | 1536 | 32 KB | 86.3 | 62.2 (1.39) | 32.8 (2.63) |
| AVX2 | 1536 | 512 MB | 527.6 | 328.8 (1.60) | 193.6 (2.73) |
| Go | 128 | 32 KB | 97.5 | 59.2 (1.65) | 56.6 (1.72) |
| Go | 128 | 512 MB | 217.7 | 140.7 (1.55) | 254.0 (0.86) |
| Go | 512 | 32 KB | 370.7 | 197.9 (1.87) | 196.5 (1.89) |
| Go | 512 | 512 MB | 662.0 | 536.0 (1.24) | 515.7 (1.28) |
| Go | 768 | 32 KB | 550.0 | 289.2 (1.90) | 286.5 (1.92) |
| Go | 768 | 512 MB | 938.7 | 746.6 (1.26) | 726.7 (1.29) |
| Go | 1536 | 32 KB | 1086.0 | 571.6 (1.90) | 566.9 (1.92) |
| Go | 1536 | 512 MB | 1550.0 | 990.9 (1.56) | 859.6 (1.80) |

## The kernels of vec, ns a row of 32 rows scored in one call

`DotBytesRows` beside `Dot32Rows` (D074), the median of the runs, at random places in 32 KB and in 512 MB of rows. The amd64 machine is that of `machine.txt`, the arm64 one a Neoverse-V3.

| CPU | Code | Values | Rows held | float32 | bytes | times as fast |
|---|---|---|---|---|---|---|
| amd64 | AVX-512 for float32, AVX2 for bytes | 100 | 32KB | 8.6 | 5.1 | 1.67 |
| amd64 | AVX-512 for float32, AVX2 for bytes | 128 | 32KB | 7.3 | 4.0 | 1.82 |
| amd64 | AVX-512 for float32, AVX2 for bytes | 200 | 32KB | 12.4 | 6.5 | 1.93 |
| amd64 | AVX-512 for float32, AVX2 for bytes | 384 | 32KB | 17.6 | 9.0 | 1.97 |
| amd64 | AVX-512 for float32, AVX2 for bytes | 768 | 32KB | 38.1 | 16.2 | 2.36 |
| amd64 | AVX-512 for float32, AVX2 for bytes | 100 | 512MB | 77.4 | 29.0 | 2.66 |
| amd64 | AVX-512 for float32, AVX2 for bytes | 128 | 512MB | 83.6 | 26.4 | 3.17 |
| amd64 | AVX-512 for float32, AVX2 for bytes | 200 | 512MB | 86.0 | 36.1 | 2.38 |
| amd64 | AVX-512 for float32, AVX2 for bytes | 384 | 512MB | 162.3 | 60.1 | 2.70 |
| amd64 | AVX-512 for float32, AVX2 for bytes | 768 | 512MB | 353.9 | 115.4 | 3.07 |
| amd64 | AVX2 | 100 | 32KB | 9.8 | 5.1 | 1.90 |
| amd64 | AVX2 | 128 | 32KB | 8.5 | 4.1 | 2.09 |
| amd64 | AVX2 | 200 | 32KB | 12.8 | 6.5 | 1.97 |
| amd64 | AVX2 | 384 | 32KB | 20.5 | 9.0 | 2.29 |
| amd64 | AVX2 | 768 | 32KB | 52.3 | 16.2 | 3.23 |
| amd64 | AVX2 | 100 | 512MB | 63.4 | 28.7 | 2.21 |
| amd64 | AVX2 | 128 | 512MB | 73.6 | 25.4 | 2.90 |
| amd64 | AVX2 | 200 | 512MB | 109.7 | 36.9 | 2.97 |
| amd64 | AVX2 | 384 | 512MB | 194.9 | 61.8 | 3.15 |
| amd64 | AVX2 | 768 | 512MB | 391.9 | 115.4 | 3.39 |
| amd64 | Go | 100 | 32KB | 72.9 | 46.9 | 1.55 |
| amd64 | Go | 128 | 32KB | 95.8 | 57.4 | 1.67 |
| amd64 | Go | 200 | 32KB | 148.1 | 84.4 | 1.75 |
| amd64 | Go | 384 | 32KB | 288.7 | 151.0 | 1.91 |
| amd64 | Go | 768 | 32KB | 563.4 | 286.4 | 1.97 |
| amd64 | Go | 100 | 512MB | 415.9 | 304.5 | 1.37 |
| amd64 | Go | 128 | 512MB | 405.3 | 317.2 | 1.28 |
| amd64 | Go | 200 | 512MB | 513.4 | 349.4 | 1.47 |
| amd64 | Go | 384 | 512MB | 777.2 | 442.1 | 1.76 |
| amd64 | Go | 768 | 512MB | 1202.9 | 826.1 | 1.46 |
| arm64 | NEON | 100 | 32KB | 14.4 | 8.9 | 1.61 |
| arm64 | NEON | 128 | 32KB | 16.4 | 6.5 | 2.52 |
| arm64 | NEON | 200 | 32KB | 24.5 | 9.5 | 2.57 |
| arm64 | NEON | 384 | 32KB | 45.1 | 16.8 | 2.69 |
| arm64 | NEON | 768 | 32KB | 91.7 | 31.9 | 2.88 |
| arm64 | NEON | 100 | 512MB | 34.4 | 18.9 | 1.82 |
| arm64 | NEON | 128 | 512MB | 39.9 | 16.3 | 2.45 |
| arm64 | NEON | 200 | 512MB | 62.6 | 21.3 | 2.94 |
| arm64 | NEON | 384 | 512MB | 153.3 | 38.4 | 3.99 |
| arm64 | NEON | 768 | 512MB | 342.2 | 72.1 | 4.74 |
| arm64 | Go | 100 | 32KB | 87.9 | 36.1 | 2.43 |
| arm64 | Go | 128 | 32KB | 111.7 | 47.7 | 2.34 |
| arm64 | Go | 200 | 32KB | 165.9 | 73.5 | 2.26 |
| arm64 | Go | 384 | 32KB | 316.7 | 148.1 | 2.14 |
| arm64 | Go | 768 | 32KB | 621.4 | 303.1 | 2.05 |
| arm64 | Go | 100 | 512MB | 267.9 | 161.4 | 1.66 |
| arm64 | Go | 128 | 512MB | 323.9 | 177.9 | 1.82 |
| arm64 | Go | 200 | 512MB | 392.2 | 236.5 | 1.66 |
| arm64 | Go | 384 | 512MB | 566.8 | 383.1 | 1.48 |
| arm64 | Go | 768 | 512MB | 863.9 | 514.9 | 1.68 |

## Time to build 50,000 rows on one goroutine

| Set | Rows | float32 | Bytes over float32 |
|---|---|---|---|
| sift-128 | 50000 | 5.7 s | 0.866 (0.855 to 0.984) |
| laion-clip-512 | 50000 | 15.1 s | 0.502 (0.464 to 0.510) |
| ccnews-nomic-768 | 50000 | 29.2 s | 0.374 (0.367 to 0.393) |
| landmark-dino-768 | 50000 | 24.3 s | 0.377 (0.361 to 0.393) |
| agnews-mxbai-1024 | 50000 | 37.6 s | 0.353 (0.339 to 0.364) |
| simplewiki-openai-1536 | 50000 | 56.8 s | 0.290 (0.285 to 0.296) |
| simplewiki-openai-3072 | 50000 | 123.1 s | 0.293 (0.265 to 0.312) |

