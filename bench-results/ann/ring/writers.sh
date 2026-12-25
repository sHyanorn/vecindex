#!/bin/bash
# writers.sh: the count of writers.txt 20 times over for b1694db and the ring, since
# the order in which 4 goroutines insert differs from run to run. near-b1694db.bin is
# of ../near-copies/prepare.sh. Writes writers-again.txt.
cd "$(dirname "$0")/../near-copies"
for run in {1..20}; do for v in b1694db ring; do ./near-$v.bin -name $v writers 2> /dev/null | grep filter; done; done | sort | uniq -c > ../ring/writers-again.txt
