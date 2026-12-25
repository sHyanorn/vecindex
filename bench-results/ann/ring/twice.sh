#!/bin/bash
# twice.sh: a027ef5 can write a link twice where EfConstruction is below 16, and
# detour-mended does not. Writes twice.txt.
cd "$(dirname "$0")/../near-copies"
./prepare.sh a027ef5 a027ef5
./prepare.sh detour-mended 711660e detour-mended.diff
for v in a027ef5 detour-mended; do "./near-$v.bin" -name "$v" twice & done > ../ring/twice.txt
wait
sort -t "$(printf '\t')" -k2,2 -s -o ../ring/twice.txt ../ring/twice.txt
