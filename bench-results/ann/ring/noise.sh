#!/bin/bash
# noise.sh: runs 711660e, near-base.bin of ../near-copies/prepare.sh, with two
# draws of the levels, and writes noise.txt.
cd "$(dirname "$0")/../near-copies"
mkdir -p parts
for l in 0 100; do for s in lengths-16 lengths-32 lengths-64 around-0.15 around-0.3; do for h in 1,2,3,4,5 6,7,8,9,10; do echo "$l $s $h"; done; done; done |
	xargs -P 4 -L 1 bash -c 'o=parts/noise-$1-$2-$0.txt; [ -s "$o" ] || { ./near-base.bin -name "base+$0" -only "$1" -seeds "$2" -levels "$0" uneven 2> /dev/null > "$o.part" && mv "$o.part" "$o"; }'
cd ../ring && python3 noise.py > noise.txt
