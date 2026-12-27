# What a graph by inner product misses

No figures yet. This page was written before the first of them, and says what is measured.

A second reader found that over llama-128 a graph by `InnerProduct` finds 0.08 of the ten nearest at `ef` 200, and over yi-128 0.27. Three questions follow: on which vectors this happens, whether hnswlib and FAISS do better, and what a user can do today.

## The sets

Each has the first 1,000 queries of its source, or 1,000 drawn at random with a fixed seed. Rows of zeros are left out.

| Set | Rows | From | Licence |
|---|---|---|---|
| llama-128, yi-128 | 256,921 and 187,843 rows of 128 values | [VIBE](https://huggingface.co/datasets/vector-index-bench/vibe) at 07b3878, by inner product | CC BY 4.0. They are keys and queries of the attention in two language models |
| msmarco-tasb-768 | 100,000 passages of MS MARCO, drawn at random, by `msmarco-distilbert-base-tas-b`. The queries are of its small dev set | [MS MARCO](https://microsoft.github.io/msmarco/), and the [model](https://huggingface.co/sentence-transformers/msmarco-distilbert-base-tas-b) at b12d935 | the texts for research that is not commercial, the model Apache 2.0 |
| msmarco-mpnet-768 | the same passages and queries by `multi-qa-mpnet-base-dot-v1` | the [model](https://huggingface.co/sentence-transformers/multi-qa-mpnet-base-dot-v1) at 17997f2 | its card names none |
| movielens-als-128 | the 59,047 films of MovieLens 25M, factored by ALS of `implicit` 0.7.3 with 128 factors and its defaults else, a rating as the confidence. The queries are users | a [copy](https://huggingface.co/datasets/terkyz/ML-25m) at f72c8b6, since the certificate of files.grouplens.org did not pass the check here. A second copy has the same SHA-256 | for research, not to be passed on, not commercial without permission |

`-unit` after a name means the same rows scaled to length 1, with the same queries. What is left of the misses there does not come from the lengths.

## What is measured

- **The sets**: the 1st and 99th percentile and the largest of the lengths, over the median. How far the queries are from the rows: the median of a query's cosine to its nearest row beside that of a row to its nearest other, and the median of Mahalanobis' distance to the rows, over that of rows. How many of the ten best by inner product are among the ten best by cosine, and how many rows the answers to all queries are.
- **Recall@10** without a tolerance: a hit counts if its inner product in float64 is at least the tenth best. At `ef` 80, 200, 400 and 2,560, M 16, `EfConstruction` 200, one goroutine.
- **Others**: hnswlib v0.9.0 and FAISS 1.16.0 in the same way. FAISS's `HNSW16` has 32 links a row on layer 0, as M 16 has in the other two. Its `HNSW32` has 64 and is told beside it.
- **0.12.0**, which is released next (814112b): the graphs by `InnerProduct` over llama-128 and movielens-als-128.
- **What a user can do**: search by `L2` or by `Cosine` with one more value, sqrt(max² - |x|²) after a row x and 0 after a query, or scan with `vec.Dot32Rows`. To scale the rows to one length is `-unit`, and its recall is of the order by cosine.
- **Times**: one thread, 200 queries a pass, each form at each `ef` and the scan in turns in random order, 10 rounds, with nothing else running. Told are the median and the range of the ratio to the scan of the same round.

`run.sh` runs it, with `bench/cmd/inner` and `bench/py/inner*.py`.
