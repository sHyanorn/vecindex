#!/bin/bash
# files.sh A B: each version opens the files that the other wrote.
cd "$(dirname "$0")"
for pair in "$1 $2" "$2 $1"; do
	read -r from to <<< "$pair"
	d=$(mktemp -d)
	"./near-$from.bin" -name "$from" -dir "$d" save 2> /dev/null
	"./near-$to.bin" -name "$to" -dir "$d" open
	rm -r "$d"
done > files.txt
