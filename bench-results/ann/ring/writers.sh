#!/bin/bash
# writers.sh: the count of writers.txt 20 times over for 3c8be8f and the ring, since
# the order in which 4 goroutines insert differs from run to run. near-3c8be8f.bin is
# of ../near-copies/prepare.sh. Writes writers-again.txt.
cd "$(dirname "$0")/../near-copies"
for run in {1..20}; do for v in 3c8be8f ring; do ./near-$v.bin -name $v writers 2> /dev/null | grep filter; done; done | sort | uniq -c > ../ring/writers-again.txt
