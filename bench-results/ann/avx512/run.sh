#!/bin/bash
# run.sh BIN DATA GRAPHS CPU: the duels of runs.txt, over the programs that
# build.sh made for fb9911d, 4f985e4 and e910381. README.md names the sets
# and the graphs.
set -e
cd "$(dirname "$0")"
bin=$1 data=$2 graphs=$3 cpu=$4

# duel TITLE SET SPACE ROUNDS vecindex's GRAPH and EF [hnswlib's GRAPH and EF]
duel() {
	local v="$data/$2 $graphs/$5 $3: $6 1" h="$data/$2 $graphs/$7 $3 time: $8 1" hnswlib=()
	[ -z "$7" ] || hnswlib=("hnswlib-native*=$bin/hnswlib-native $h" "hnswlib-avx2=$bin/hnswlib-avx2 $h")
	echo
	echo "$1"
	python3 duel.py "$cpu" "$4" "fb9911d=$bin/vecindex-fb9911d $v" "4f985e4=$bin/vecindex-4f985e4 $v" "e910381=$bin/vecindex-e910381 $v" \
		"e910381, AVX2=env GODEBUG=cpu.avx512f=off $bin/vecindex-e910381 $v" "${hnswlib[@]}"
}
date -u
grep -m1 'model name' /proc/cpuinfo
duel "yandex, 5,000 rows, 4 MB, M 16, ef 80" y5k angular 60 y5k-v16 80
duel "yandex, 50,000 rows, 40 MB, M 16, ef 80" y50k angular 40 y50k-v16 80
duel "yandex, 100,000 rows, 80 MB, M 16, ef 80" y100k angular 30 y100k-v16 80
duel "nytimes, 297 MB, M 16, ef 120" nytimes-256-angular-1k angular 16 nytimes-256-angular-vecindex-m16 120 nytimes-256-angular-hnswlib-m16 120
duel "sift by L2, 512 MB, M 32, ef 40" sift-128-euclidean-1k euclidean 24 sift-128-euclidean-vecindex-m32 40 sift-128-euclidean-hnswlib-m32 40
duel "yandex, 800 MB, M 16, ef 80, recall 0.90" yandex-200-cosine angular 16 vecindex-m16 80 hnswlib-m16 80
duel "yandex, 800 MB, M 32, recall 0.95: vecindex ef 84, hnswlib ef 80" yandex-200-cosine angular 16 vecindex-m32 84 hnswlib-m32 80
duel "yandex, 800 MB, M 32, as S4 reads it: vecindex ef 120, hnswlib ef 80" yandex-200-cosine angular 16 vecindex-m32 120 hnswlib-m32 80
date -u
