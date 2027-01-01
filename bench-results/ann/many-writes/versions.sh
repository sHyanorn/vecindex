#!/bin/bash
# versions.sh WORK COMMIT...: the checked out version saves indexes and a store after many
# writes, each COMMIT opens and changes copies of them, and the first opens those again.
set -e
here=$(cd "$(dirname "$0")" && pwd)
work=$(realpath "$1")
root=$(git -C "$here" rev-parse --show-toplevel)
build() { # NAME DIRECTORY
	mkdir -p "$work/program-$1"
	cp "$here/files/main.go" "$work/program-$1"
	[ -d "$2/store" ] && cp "$here/files/store.go" "$work/program-$1"
	printf 'module files\n\ngo 1.26.0\n\nrequire github.com/sHyanorn/vecindex v0.0.0\n\nreplace github.com/sHyanorn/vecindex => %s\n' "$2" >"$work/program-$1/go.mod"
	(cd "$work/program-$1" && go mod tidy >/dev/null 2>&1 && go build -o "$work/of-$1" .)
}
build new "$root"
mkdir "$work/files"
"$work/of-new" write "$work/files"
for v in "${@:2}"; do
	mkdir "$work/at-$v"
	git -C "$root" archive "$v" | tar -x -C "$work/at-$v"
	build "$v" "$work/at-$v"
	cp -r "$work/files" "$work/copy-$v"
	[ -d "$work/at-$v/store" ] || rm -r "$work/copy-$v/store"
	"$work/of-$v" read "$work/copy-$v" | sed "s/^/$v opens it, /"
	"$work/of-new" back "$work/copy-$v" | sed "s/^/$v changed it, /"
done
