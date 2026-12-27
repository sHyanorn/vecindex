#!/bin/bash
# versions.sh WORK > versions.txt: v0.11.1, 0.12.0, which is 711660e, 0.14.0, which is
# 4b55db6 but for arm64, and the checked out version each write stores and indexes, the
# last with vectors in bytes too, and each opens copies of all of them.
set -e
here=$(cd "$(dirname "$0")" && pwd)
work=$(realpath "$1")
cd "$here"
go build -tags bytes -o "$work/of-new" .
for v in v0.11.1 711660e 4b55db6; do
	[ -d "$work/$v" ] || git worktree add -f --detach "$work/$v" $v >&2
	rm -rf "$work/program-$v"
	cp -r "$here" "$work/program-$v"
	(cd "$work/program-$v" && go mod edit -replace "github.com/sHyanorn/vecindex=$work/$v" && go build -o "$work/of-$v" .)
done
for by in v0.11.1 711660e 4b55db6 new; do
	rm -rf "$work/files"
	mkdir "$work/files"
	"$work/of-$by" write "$work/files"
	for reader in v0.11.1 711660e 4b55db6 new; do
		rm -rf "$work/copy"
		cp -r "$work/files" "$work/copy"
		echo "written by $by, opened by $reader:"
		"$work/of-$reader" read "$work/copy"
	done
done
rm -rf "$work/files" "$work/copy"
