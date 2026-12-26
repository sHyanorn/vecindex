#!/bin/bash
# beside.sh: how often a search beside an insert misses a row that the next one finds,
# by 711660e and the ring, 400 indexes for each M. Writes beside.txt.
cd "$(dirname "$0")/../near-copies"
for v in base ring; do ./near-$v.bin -name $v -queries 400 beside; done > ../ring/beside.txt
