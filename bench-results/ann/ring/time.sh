#!/bin/bash
# time.sh SETS DIR: times 711660e and the ring in turns, as ../near-copies/time.sh
# does, with nothing else running. DIR takes a few GB of files.
#   time.txt      builds on one goroutine of the first 20,000 rows of each set and of
#                 49,900 rows in groups, by the time of the CPU, three sets at once:
#                 55 rounds on the sets that may take 1.05 times as long at most, 15
#                 on the others, also on two where 711660e loses most rows by inner
#                 product: 10,000 around one, and 20,000 whose lengths span a factor
#                 of 10. Builds on 4 goroutines and searches of 100,000 rows, 15
#                 rounds each, and repairs of 50,000, 25 of each version, and of the
#                 million of sift, 5
#   slowest.txt   every Insert into a Mutable, five runs of each version, the two at
#                 once on two CPUs each
#   onehot.txt    the same on the rows of TestFullLists of D054
#   open.txt      View and ReadMutable of 1,000,000 rows of sift and of 499,000 in
#                 groups, in files that 711660e wrote
cd "$(dirname "$0")"
sets=$1 dir=$2
near=../near-copies/near
mkdir -p parts "$dir"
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
searches() {
	for s in sift:l2 glove:ip titles:cosine; do
		$near-base.bin -workers 4 -dir "$sets/${s%:*}" -metric "${s#*:}" -rows 100000 -file "$dir/speed" saved 2> /dev/null >&2
		pin="taskset -c 1" turns 15 -dir "$sets/${s%:*}" -metric "${s#*:}" -rows 100000 -queries 1000 -ef 40,160 -file "$dir/speed" speed
	done
}
once time-search.tsv searches
for c in "16 200" "32 500"; do
	read -r m efc <<< "$c"
	for run in 1 2 3 4 5; do
		once "slowest-base-$m-$run.txt" taskset -c 0,1 $near-base.bin -name base -m "$m" -efc "$efc" slowest 2> /dev/null &
		once "slowest-ring-$m-$run.txt" taskset -c 2,3 $near-ring.bin -name ring -m "$m" -efc "$efc" slowest 2> /dev/null
		wait
	done
done
onehot() { turns 5 onehot; }
once onehot.txt onehot
opens() {
	$near-base.bin -workers 4 -dir "$sets/sift" -metric l2 -file "$dir/sift" saved 2> /dev/null >&2
	turns 2 -dir "$sets/sift" -metric l2 -file "$dir/sift" opens
	$near-base.bin -workers 4 -file "$dir/groups" saved 2> /dev/null >&2
	turns 2 -file "$dir/groups" opens
}
once open.txt opens
python3 times.py
