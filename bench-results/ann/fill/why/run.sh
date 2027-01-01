#!/bin/bash
# run.sh DATA WORK: fills an index with the rows of rows.py in DATA by four versions and five
# seeds, and writes to WORK/out what searches find and how many distances they compute.
# old is d01e366 and new a34e308. plain is new with its places from a search at ef 64, and
# serial new where each row sees the places of those before it. 75 minutes.
set -e
here=$(cd "$(dirname "$0")" && pwd)
data=$(realpath "$1") work=$(realpath "$2")
mkdir -p "$work/out"
for t in "old d01e366" "new a34e308"; do
	set -- $t
	mkdir "$work/$1" "$work/$1-main"
	git -C "$(git -C "$here" rev-parse --show-toplevel)" archive "$2" | tar x -C "$work/$1"
	patch -s -d "$work/$1" -p1 <"$here/$1.diff"
	cp "$here/main.go.txt" "$work/$1-main/main.go"
	printf 'module why\n\ngo 1.27.3\n\nrequire github.com/sHyanorn/vecindex v0.0.0\n\nreplace github.com/sHyanorn/vecindex => %s\n' "$work/$1" >"$work/$1-main/go.mod"
	(cd "$work/$1-main" && go mod tidy && go build -o "$work/$1-why" .)
done
for seed in ${SEEDS:-1 2 3 4 5}; do
	args="$data 768 2 ${ROWS:-200000} $seed"
	"$work/old-why" "$work/out/old-$seed" $args
	"$work/new-why" "$work/out/new-$seed" $args
	PLAIN=1 "$work/new-why" "$work/out/plain-$seed" $args
	SERIAL=1 "$work/new-why" "$work/out/serial-$seed" $args
done
