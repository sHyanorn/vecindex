#!/bin/bash
# run.sh DIR: runs every measurement of README.md after prepare.sh, with the
# files that complaints.py reads in DIR and numpy and hnswlib 0.8.0 in the
# python3 on the PATH.
set -e
cd "$(dirname "$0")"
python3 complaints.py "$1"
for m in groups near back flip; do ./copies.bin $m > $m.txt; done
./copies.bin -dir "$1/complaints" complaints > complaints.txt
./copies.bin -dir "$1" write
{
	for s in 34 100 300 10-0.001 34-0.001 100-0.001 300-1e-06 300-0.0001 300-0.001 300-0.01 300-0.1; do python3 peers.py "$1" "$s" l2 100 1000; done
	python3 peers.py "$1" complaints ip 40 100 400 1000
} > hnswlib.txt
for m in speed chain filter; do ./copies.bin $m > $m.txt; done # with nothing else running
./copies.bin -dir "$1/complaints" cost > cost.txt
./copies.bin -dir "$1/complaints" mend > mend.txt
