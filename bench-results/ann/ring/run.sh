#!/bin/bash
# run.sh SETS VERSION...: measures the versions, near-VERSION.bin of
# ../near-copies/prepare.sh, on the sets of D053 and D055. SETS is as for
# ../near-copies/run.sh. Each measurement writes a file in parts/, and one that is
# there is not run again.
cd "$(dirname "$0")"
sets=$1
shift
mkdir -p parts
one() { # one NAME VERSION ARGUMENT...
	[ -s "parts/$1.txt" ] && return
	"../near-copies/near-$2.bin" -name "$2" "${@:3}" > "parts/$1.part" 2> "parts/$1.log" && mv "parts/$1.part" "parts/$1.txt" || echo "failed: $1"
}
export -f one
for v in "$@"; do
	for g in 1-0 10-0.001 34-0.001 100-0.001 300-1e-06 300-0.0001 300-0.001 300-0.01 300-0.1 1000-0.001; do echo "groups-$v-$g $v -only $g groups"; done
	echo "churn-$v $v churn"
	echo "apart-$v $v apart"
	for g in 100-0.001 300-0.001 1000-0.001; do echo "parallel-$v-$g $v -only $g -workers 4 groups"; done
	echo "writers-$v $v writers"
	echo "center-$v $v center"
	for s in lengths-16 lengths-32 lengths-64 around-0.15 around-0.3; do for h in 1,2,3 4,5,6 7,8,9,10; do echo "uneven-$v-$s-$h $v -only $s -seeds $h uneven"; done; done
	for s in sift:l2 glove:ip nytimes:ip yandex:cosine titles:cosine; do echo "real-$v-${s%:*} $v -dir $sets/${s%:*} -metric ${s#*:} -rows 100000 -queries 2000 real"; done
done > parts/list
xargs -P 4 -L 1 bash -c 'one "$@"' _ < parts/list
for m in groups churn apart parallel writers center uneven real; do # of all versions measured so far
	for v in base detour-mended detour-split ring; do ls parts/$m-$v.txt parts/$m-$v-[0-9]*.txt parts/$m-$v-{lengths,around}*.txt parts/$m-$v-{sift,glove,nytimes,yandex,titles}.txt 2> /dev/null; done | xargs -r cat > "$m.txt"
done
