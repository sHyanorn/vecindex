# One row amid all others

A row that is nearer to most others than these are to each other can hide most of them. `main.go` builds indexes of 20,000 made-up rows of 64 values and length one, with one such row at five places or without it, and searches for each other row by its own vector.

- Rows that point "any way" have cosines of about 0 with each other.
- Those that go "one way" are each 0.8 of one direction and 0.6 of their own, with cosines of about 0.64.
- In "groups" two rows of a group have cosines of about 0.64, and two of different groups about 0. "The 20 means" are those of 20 groups, added one after the other.

`runs.txt` has the counts for 0.13.0. The table gives how many rows a search for themselves did not find at `ef` 200, and recall@10 over 500 other queries, both without the added rows and as the mean of three seeds:

| Rows | By | The row | without it | first | first, then deleted | 101st | 1,001st | 10,001st | last |
|---|---|---|---|---|---|---|---|---|---|
| any way | `L2` | zeros | 0, 0.95 | 92.6%, 0.03 | 92.4%, 0.03 | 88.0%, 0.05 | 72.4%, 0.12 | 8.4%, 0.71 | 0, 0.95 |
| any way | `L2` | a tenth as long | 0, 0.95 | 89.4%, 0.05 | 89.5%, 0.05 | 83.8%, 0.06 | 69.1%, 0.14 | 5.7%, 0.73 | 0, 0.95 |
| one way | `L2` | mean | 0, 0.96 | 91.0%, 0.04 | 91.0%, 0.04 | 85.4%, 0.06 | 70.6%, 0.13 | 5.9%, 0.74 | 0, 0.96 |
| one way | `Cosine` | mean | 0, 0.96 | 68.0%, 0.16 | 61.8%, 0.17 | 57.4%, 0.22 | 31.2%, 0.39 | 0.6%, 0.82 | 0, 0.96 |
| any way | `InnerProduct` | zeros | 0, 0.95 | 0, 0.95 | 0, 0.95 | 0, 0.95 | 0, 0.95 | 0, 0.95 | 0, 0.95 |
| one way | `InnerProduct` | mean | 0, 0.96 | 0, 0.96 | 0, 0.96 | 0, 0.96 | 0, 0.96 | 0, 0.96 | 0, 0.96 |
| one way | `L2` | zeros | 0, 0.96 | 0, 0.96 | 0, 0.96 | 0, 0.96 | 0, 0.96 | 0, 0.96 | 0, 0.96 |
| 1,000 groups | `L2` | zeros | 0, 1.00 | 33.8%, 0.54 | 17.2%, 0.65 | 19.5%, 0.69 | 0.7%, 0.93 | 0, 1.00 | 0, 1.00 |
| 20 groups | `L2` | the 20 means | 0, 1.00 | 65.2%, 0.41 | 69.2%, 0.39 | 65.1%, 0.42 | 61.9%, 0.45 | 0, 0.84 | 0, 1.00 |
| 20 groups | `Cosine` | the 20 means | 0, 1.00 | 31.2%, 0.59 | 32.2%, 0.58 | 31.2%, 0.59 | 26.3%, 0.61 | 0.2%, 0.86 | 0, 1.00 |

- **Why.** A new row takes its links from the candidates, the nearest first, and leaves out each that is nearer to a link it has than to itself. With the added row among them that is nearly all but the near neighbors. So most rows keep a link to the added row, which has room for 32, and few to each other.
- **When.** Zeros are at distance 1 from a row of length one, and two such rows are nearer than that if their cosine is above 0.5. So zeros do nothing among the rows that go one way. Near neighbors do not help: with 1,000 groups each row has about 20, and the links between the groups are missing.
- **Larger `ef`.** At 1,000 searches find nearly all rows of the 20 groups. In the other sets that are harmed they still miss up to 92%.
- **Deleting the row** and a repair bring hardly any back where rows point any way, and a part in some other sets. An index built without it has the figures of the column "without it".
- **0.12.0** makes the same graph and misses more with the row first, but for the means of 20 groups by `L2` (`runs-v0.12.0.txt`).

The index is built by `Build` on one goroutine, with M 16 and `EfConstruction` 200.

```bash
go run . > runs.txt
```

It takes about 20 minutes on 4 CPUs, with go1.27.5.
