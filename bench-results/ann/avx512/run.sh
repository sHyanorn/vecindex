#!/bin/bash
# run.sh BIN DATA GRAPHS OUT [PART...]: the figures of README.md, over the
# programs that build.sh made for fb9911d, c05246c and a085513. OUT gets
# runs.txt, passes.tsv with every pass, and same.txt. The parts are same,
# small, large, codes and load, all unless named. README.md names the sets
# and the graphs.
set -e
cd "$(dirname "$0")"
bin=$1 data=$2 graphs=$3 out=$4
shift 4
new=a085513

# duel TITLE CPUS LAUNCHES ROUNDS SET SPACE vecindex's GRAPH and EF [hnswlib's GRAPH and EF]
duel() {
	local v="$data/$5 $graphs/$7 $6: $8 1" h="$data/$5 $graphs/$9 $6 time: ${10} 1" hnswlib=()
	[ -z "$9" ] || hnswlib=("hnswlib-native*=$bin/hnswlib-native $h" "hnswlib-avx2=$bin/hnswlib-avx2 $h")
	python3 duel.py "$out/passes.tsv" "$1" "$2" "$3" "$4" "fb9911d=$bin/vecindex-fb9911d $v" "c05246c=$bin/vecindex-c05246c $v" "$new=$bin/vecindex-$new $v" \
		"$new, AVX2=env GODEBUG=cpu.avx512f=off $bin/vecindex-$new $v" "${hnswlib[@]}" >> "$out/runs.txt"
}

# same SET SPACE GRAPH EF...: recall, distances per query and a checksum of
# all hits, IDs and scores, of each commit and of the last with AVX2 and Go.
same() {
	local set=$1 space=$2 graph=$3 ef
	shift 3
	for ef in "$@"; do echo "$ef 1"; done > "$out/efs"
	for run in "- count-fb9911d" "- count-c05246c" "- count-$new" "cpu.avx512f=off count-$new" "cpu.avx2=off count-$new"; do
		GODEBUG=${run% *} "$bin/${run#* }" "$data/$set" "$graphs/$graph" "$space" < "$out/efs" 2> /dev/null | awk -v r="$run" 'NF == 6 { print r, $1, $2, $4, $6 }' > "$out/one"
		awk -v s="$set $space $graph" '{ print s, "|", $0 }' "$out/one"
		cut -d' ' -f3- "$out/one" > "$out/now"
		if [ "$run" = "- count-fb9911d" ]; then mv "$out/now" "$out/first"; else cmp -s "$out/now" "$out/first" && echo "    equal to fb9911d" || echo "    DIFFERS from fb9911d"; fi
	done
	rm -f "$out"/{efs,one,now,first}
}

parts=" ${*:-same small large codes load} "
if [[ $parts == *" same "* ]]; then
	{
		same yandex-200-cosine angular vecindex-m32 40 84 200
		same glove-100-angular-1k angular glove-100-angular-vecindex-m16 40 200
		same sift-128-euclidean-1k euclidean sift-128-euclidean-vecindex-m32 20 40 120
		same nytimes-256-angular-1k angular nytimes-256-angular-vecindex-m16 40 120
		same yandex-200-cosine codes vecindex-m16 80 200
		same y5k angular y5k-v16 80
		same y50k angular y50k-v16 80
	} > "$out/same.txt"
fi
if [[ $parts == *" small "* ]]; then
	duel "yandex, 1,000 rows, 0.8 MB, M 16, ef 80" 1 10 30 y1k angular y1k-v16 80
	duel "yandex, 5,000 rows, 4 MB, M 16, ef 80" 1 10 20 y5k angular y5k-v16 80
	duel "yandex, 20,000 rows, 16 MB, M 16, ef 80" 1 10 14 y20k angular y20k-v16 80
	duel "yandex, 50,000 rows, 40 MB, M 16, ef 80" 1 5 16 y50k angular y50k-v16 80
	duel "yandex, 100,000 rows, 80 MB, M 16, ef 80" 1 5 14 y100k angular y100k-v16 80
fi
if [[ $parts == *" large "* ]]; then
	duel "nytimes, 297 MB, M 16, ef 120" 1 3 6 nytimes-256-angular-1k angular nytimes-256-angular-vecindex-m16 120 nytimes-256-angular-hnswlib-m16 120
	duel "glove, 473 MB, M 16, ef 200" 1 3 6 glove-100-angular-1k angular glove-100-angular-vecindex-m16 200 glove-100-angular-hnswlib-m16 200
	duel "sift by L2, 512 MB, M 32, ef 40" 1 3 10 sift-128-euclidean-1k euclidean sift-128-euclidean-vecindex-m32 40 sift-128-euclidean-hnswlib-m32 40
	duel "yandex, 800 MB, M 16, ef 80, recall 0.90" 1 3 8 yandex-200-cosine angular vecindex-m16 80 hnswlib-m16 80
	duel "yandex, 800 MB, M 32, recall 0.95: vecindex ef 84, hnswlib ef 80" 1 3 8 yandex-200-cosine angular vecindex-m32 84 hnswlib-m32 80
	duel "yandex, 800 MB, M 32, as S4 reads it: vecindex ef 120, hnswlib ef 80" 1 3 6 yandex-200-cosine angular vecindex-m32 120 hnswlib-m32 80
fi
if [[ $parts == *" codes "* ]]; then
	duel "yandex by int8 codes, 200 MB, M 16, ef 80" 1 2 10 yandex-200-cosine codes vecindex-m16 80
fi
if [[ $parts == *" load "* ]]; then
	duel "4 CPUs at once: sift by L2, M 32, ef 40" 0-3 2 20 sift-128-euclidean-1k euclidean sift-128-euclidean-vecindex-m32 40
	duel "4 CPUs at once: yandex, M 16, ef 80" 0-3 2 16 yandex-200-cosine angular vecindex-m16 80
	duel "4 CPUs at once: yandex, 5,000 rows, M 16, ef 80" 0-3 4 30 y5k angular y5k-v16 80
fi
