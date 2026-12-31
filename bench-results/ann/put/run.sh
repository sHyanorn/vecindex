#!/bin/bash
# run.sh STEP DATA SIFT WORK OUT: the runs of README.md for STEP, which is put, fill or
# self, or repair, which puts 15,000 in place of others. DATA has the files of more.py,
# SIFT those of ../fill/sift.py, and WORK is a directory on a disk. OLD, a tag or commit,
# v0.12.0 unless set, and the checked out version take turns, and the one that is first
# changes each round. It appends to OUT, and started again it goes on with the
# first run that OUT does not have. SIZES, ROUNDS and CPUS choose what runs.
set -e
here=$(cd "$(dirname "$0")" && pwd)
old=${OLD:-v0.12.0}
step=$1 data=$(realpath "$2") sift=$(realpath "$3") work=$(realpath "$4")
touch "$5"
out=$(realpath "$5")
cd "$here"
go build -o "$work/new" .
if [ ! -x "$work/$old" ]; then
	git worktree add -f --detach "$work/tree" "$old" >&2
	cp -r "$here" "$work/program"
	(cd "$work/program" && go mod edit -replace "github.com/sHyanorn/vecindex=$work/tree" && go build -o "$work/$old" .)
fi
of() { # set: its data, and -sift for that
	[ "$1" = sift ] && echo "-data $sift -sift" || echo "-data $data"
}
base() { # set, version, n: a store of n documents filled and closed by version
	local b=$work/$1-$2-$3
	[ -d "$b" ] && return
	rm -rf "$work/part"
	"$work/$2" -step fill $(of $1) -n $3 -dir "$work/part" >&2
	mv "$work/part" "$b"
}
run() { # name, version, cpus, the store to begin with or none, then the arguments
	local name=$1 v=$2 cpus=$3 store=$4
	shift 4
	grep -q "^$round	$name	$v	$cpus	" "$out" && return
	rm -rf "$work/db"
	if [ "$store" != none ]; then
		# The Puts change the log alone: a save would take the place of the link.
		mkdir "$work/db"
		ln "$work/$store/save" "$work/db/save"
		cp "$work/$store"/log.* "$work/db"
	fi
	sync
	sleep 0.5
	taskset -c "$cpus" "$work/$v" -dir "$work/db" "$@" >"$work/said"
	sed "s/^/$round	$name	$v	$cpus	/" "$work/said" >>"$out"
}
for round in $(seq ${ROUNDS:-6}); do
	versions="$old new"
	[ $((round % 2)) = 0 ] && versions="new $old"
	for size in ${SIZES:-complaints:20000 complaints:100000}; do
		set=${size%:*} n=${size#*:}
		for v in $versions; do
			case $step in
			put)
				base $set $old $n
				base $set $v $n
				for cpus in ${CPUS:-0 0-3}; do
					run "$set, $n, new" $v $cpus $set-$old-$n -step put $(of $set) -n $n
					run "$set, $n, replaced" $v $cpus $set-$old-$n -step put $(of $set) -n $n -replace
				done
				for cpus in ${CPUS:-0,1 0-3}; do
					run "$set, $n, new, beside searches" $v $cpus $set-$old-$n -step put $(of $set) -n $n -among
				done
				# A store that the version filled itself; for the old one it is the one above.
				[ $v = new ] && run "$set, $n, new, own store" $v ${CPUS:-0-3} $set-$v-$n -step put $(of $set) -n $n
				;;
			repair)
				base $set $old $n
				run "$set, $n, 15,000 replaced" $v ${CPUS:-0-3} $set-$old-$n -step put $(of $set) -n $n -replace -puts 15000
				;;
			fill)
				for cpus in ${CPUS:-0,1}; do
					run "$set, $n" $v $cpus none -step fill $(of $set) -n $n
				done
				;;
			self)
				base $set $v $n
				run "$set, $n" $v ${CPUS:-0-3} $set-$v-$n -step self $(of $set) -n $n
				;;
			esac
		done
	done
done
rm -rf "$work/db"
