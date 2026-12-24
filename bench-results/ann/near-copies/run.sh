#!/bin/bash
# run.sh SETS VERSION...: measures the versions, near-VERSION.bin of prepare.sh,
# on the groups and on the first 100,000 rows of the sets that the directory
# SETS holds: titles from titles.py, the others from bench/py/convert.py. Each
# measurement writes a file in parts/, and one that is there is not run again.
cd "$(dirname "$0")"
sets=$1
shift
mkdir -p parts
one() { # one NAME ARGUMENT...
	[ -s "parts/$1.txt" ] && return
	"./near-$2.bin" -name "$2" "${@:3}" > "parts/$1.part" 2> "parts/$1.log" && mv "parts/$1.part" "parts/$1.txt" || echo "failed: $1"
}
export -f one
for v in "$@"; do
	for g in 1-0 10-0.001 34-0.001 100-0.001 300-1e-06 300-0.0001 300-0.001 300-0.01 300-0.1 1000-0.001; do
		echo "groups-$v-$g $v -only $g groups"
	done
	echo "churn-$v $v churn"
	echo "lengths-$v $v lengths"
	for g in 100-0.001 300-0.001 1000-0.001; do echo "parallel-$v-$g $v -only $g -workers 4 groups"; done
	echo "writers-$v $v writers"
	echo "center-$v $v center"
done > parts/list
for v in "$@"; do
	for s in sift:l2 glove:ip nytimes:ip yandex:cosine titles:cosine; do
		echo "real-$v-${s%:*} $v -dir $sets/${s%:*} -metric ${s#*:} -rows 100000 -queries 2000 real"
	done
done >> parts/list
xargs -P 4 -L 1 bash -c 'one "$@"' _ < parts/list
for m in groups churn lengths parallel writers center real; do # of all versions measured so far
	for v in base fill-prune fill-both last after detour detour-near; do ls parts/$m-$v.txt parts/$m-$v-[0-9]*.txt parts/$m-$v-{sift,glove,nytimes,yandex,titles}.txt 2> /dev/null; done | xargs -r cat > "$m.txt"
done
for m in real groups lengths; do python3 compare.py "$m.txt" base; done > recall.txt
