# Rows nearly equal (D053)

What groups of nearly equal rows do to an index, and which change keeps their rows from being lost. D053 fixes the rule that chooses between the changes.

- `groups.txt`: the groups of [copies](../copies) near.txt, and larger ones. `real.txt`: 100,000 rows each of five sets, of which `titles` are product titles with many variants. `churn.txt`: ten rounds of deletes and inserts in a `Mutable`.
- `why.txt`: which rule removed the last link to each lost row, on graphs from 60 rows up. `trace.diff` makes the library tell.
- A row is lost if none of 20 searches with `ef` at the number of rows returns it. A hit is right if it scores no lower than the tenth best row to the bit, so a near copy of a right row does not count.
- `seeds.txt`: 711660e with three seeds on the five sets, which shows how far recall moves by chance.
- `lengths.txt`: rows of any length by inner product. `center.txt`: 10,000 rows around one. `parallel.txt` and `writers.txt`: several goroutines. `hashes.txt`: which pinned graphs a change leaves as they are.
- The files named after a change, `*.diff`, are against 711660e. That of `detour` holds its tests too.

## Several goroutines

D053's rule says nothing of builds on several goroutines, which most users run. These lines were fixed on 2026-12-24 after the first counts of `fill-prune` on the groups had been seen, and after tests of `detour` that build on 4 goroutines had passed, but before anything below was measured. They do not take part in the rule.

- A build on 4 goroutines loses at most 4 in 10,000 rows of the groups, and so does a `Mutable` into which 4 goroutines insert while 2 search, counted when they are done.
- A build on 4 goroutines takes at most 1.05 times as long as with 711660e on sift, glove and yandex, and at most 1.25 times on the titles and the groups.

## Commands

`prepare.sh` builds the program with a version of the library, `run.sh` runs it, and `compare.py` compares recall at the same number of distances. `titles.py` names the files of the titles.
