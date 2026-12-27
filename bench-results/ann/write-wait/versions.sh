#!/bin/bash
# versions.sh WORK COMMIT...: the checked out version saves indexes and a store amid
# repairs, each COMMIT opens and changes copies of them, and the first opens those again.
set -e
here=$(cd "$(dirname "$0")" && pwd)
work=$(realpath "$1")
cd "$here"
build() { # NAME DIRECTORY
	rm -rf "$work/program-$1"
	mkdir -p "$work/program-$1"
	cp files/main.go "$work/program-$1"
	printf 'module files\n\ngo 1.26.0\n\nrequire github.com/sHyanorn/vecindex v0.0.0\n\nrequire golang.org/x/sys v0.48.0 // indirect\n\nreplace github.com/sHyanorn/vecindex => %s\n' "$2" >"$work/program-$1/go.mod"
	cp "$2/go.sum" "$work/program-$1"
	(cd "$work/program-$1" && GOFLAGS=-mod=mod go build -o "$work/of-$1" .)
}
build new "$(git rev-parse --show-toplevel)"
rm -rf "$work/files"
mkdir "$work/files"
"$work/of-new" write "$work/files"
for v in "${@:2}"; do
	git worktree add -f --detach "$work/at-$v" "$v" >/dev/null 2>&1
	build "$v" "$work/at-$v"
	git worktree remove --force "$work/at-$v"
	cp -r "$work/files" "$work/copy-$v"
	(
		"$work/of-$v" read "$work/copy-$v" | sed "s/^/opened by $v: /"
		"$work/of-new" back "$work/copy-$v" | sed "s/^/changed by $v and opened again: /"
	) >"$work/$v.txt" &
done
wait
for v in "${@:2}"; do
	cat "$work/$v.txt"
	rm -rf "$work/copy-$v" "$work/$v.txt"
done
rm -rf "$work/files"
