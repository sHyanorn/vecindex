#!/bin/bash
# load.sh WHEN: adds to load.txt what the machine does in 20 seconds by itself.
cd "$(dirname "$0")"
read -r _ -a a < /proc/stat
sleep 20
read -r _ -a b < /proc/stat
all=0
for i in 0 1 2 3 4 5 6 7; do d[i]=$((b[i] - a[i])) all=$((all + d[i])); done
echo "$(date -u +%FT%TZ)	$1	idle $((1000 * (d[3] + d[4]) / all)) in 1,000	stolen by the host $((1000 * d[7] / all)) in 1,000	load $(cut -d' ' -f1-3 /proc/loadavg)" >> load.txt
