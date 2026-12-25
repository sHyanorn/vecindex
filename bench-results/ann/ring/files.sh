#!/bin/bash
# files.sh: v0.11.1, 711660e and the ring write an Index and a Mutable of the same
# rows and changes, each opens those of the others, and files.txt tells whether
# the bytes are the same. The other candidates open those of v0.11.1 too.
cd "$(dirname "$0")/../near-copies"
./prepare.sh v0.11.1 v0.11.1
d=$(mktemp -d)
for v in v0.11.1 base ring; do
	mkdir "$d/$v"
	"./near-$v.bin" -name "$v" -dir "$d/$v" save 2> /dev/null
done > ../ring/files.txt
{
	for v in v0.11.1 base; do for f in index mutable; do cmp "$d/$v/$f" "$d/ring/$f" && echo "the $f of $v and of the ring are the same bytes"; done; done
	for v in base detour-mended detour-split; do "./near-$v.bin" -name "$v, files of v0.11.1" -dir "$d/v0.11.1" open; done
	for v in v0.11.1 base; do
		"./near-$v.bin" -name "$v, files of the ring" -dir "$d/ring" open
		./near-ring.bin -name "ring, files of $v" -dir "$d/$v" open
	done
} >> ../ring/files.txt 2>&1
rm -r "$d"
