#!/bin/bash
# copies.sh: of one row and 10,000 near copies of it, 384 values by Cosine, those that
# a search for themselves misses, by the size of its result list. Writes copies.txt.
cd "$(dirname "$0")/../near-copies"
for v in base ring; do ./near-$v.bin -name $v -only copies-10001-384 -ef 100,2000,10001 selves 2> /dev/null; done > ../ring/copies.txt
