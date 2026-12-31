#!/bin/bash
# rounds.sh: churn.txt's rows that searches miss after ten rounds, on 12 other draws of
# the groups, by the ring. Writes rounds.txt.
cd "$(dirname "$0")/../near-copies"
one() { ./near-ring.bin -name "ring, draw $1" -draw "$1" churn 2> /dev/null | grep "10 rounds, ef"; }
export -f one
seq 12 | xargs -P 4 -I {} bash -c 'one {}' | sort -V > ../ring/rounds.txt
