#!/bin/bash
# time.sh SETS DIR: times 711660e and the ring in turns, as ../near-copies/time.sh
# does, with nothing else running. DIR takes a few GB of files.
#   time.txt      builds on one goroutine of the first 20,000 rows of each set and of
#                 49,900 rows in groups, by the time of the CPU, three sets at once:
#                 55 rounds on the sets that may take 1.05 times as long at most, 15
#                 on the others, also on two where 711660e loses most rows by inner
#                 product: 10,000 around one, and 20,000 whose lengths span a factor
#                 of 10. Builds on 4 goroutines, 15 rounds, and repairs of 50,000, 25 of each version, and of the
#                 million of sift, 5
cd "$(dirname "$0")"
sets=$1 dir=$2
near=../near-copies/near
mkdir -p parts "$dir"
./load.sh "before the builds"
turns() { # turns ROUNDS ARGUMENT...
	local round v
	for ((round = 0; round < $1; round++)); do
		for v in $([ $((round % 2)) = 0 ] && echo base ring || echo ring base); do $pin $near-$v.bin -name $v "${@:2}" 2> /dev/null; done
	done
}
build() { # build ROUNDS WORKERS SET
	if [ "${3#*:}" = "$3" ]; then turns "$1" -workers "$2" -only "$3" timed; else turns "$1" -workers "$2" -dir "$sets/${3%:*}" -metric "${3#*:}" -rows 20000 timed; fi
}
three() { # three FILE ROUNDS SET SET [SET]
	[ ! -s "parts/$1.tsv" ] || return
	for ((i = 0; i < $# - 2; i++)); do (pin="taskset -c $i" build "$2" 1 "${@:3+i:1}") & done > "parts/$1.tmp"
	wait
	mv "parts/$1.tmp" "parts/$1.tsv"
}
once() { # once FILE COMMAND...: unless it is there
	[ -s "parts/$1" ] || { "${@:2}" > "parts/$1.tmp" && mv "parts/$1.tmp" "parts/$1"; }
}
three time-55 55 sift:l2 glove:ip yandex:cosine
three time-15 15 nytimes:ip titles:cosine groups
three time-lost 15 center lengths
four() { for s in sift:l2 glove:ip titles:cosine groups; do build 15 4 "$s" | sed 's/\t/ on 4 goroutines\t/'; done; }
once time-4.tsv four
repairs() {
	for s in sift:l2 glove:ip titles:cosine; do
		$near-base.bin -workers 4 -dir "$sets/${s%:*}" -metric "${s#*:}" -rows 50000 -file "$dir/pending" pending 2> /dev/null
		turns 5 -file "$dir/pending" repairs | sed "s/pending/${s%:*}/"
	done
}
once time-repair.tsv repairs
million() {
	$near-base.bin -workers 4 -dir "$sets/sift" -metric l2 -file "$dir/pending" pending 2> /dev/null
	turns 5 -file "$dir/pending" repairs | sed "s/pending/sift-1M/"
}
once time-million.tsv million
./load.sh "after the repairs"
python3 times.py
