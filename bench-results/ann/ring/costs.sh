#!/bin/bash
# costs.sh SETS DIR: what opening, searches and repairs cost by 711660e and by the
# ring in turns, for D058 to D060, with nothing else running. Searches are timed by the two
# programs of pair.sh: ring, with 711660e and the ring, and same, with 711660e twice.
# 711660e writes the files, 13 GB in DIR, in half an hour; the runs take another.
# Writes costs.txt.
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
if [ ! -e "$dir/made-second" ]; then # the inputs of D059, and searches where the lists lose more than 1%
	more() { make -workers 4 "$@" saved; }
	more -keep "$dir/costs" -only unit-50000-1536-500 -m 16 -efc 60
	more -keep "$dir/costs" -only unit-50000-1536-2000 -m 32 -efc 100
	more -keep "$dir/costs" -only tags-50000-1024-4 -m 16 -efc 100
	more -keep "$dir/costs" -only onehot-4000-4000 -metric ip -m 64
	more -keep "$dir/costs" -only random-1500-100000 -m 2 -efc 20
	more -keep "$dir/costs" -only lengths-1500-100000-100 -m 2 -efc 20
	more -file "$dir/speed/random-m8" -only random-100000-128 -m 8
	more -file "$dir/speed/onehot" -only onehot-4000-4000
	touch "$dir/made-second"
fi > parts/costs/made-second.txt
if [ ! -e "$dir/made-third" ]; then # the inputs of D060
	make -workers 4 -keep "$dir/costs" -only around-50000-3072-5 -m 16 -efc 60 saved
	make -workers 4 -keep "$dir/costs" -only lengths-100000-8 saved
	touch "$dir/made-third"
fi > parts/costs/made-third.txt
./load.sh "before the costs"
for run in {1..10}; do
	for v in $([ $((run % 2)) = 0 ] && echo base ring || echo ring base); do
		out=parts/costs/costs-$v-$run.txt
		[ -s "$out" ] || $near-$v.bin -name $v -keep "$dir/costs" costs > "$out"
	done
	out=parts/costs/costs-copy-$run.txt # 711660e again, on the rows of 100,000 values
	[ -s "$out" ] || $near-base.bin -name copy -keep "$dir/costs" -only "*-1500-100000" costs > "$out"
	for p in ring same; do
		out=parts/costs/queries-$p-$run.txt
		[ $run -gt 5 ] || [ -s "$out" ] || for s in sift:128 glove:100 titles:384 random-100000-64:64 random-100000-128:128; do
			taskset -c 1 ./pair-$p.bin "$dir/speed/${s%:*}" "${s#*:}" 40,160
		done > "$out"
		out=parts/costs/noted-$p-$run.txt
		[ $run -gt 5 ] || [ -s "$out" ] || {
			taskset -c 1 ./pair-$p.bin "$dir/speed/random-m8" 128 40,160
			taskset -c 1 ./pair-$p.bin "$dir/speed/onehot" 4000 100
		} > "$out"
	done
done
./load.sh "after the costs"
python3 costs.py > costs.txt
