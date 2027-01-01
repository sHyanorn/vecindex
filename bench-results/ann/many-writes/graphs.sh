#!/bin/bash
# graphs.sh SETS ANNBENCH_BEFORE ANNBENCH_AFTER: both build the graph of each dataset directory in
# SETS on one core, as annbench build does, and the SHA-256 of the files are put side by side.
set -e
for d in "$1"/*/; do
	for b in "$2" "$3"; do
		g=$(mktemp -p "$d")
		"$b" build -dir "$d" -m 16 -efc 200 -graph "$g" | grep -o '"graph_sha256":"[0-9a-f]*"' | cut -d'"' -f4
		rm -f "$g"
	done | paste - - | while read -r before after; do
		[ "$before" = "$after" ] && same=same || same=DIFFERENT
		echo "$(basename "$d") $before $after $same"
	done &
done
wait
