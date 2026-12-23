# Searches and writes beside a save (D025)

What `Mutable.WriteTo` costs the searches and writes beside it, with the code of 239dcab, which copied the whole index first, and with the code of the commit that adds this directory, which copies the links and the slots' state and writes the rows from the index.

Machine: a cloud machine with 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.10GHz", 16.1 GB, Linux 6.18.44-fc-v5705, go1.27.5, GOMAXPROCS 4. The load average over 1 minute was 1.6 to 2.4 before each of the three runs, most of it from builds and runs before.

The index: 100,000 rows of 384 values from `ann.Synth` in 125,000 slots, M 16, efConstruction 200, a file of 210,321,507 bytes. Two goroutines search at `ef` 100 without pause. Each save goes to a file on the disk and is synced. Half of the saves have a goroutine beside them that deletes a row and inserts another over and over. From run 2 on, a round without a save, as long as the last save, stands before each save for comparison. The codes alternate, three processes each per run.

| Code | Rounds | Writes held, ms | Save, ms | Allocated, MB | Longest search of a round: median, highest, ms | Rounds with a search over 8 ms |
|---|---|---|---|---|---|---|
| 239dcab | 96 saves | 25 to 227 | 333 to 571 | 210 | 4.0, 213.6 | 18 |
| 239dcab | 48 without | | | | 1.1, 6.1 | 0 |
| this commit | 144 saves | 3 to 20 | 288 to 382 | 18 | 3.6, 8.5 | 3 |
| this commit | 96 without | | | | 1.2, 7.5 | 0 |

"Writes held" is the time until `WriteTo` begins to write: until then inserts and deletes wait.

`parts` in run 3 is this commit with the links copied 65,536 at a time, to see whether the copy in one piece causes the searches over 8 ms that are left. It does not: 1 of 48 saves had one, of 8.5 ms.

`runs.tsv` has a line per round. Commands, on 2026-12-23 from 05:38 to 05:44 UTC, with the binary `before` built from this `main.go` with `replace` directives that point at a checkout of 239dcab:

```bash
(cd ../mutable-load && go build -o /tmp/mutableload .) && /tmp/mutableload -make 100000 -dim 384 -slots 125000 -file /tmp/a.idx
go build -o after .
for i in 1 2 3; do for c in before after; do ./$c -file /tmp/a.idx -code $c -saves 8; done; done
```
