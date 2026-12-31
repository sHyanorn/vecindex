# A Put of one document beside 0.12.0

The changelog of 0.13.0 said that a `Put` of one document takes as long as before. A user measured about 1.2 times as long. This directory measures it, and two more things that the user asked about.

## What is measured, and the rules, written before the first figure

The documents are the consumer complaints of [store](../store), vectors of 384 values by `Cosine`. `more.py` takes more of the same file for the largest store, and the rows of sift from [fill](../fill) are beside them, 128 values by `L2`. v0.12.0 and the checked out version take turns, each run is a process of its own, and nothing else runs meanwhile.

1. **A `Put` of one document.** 1,500 of them, one after the other, into a store that v0.12.0 wrote and closed, as after an upgrade: new documents, documents in place of others, and new ones while two goroutines search. Stores of 20,000, 100,000 and as many documents as the file gives, on 1 and 4 cores, beside searches on 2 and 4, over six rounds. New documents go into a store that the new version filled itself, too.
   - What counts is the ratio of the medians, and of the 99th percentiles, within a round. Told are the median of the six ratios and the lowest and the highest.
   - "As long as before" stays only if each median of ratios is at most 1.05. Otherwise the documents name the range of them.
2. **Waste in `place`.** A change is proposed if it takes at most 20 lines, leaves graphs, files, hits and hashes as they are, and brings the median `Put` of new documents at 100,000 on one core to at most 0.95 times in each of six rounds.
3. **Rows that a search for themselves misses**, without a filter, for ten hits, at `ef` 200, 1,000, 4,000 and a sixteenth of the documents, where a store compares the query with all. A common row is one without another above cosine 0.95.
   - The advice to users is the smallest of these `ef` at which at most 1 common row in 50,000 is missed in the store of 100,000. It is picked from the stores of 20,000 and 100,000 and then checked on the largest and on sift, which do not change it. If it fails there, that is told.
4. **Filling on 2 cores**, 1,000 documents in each `Put`, over three rounds: the ratio of the seconds, and of those of all cores.

**Picked by 3 on 2026-12-31, before the vectors of the largest store were made: `ef` 1,000.** Of 100,000 documents it misses 1 common one, for 23 at the default of 200, and of 20,000 none (`self.tsv`). A sixteenth of the documents misses none, since it compares the query with all.
