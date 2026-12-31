#!/bin/bash
# bytes.sh STEP DATA WORK OUT: the runs of README.md for STEP, which is put or self, with
# the checked out version alone: a store in float32 and one in bytes ("new") take turns,
# each filled by itself with 100,000 complaints. DATA and WORK are those of run.sh.
set -e
here=$(cd "$(dirname "$0")" && pwd)
step=$1 data=$(realpath "$2") work=$(realpath "$3")
touch "$4"
out=$(realpath "$4") n=100000
go build -C "$here" -tags bytes -o "$work/put" .
declare -A flag=([float32]= [new]=-bytes)
for kind in float32 new; do
	[ -d "$work/$kind" ] || "$work/put" -step fill ${flag[$kind]} -data "$data" -n $n -dir "$work/$kind" >&2
done
run() { # name, kind, cpus, then the arguments
	local name=$1 kind=$2 cpus=$3
	shift 3
	rm -rf "$work/db"
	mkdir "$work/db"
	ln "$work/$kind/save" "$work/db/save"
	cp "$work/$kind"/log.* "$work/db"
	sync
	sleep 0.5
	taskset -c "$cpus" "$work/put" -dir "$work/db" ${flag[$kind]} -data "$data" -n $n "$@" >"$work/said"
	sed "s/^/$round	$name	$kind	$cpus	/" "$work/said" >>"$out"
}
for round in $(seq ${ROUNDS:-6}); do
	kinds="float32 new"
	[ $((round % 2)) = 0 ] && kinds="new float32"
	for kind in $kinds; do
		case $step in
		put)
			for cpus in 0 0-3; do
				run "complaints, $n, new" $kind $cpus -step put
				run "complaints, $n, replaced" $kind $cpus -step put -replace
			done
			run "complaints, $n, new, beside searches" $kind 0-3 -step put -among
			;;
		self) run "complaints, $n" $kind 0-3 -step self ;;
		esac
	done
done
rm -rf "$work/db"
