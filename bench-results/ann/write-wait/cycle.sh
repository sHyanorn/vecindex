#!/bin/bash
# cycle.sh WORK COMMIT...: recall@10 at ef 40 of the cycle test of D021, on its rows and
# on three more draws of them, after 20 rounds that delete 5% and insert it again.
work=$(realpath "$1")
cd "$(git rev-parse --show-toplevel)"
for commit in "${@:2}"; do
	git worktree add -f --detach "$work/at-$commit" "$commit" >/dev/null 2>&1
	(cd "$work/at-$commit/bench" && go build -o "$work/annbench-$commit" ./cmd/annbench)
	git worktree remove --force "$work/at-$commit"
done
for seed in 7 21 22 23; do
	mkdir -p "$work/$seed"
	"$work/annbench-$2" synth -n 20000 -q 2000 -dim 32 -seed $seed -dir "$work/$seed" >/dev/null
	for commit in "${@:2}"; do
		"$work/annbench-$commit" cycle -dir "$work/$seed" -rows 20000 -frac 0.05 -rounds 20 -share 0.1 -ef 40 -work "$work/$seed" -out "$work/$seed/$commit.tsv" >/dev/null &
	done
	wait
	for commit in "${@:2}"; do
		awk -F'\t' -v c="$commit" -v s=$seed 'NR == 1 { for (i = 1; i <= NF; i++) col[$i] = i } NR == 2 { first = $col["recall@ef40"] } END { print c "\tdraw " s "\tafter the inserts " first "\tafter 20 rounds " $col["recall@ef40"] }' "$work/$seed/$commit.tsv"
	done
done
