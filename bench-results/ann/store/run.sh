#!/bin/bash
# run.sh DIR OUT: the runs of README.md, with the files of docs.py in DIR. It
# appends to OUT. Started again it makes a round again that was cut short, and
# passes over those that are done.
set -e
cd "$(dirname "$0")"
data=$1 out=$2
bin=$(mktemp) work=$(mktemp -d)
trap 'rm -rf "$bin" "$work"' EXIT
touch "$out"
go build -o "$bin" .
run() { # name, then the arguments of storecompare
	name=$1
	shift
	"$bin" -data "$data" "$@" | sed "s/^/$name	/" >>"$out"
}
for r in 1 2 3; do
	for lib in store chromem; do
		grep -q "^$r $lib done" "$out" && continue
		sed -i "/^$r $lib /d" "$out"
		rm -rf "$work/db" "$work/killed"
		q=1000
		[ $lib = chromem ] && q=200
		run "$r $lib put" -lib $lib -step put -dir "$work/db"
		sync
		run "$r $lib search" -lib $lib -step search -dir "$work/db" -queries $q
		run "$r $lib both" -lib $lib -step both -dir "$work/db"
		rm -rf "$work/db"
		run "$r $lib put one by one" -lib $lib -step put -dir "$work/killed" -batch 1 -kill
		run "$r $lib open after a kill" -lib $lib -step search -dir "$work/killed" -queries 10
		rm -rf "$work/killed"
		echo "$r $lib done" >>"$out"
	done
done
