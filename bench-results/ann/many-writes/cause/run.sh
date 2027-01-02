#!/bin/bash
# run.sh VECINDEX WORK: the counts of D115's cause, from a tree of 3311dd0b and an empty directory.
set -e
here=$(cd "$(dirname "$0")" && pwd)
tree=$(realpath "$1") work=$(realpath "$2")
mkdir "$work/program" "$work/writes"
cp -r "$tree" "$work/program/lab"
patch -s -p1 -d "$work/program/lab" <"$here/lab.diff"
cp "$here"/{main.go,go.mod,go.sum} "$here/../gen.go" "$work/program"
(cd "$work/program" && go build -o ../cause .)
cp "$here"/../{main.go,gen.go,cost.go,go.mod,go.sum} "$work/writes"
(cd "$work/writes" && go mod edit -replace "github.com/sHyanorn/vecindex=$tree" && go build -o ../manywrites .)
cd "$work"
mkdir store
./manywrites -dir store -rows 752618 -every 100000000 >store.txt
./cause cross store/lived new.idx >cross.txt
./cause cycle new.idx 0 3 >budget-0.txt
./cause cycle new.idx 1 3 >budget-1.txt
for rule in 0 4; do ./cause cycle new.idx $rule 6 >cycle-6-$rule.txt; done
for rule in 0 1 2 3; do ./cause cycle new.idx $rule 20 >cycle-20-$rule.txt; done
for rule in 1 1:2:3 1:4:3 1:8:3; do ./cause cycle new.idx $rule 10 >cycle-10-${rule//:/-}.txt; done
for rule in 0 1; do ./cause cycle 40000 $rule 30 >small-$rule.txt; done
./cause draws 0 lengths 20 3000 8 >draws.txt
./cause draws 0 lengths 0 3000 8 >>draws.txt
for metric in 0 2; do ./cause draws $metric unit 20 2000 5 >>draws.txt; done
