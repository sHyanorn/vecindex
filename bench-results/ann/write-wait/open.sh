#!/bin/bash
# open.sh DATA WORK BEFORE AFTER: how long Open takes for the store a1000, and the heap in
# use after it, five rounds in turns.
for round in 1 2 3 4 5; do
	echo "before: $("$3" -data "$1" -dir "$2/a1000" -step open)"
	echo "after: $("$4" -data "$1" -dir "$2/a1000" -step open)"
done
