#!/bin/bash
# run.sh DIR STAGE: the measurements of README.md. DIR takes the downloads, the
# programs and the graphs, 45 GB. The stages, in this order: prepare, count,
# others, and timed with nothing else running, the last as root.
set -e
here=$(cd "$(dirname "$0")" && pwd)
root=$(git -C "$here" rev-parse --show-toplevel)
S=$1
sets="l2:sift-128 cosine:glove-100 cosine:nytimes-256 cosine:yandex-200 cosine:laion-clip-512 cosine:ccnews-nomic-768 cosine:landmark-dino-768 l2:agnews-mxbai-1024 cosine:simplewiki-openai-1536 cosine:simplewiki-openai-3072 ip:llama-128"
long="cosine:laion-clip-512 cosine:ccnews-nomic-768 cosine:landmark-dino-768 l2:agnews-mxbai-1024 cosine:simplewiki-openai-1536 cosine:simplewiki-openai-3072"
beside="l2:sift-128 cosine:ccnews-nomic-768 cosine:simplewiki-openai-1536 cosine:laion-clip-512"
at() { echo "${1%%:*}:$S/data/${1#*:}"; }
duel="$S/venv/bin/python -I $root/bench/py/bytes_duel.py"

prepare() { # the files, each in a directory of its own, and the programs
	mkdir -p "$S/data" "$S/graphs"
	python3 -m venv "$S/venv"
	"$S/venv/bin/pip" install -q numpy==2.5.3 h5py==3.16.0 faiss-cpu==1.16.0 usearch==2.26.6
	while read -r sum name url; do
		mkdir "$S/data/$name"
		curl -sfL --retry 5 -o "$S/data/$name/$name.hdf5" "$url"
		echo "$sum  $S/data/$name/$name.hdf5" | sha256sum -c
	done < "$here/sets.txt"
	rows() { "$S/venv/bin/python" -I "$root/bench/py/bytes_rows.py" "$S/data/$1/$1.hdf5" "$S/data/$2" "${@:3}"; }
	rows sift-128-euclidean sift-128
	rows glove-100-angular glove-100
	rows nytimes-256-angular nytimes-256
	rows yandex-200-cosine yandex-200
	rows laion-clip-512-normalized laion-clip-512
	rows ccnews-nomic-768-normalized ccnews-nomic-768
	rows landmark-dino-768-cosine landmark-dino-768 500000
	rows agnews-mxbai-1024-euclidean agnews-mxbai-1024 500000
	rows simplewiki-openai-3072-normalized simplewiki-openai-3072
	rows simplewiki-openai-3072-normalized simplewiki-openai-1536 0 1536
	rows llama-128-ip llama-128
	mkdir "$S/proto" # the library with the prototype, and the bench beside it
	git -C "$root" archive 26489b83fa0375c9a53d228ca5fdc3a158d2c6bd | tar x -C "$S/proto"
	rm -r "$S/proto/bench"
	git -C "$root" archive e252f1b bench | tar x -C "$S/proto"
	patch -d "$S/proto" -p1 < "$S/proto/bench/cmd/bytes/prototype.patch"
	(cd "$S/proto/bench" && go build -tags prototype -o "$S/bytes" ./cmd/bytes && go test -c -o "$S/codes.test" ./codes)
}

count() {
	for s in $sets; do "$S/bytes" scan "$(at $s)"; done | awk 'NR == 1 || !/^set\t/' > scan.tsv
	"$S/bytes" misfits "$(at cosine:ccnews-nomic-768)" > misfits.tsv
	for s in cosine:laion-clip-512 l2:sift-128 cosine:ccnews-nomic-768 cosine:landmark-dino-768 l2:agnews-mxbai-1024 cosine:simplewiki-openai-1536 cosine:yandex-200 ip:llama-128; do
		"$S/bytes" scan -apart "$(at $s)"
	done | awk 'NR == 1 || !/^set\t/' > apart.tsv
	"$S/bytes" misfits -apart "$(at cosine:ccnews-nomic-768)" > apart-misfits.tsv
	for s in $sets; do
		for link in float32 byte; do "$S/bytes" build -link $link -out "$S/graphs/${s#*:}-$link" "$(at $s)"; done
	done > builds.txt
	for s in $sets; do
		"$S/bytes" recall -float32 "$S/graphs/${s#*:}-float32" -byte "$S/graphs/${s#*:}-byte" "$(at $s)"
	done | awk 'NR == 1 || !/^set\t/' > recall.tsv
	for s in l2:sift-128 $long; do
		"$S/bytes" recall -form dim -float32 "$S/graphs/${s#*:}-float32" "$(at $s)"
	done | awk 'NR == 1 || !/^set\t/' > recall-dim.tsv
}

