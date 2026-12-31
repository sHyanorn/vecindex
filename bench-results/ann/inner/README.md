# What a graph by inner product misses

A graph by `InnerProduct` misses most of the best rows on two of five sets, and finds 0.976 to 0.996 of them at `ef` 200 on the other three. The two are llama-128 and yi-128, keys and queries of the attention in language models. hnswlib and FAISS miss about as many there or more, and so does 0.12.0. The three are what people search by inner product: passages by two text models trained for the dot product, and the tracks of a recommender.

Recall@10 at `ef` 200, M 16:

| Set | vecindex | 0.12.0 | hnswlib | FAISS `HNSW16` | One more value, by `L2` |
|---|---|---|---|---|---|
| llama-128 | 0.080 | 0.070 | 0.067 | 0.050 | 0.658 |
| yi-128 | 0.271 | 0.243 | 0.241 | 0.168 | 0.748 |
| msmarco-tasb-768 | 0.976 | 0.976 | 0.975 | 0.979 | 0.927 |
| msmarco-mpnet-768 | 0.983 | 0.983 | 0.983 | 0.986 | 0.980 |
| yambda-als-128 | 0.996 | 0.996 | 0.996 | 0.995 | 0.969 |

[tables.md](tables.md) has all figures. The column vecindex was measured on code that comes after 0.13.0. 0.13.0 finds the same by `InnerProduct` over llama-128 and yi-128 at each `ef`, to four digits ([0.13.0.tsv](0.13.0.tsv), at 696435f on 2026-12-31). It was not run on the other three.

- **It comes from the distance that a graph links and searches by.** One more value keeps the rows and the answers and changes that distance alone, and llama-128 goes from 0.080 to 0.658 at `ef` 200 and to 0.983 at 2,560.
- **The lengths alone do not tell which set it hits.** Those of llama-128 lie between 0.77 and 1.14 times the median, from the 1st to the 99th percentile, and those of yambda-als-128 between 0.22 and 10.9.
- **What the two sets have in common** is queries that point away from all rows. The cosine of a query to its nearest row is 0.05 and 0.08 in the median, and 0.59 to 0.84 on the others. Five sets do not make this a rule, and why such queries fail was not looked into.
- **0.12.0 finds a little less than the version after it on the two sets**, over the same graphs to the byte. The later one also searches along the ring of D056.

## What a user can do

1. **Compare with a scan on queries of your own.** A scan by `vec.Dot32Rows` finds all, and at 100,000 to 257,000 rows it answers 38 to 113 queries a second on one thread.
2. **If the graph misses, add one more value and search by `L2` or `Cosine`**: sqrt(max² - |x|²) after each row x, max the largest length, and 0 after each query. With `ef` 2,560 that finds 0.98 on llama-128 and yi-128, at 4.4 and 3.5 times the queries of a scan. The two metrics find the same to 0.009.
3. **Do not add it where the graph finds enough.** On msmarco-tasb-768 it takes `ef` 400 for the 0.95 that `InnerProduct` nearly has at 80, which is 15 for 53 times the queries of a scan. On yambda-als-128 it finds 0.907 for 0.986 at `ef` 80.
4. **Scaling the rows to length 1 is another question**, since it ranks by the cosine. Of the ten best by inner product 0.14 to 0.84 are among the ten best by cosine on these sets.

## The sets

Each has the first 1,000 queries of its source, or 1,000 drawn at random with a fixed seed. Rows of zeros are left out.

| Set | Rows | From | Licence |
|---|---|---|---|
| llama-128, yi-128 | 256,921 and 187,843 rows of 128 values | [VIBE](https://huggingface.co/datasets/vector-index-bench/vibe) at 07b3878, by inner product | CC BY 4.0. They are keys and queries of the attention in two language models |
| msmarco-tasb-768 | 100,000 passages of MS MARCO, drawn at random, by `msmarco-distilbert-base-tas-b`. The queries are of its small dev set | [MS MARCO](https://microsoft.github.io/msmarco/), and the [model](https://huggingface.co/sentence-transformers/msmarco-distilbert-base-tas-b) at b12d935 | the texts for research that is not commercial, so the repository has figures alone. The model Apache 2.0 |
| msmarco-mpnet-768 | the same passages and queries by `multi-qa-mpnet-base-dot-v1` | the [model](https://huggingface.co/sentence-transformers/multi-qa-mpnet-base-dot-v1) at 17997f2 | its card names none |
| yambda-als-128 | the 200,000 tracks of Yambda-50M that the most users liked or played half of or more, factored by ALS of `implicit` 0.7.3 with 128 factors and its defaults else. A user and a track count once, as in the set's own benchmark. The queries are 1,000 users who have one of these tracks | [Yambda](https://huggingface.co/datasets/yandex/yambda) of Yandex at 4dcfdd3 | Apache 2.0 |

`-unit` after a name means the same rows scaled to length 1, with the same queries. What is left of the misses there does not come from the lengths.

## What is measured

- **The sets**: the 1st and 99th percentile and the largest of the lengths, over the median. How far the queries are from the rows: the median of a query's cosine to its nearest row beside that of a row to its nearest other, and the median of Mahalanobis' distance to the rows, over that of rows. How many of the ten best by inner product are among the ten best by cosine, and how many rows the answers to all queries are.
- **Recall@10** without a tolerance: a hit counts if its inner product in float64 is at least the tenth best. At `ef` 80, 200, 400 and 2,560, M 16, `EfConstruction` 200, one goroutine.
- **Others**: hnswlib v0.9.0 and FAISS 1.16.0 in the same way. FAISS's `HNSW16` has 32 links a row on layer 0, as M 16 has in the other two. Its `HNSW32` has 64 and is told beside it.
- **0.12.0** (814112b): the graphs by `InnerProduct` and by `L2` with one more value. Two sets were planned, and the other three were added once the figures of llama-128 were seen.
- **What a user can do**: search by `L2` or by `Cosine` with one more value, sqrt(max² - |x|²) after a row x and 0 after a query, or scan with `vec.Dot32Rows`. To scale the rows to one length is `-unit`, and its recall is of the order by cosine.
- **Times**: one thread, 200 queries a pass, each form at each `ef` and the scan in turns in random order, 10 rounds, with nothing else running. Told are the median and the range of the ratio to the scan of the same round.

`run.sh` runs it, with `bench/cmd/inner` and `bench/py/inner*.py`. Check out 139b882 or 86eb574 for it: from 0.16.0 on `Search` returns an error, and the program does not build with 0.12.0 any more.

## Notes

- Mahalanobis' distance counts the length of a query, on which the order by inner product does not depend. So read it beside the cosines.
- The times come from a shared machine, and single rounds lie up to 1.8 times from the median. A commit was pushed from it while the first set was timed.
- MovieLens 25M was measured first and left out, since its licence does not let it be passed on and only a copy could be loaded.
- The seconds of the builds in `recall.tsv` compare nothing. Four ran at once, some beside other work.
- Not looked at: more than 257,000 rows, a `Mutable`, filters, several threads, and M above 16 for vecindex.
