#!/bin/bash
# costs.sh SETS DIR: what opening, searches and repairs cost by 711660e and by the
# ring in turns, for D058, with nothing else running. 711660e writes the files, 7 GB
# in DIR, in half an hour; the runs take another. Writes costs.txt.
cd "$(dirname "$0")"
sets=$1 dir=$2
near=../near-copies/near
mkdir -p parts/costs "$dir/costs" "$dir/speed"
make() { $near-base.bin -name base "$@" 2> /dev/null; }
if [ ! -e "$dir/made" ]; then
	make -draw 58 -keep "$dir/costs" onehot &
	make -draw 58 -keep "$dir/costs" slowest &
	make -draw 58 -keep "$dir/costs" -m 32 -efc 500 slowest &
	for s in lengths-500000-16 around-100000-128; do make -only $s -keep "$dir/costs" saved; done &
	wait
	make -workers 4 -keep "$dir/costs" saved
	make -workers 4 -dir "$sets/sift" -metric l2 -keep "$dir/costs" saved
	for s in random-100000-64 random-100000-128; do make -workers 4 -only $s -file "$dir/speed/$s" saved; done
	for s in sift:l2 glove:ip titles:cosine; do make -workers 4 -dir "$sets/${s%:*}" -metric "${s#*:}" -rows 100000 -file "$dir/speed/${s%:*}" saved; done
	touch "$dir/made"
fi > parts/costs/made.txt
queries() { taskset -c 1 $near-$v.bin -name $v -ef 40,160 "$@" queries 2> /dev/null; }
./load.sh "before the costs"
for run in {1..15}; do
	for v in $([ $((run % 2)) = 0 ] && echo base ring || echo ring base); do
		out=parts/costs/queries-$v-$run.txt
		[ -s "$out" ] || {
			for s in sift:l2 glove:ip titles:cosine; do queries -dir "$sets/${s%:*}" -metric "${s#*:}" -rows 100000 -file "$dir/speed/${s%:*}"; done
			for s in random-100000-64 random-100000-128; do queries -only $s -file "$dir/speed/$s"; done
		} > "$out"
		out=parts/costs/costs-$v-$run.txt
		[ $run -gt 10 ] || [ -s "$out" ] || $near-$v.bin -name $v -keep "$dir/costs" costs > "$out"
	done
done
./load.sh "after the costs"
python3 costs.py > costs.txt