others() { # FAISS and USearch, and graphs with M 32 for the sets of bar 4
	"$S/bytes" truth $(for s in $beside; do at $s; done)
	for s in $beside; do $duel build "$(at $s)" "$S/graphs"; done > others.txt
	for s in l2:sift-128 cosine:ccnews-nomic-768 cosine:simplewiki-openai-1536; do
		"$S/bytes" build -link byte -m 32 -out "$S/graphs/${s#*:}-byte32" "$(at $s)"
	done >> others.txt
	for s in $beside; do
		for name in faiss16 faiss32 usearch; do $duel recall "$(at $s)" "$S/graphs" $name 200,800; done
	done >> others.txt
}

timed() {
	{
		lscpu | grep -E 'Model name|^CPU\(s\)|L2|L3'
		uname -r
		go version
	} > machine.txt
	for off in '' cpu.avx512f=off cpu.avx2=off; do
		echo "GODEBUG=$off"
		GODEBUG=$off "$S/codes.test" -test.run '^$' -test.bench Rows -test.count 5
	done > kernels.txt
	for s in l2:sift-128 $long; do
		"$S/bytes" open -graph "$S/graphs/${s#*:}-float32" "$(at $s)"
		"$S/bytes" open -graph "$S/graphs/${s#*:}-byte" -codes "$S/graphs/codes" "$(at $s)" # writes the codes
		"$S/bytes" open -graph "$S/graphs/${s#*:}-byte" -codes "$S/graphs/codes" "$(at $s)"
		[ ! -e "$S/graphs/${s#*:}-byte32" ] || "$S/bytes" open -graph "$S/graphs/${s#*:}-byte32" -codes "$S/graphs/codes" "$(at $s)" | sed 's/byte/byte, M 32/'
		rm "$S/graphs/codes"
	done > memory.txt
	for s in $beside; do
		for name in faiss16 faiss32 usearch; do $duel memory "$(at $s)" "$S/graphs" $name; done
	done >> memory.txt
	for s in $beside; do
		$duel duel "$(at $s)" "$S/graphs" 15 0.95,0.98 "$S/bytes" "$S/graphs/${s#*:}-float32" "$S/graphs/${s#*:}-byte" faiss16 faiss32 usearch
	done > duel.txt
	for s in l2:sift-128 cosine:ccnews-nomic-768 cosine:simplewiki-openai-1536; do
		$duel duel "$(at $s)" "$S/graphs" 15 0.95,0.98 "$S/bytes" "$S/graphs/${s#*:}-float32" "$S/graphs/${s#*:}-byte32" faiss32
	done > duel-m32.txt
	for s in cosine:landmark-dino-768 l2:agnews-mxbai-1024 cosine:simplewiki-openai-3072; do
		"$S/bytes" truth "$(at $s)"
		$duel duel "$(at $s)" "$S/graphs" 15 0.95,0.98 "$S/bytes" "$S/graphs/${s#*:}-float32" "$S/graphs/${s#*:}-byte"
	done > duel-rest.txt
	for s in l2:sift-128 cosine:ccnews-nomic-768 cosine:simplewiki-openai-1536; do
		GODEBUG=cpu.avx512f=off $duel duel "$(at $s)" "$S/graphs" 15 0.95,0.98 "$S/bytes" "$S/graphs/${s#*:}-float32" "$S/graphs/${s#*:}-byte"
	done > duel-avx2.txt
	"$S/bytes" buildtime $(for s in l2:sift-128 $long; do at $s; done) > buildtime.txt
	for s in l2:sift-128 cosine:simplewiki-openai-1536; do "$S/bytes" cold -byte "$S/graphs/${s#*:}-byte" "$(at $s)"; done > cold.txt
}

cd "$here"
$2
