#!/bin/bash
# run.sh DIR STAGE: the measurements of README.md. DIR takes the downloads, the programs
# and the graphs, 12 GB. The stages, in this order: prepare, count, and timed with
# nothing else running.
set -e
here=$(cd "$(dirname "$0")" && pwd)
root=$(git -C "$here" rev-parse --show-toplevel)
S=$(realpath "$1")
sets="llama-128 yi-128 msmarco-tasb-768 msmarco-mpnet-768 yambda-als-128"
export OPENBLAS_NUM_THREADS=1

prepare() { # the files, each in a directory of its own, the sets and the programs
	mkdir -p "$S/data" "$S/graphs"
	python3 -m venv "$S/venv"
	"$S/venv/bin/pip" install -q numpy==2.5.3 h5py==3.16.0 faiss-cpu==1.16.0 scipy==1.18.1 implicit==0.7.3 pyarrow==27.0.0 \
		"git+https://github.com/nmslib/hnswlib@d9b3608c83d83b46c96e25088cb1d729b29dcfe9"
	python3 -m venv "$S/torch"
	"$S/torch/bin/pip" install -q torch==2.16.0 --index-url https://download.pytorch.org/whl/cpu
	"$S/torch/bin/pip" install -q transformers==5.27.1 numpy==2.5.5
	while read -r sum name url; do
		mkdir "$S/data/$name"
		curl -sfL --retry 5 -o "$S/data/$name/$name" "$url"
		echo "$sum  $S/data/$name/$name" | sha256sum -c
	done < "$here/sets.txt"
	for name in llama-128 yi-128; do
		"$S/venv/bin/python" -I "$root/bench/py/bytes_rows.py" "$S/data/$name-ip.hdf5/$name-ip.hdf5" "$S/data/$name"
	done
	rows="$root/bench/py/inner_rows.py"
	texts="$S/data/collectionandqueries.tar.gz/collectionandqueries.tar.gz"
	export HF_HOME="$S/hf"
	"$S/torch/bin/python" -I "$rows" text sentence-transformers/msmarco-distilbert-base-tas-b b12d9352e776979147078a8975a4885042984fd1 "$texts" "$S/data/msmarco-tasb-768"
	"$S/torch/bin/python" -I "$rows" text sentence-transformers/multi-qa-mpnet-base-dot-v1 17997f24dca0df1a4fed68894fb0e1e133e60482 "$texts" "$S/data/msmarco-mpnet-768"
	"$S/venv/bin/python" -I "$rows" plays "$S/data/multi_event.parquet/multi_event.parquet" "$S/data/yambda-als-128"
	go build -C "$root/bench" -o "$S/inner" ./cmd/inner
	git -C "$root" worktree add --detach "$S/v0.12.0" 814112bf8c1e99c67847863a4661805d9e4e8a0b
	cp "$root/bench/go.mod" "$S/old.mod"
	cp "$root/bench/go.sum" "$S/old.sum"
	go mod edit -replace "github.com/sHyanorn/vecindex=$S/v0.12.0" "$S/old.mod"
	go build -C "$root/bench" -modfile "$S/old.mod" -o "$S/inner-0.12.0" ./cmd/inner
	for s in $sets; do
		"$S/venv/bin/python" -I "$rows" unit "$S/data/$s" "$S/data/$s-unit"
		"$S/inner" truth "$S/data/$s"
		"$S/inner" truth "$S/data/$s-unit"
	done
}

# ours PROGRAM FORM SET. 0.12.0's lines have its name before the form.
ours() {
	local graph="$S/graphs/$3-$2-$1"
	{
		"$S/$1" build "$2" "$S/data/$3" "$graph"
		"$S/$1" recall "$2" "$S/data/$3" "$graph"
	} | if [ "$1" = inner ]; then cat; else sed "s/\t$2\t/\t0.12.0 $2\t/"; fi
}

count() {
	(cd "$S/data" && "$S/venv/bin/python" -I "$root/bench/py/inner_rows.py" about $sets) > sets.tsv
	{
		for s in $sets; do
			for form in ip l2 cosine; do echo "ours inner $form $s"; done
			echo "ours inner ip $s-unit"
			for name in hnswlib faiss16 faiss32; do
				echo "others $name $s"
				echo "others $name $s-unit"
			done
			echo "ours inner-0.12.0 ip $s"
			echo "ours inner-0.12.0 l2 $s"
			echo "scan $s"
		done
	} > "$S/jobs"
	export S root
	export -f ours others scan
	mkdir -p "$S/out"
	# Four at once: recall does not depend on it, and the times of the builds decide nothing.
	xargs -P 4 -I '{}' bash -c 'set -e; {} > "$S/out/$(echo "{}" | tr " " -)"' < "$S/jobs"
	while read -r job; do cat "$S/out/${job// /-}"; done < "$S/jobs" > recall.tsv
}

scan() { "$S/inner" scan "$S/data/$1"; }

others() { "$S/venv/bin/python" -I "$root/bench/py/inner.py" "$1" "$S/data/$2"; }

timed() {
	{
		lscpu | grep -E 'Model name|^CPU\(s\)|L2|L3'
		uname -r
		go version
	} > machine.txt
	for s in $sets; do
		"$S/inner" duel 10 "$S/data/$s" ip="$S/graphs/$s-ip-inner" l2="$S/graphs/$s-l2-inner" cosine="$S/graphs/$s-cosine-inner"
		"$S/inner" duel 10 "$S/data/$s-unit" ip="$S/graphs/$s-unit-ip-inner"
	done > duel.tsv
}

cd "$here"
$2
