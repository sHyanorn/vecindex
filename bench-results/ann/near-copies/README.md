# Rows nearly equal (D053)

What groups of nearly equal rows do to an index, and which change keeps their rows from being lost. D053 fixes the rule that chooses between the changes.

- `groups.txt`: the groups of [copies](../copies) near.txt, and larger ones. `real.txt`: 100,000 rows each of five sets, of which `titles` are product titles with many variants. `churn.txt`: ten rounds of deletes and inserts in a `Mutable`.
- `why.txt`: which rule removed the last link to each lost row, on graphs from 60 rows up. `trace.diff` makes the library tell.
- A row is lost if none of 20 searches with `ef` at the number of rows returns it. A hit is right if it scores no lower than the tenth best row to the bit, so a near copy of a right row does not count.
- The files named after a change, `*.diff`, are against 711660e.

`prepare.sh` builds the program with a version of the library, `run.sh` runs it, and `compare.py` compares recall at the same number of distances. `titles.py` names the files of the titles.
