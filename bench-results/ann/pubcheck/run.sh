#!/bin/sh
# The published-recall diagnostics of D015, 2026-12-07: untimed, one thread per job.
# usage: run.sh DATA GRAPH ANNBENCH PYTHON SCRATCH
#   DATA      directory holding glove-100-angular/ from py/convert.py and annbench truth
#   GRAPH     vecindex's glove-100-angular graph from annbench build -m 16 -efc 500
#   ANNBENCH  annbench built from bench/
#   PYTHON    Python of the env of bench/py/conda-lock.txt (h5py, numpy, pybind11, setuptools)
#   SCRATCH   directory for the hdf5 file, the dumped IDs and hnswlib's 2018 source and build
set -e
D=$1 G=$2 BIN=$3 PY=$4 S=$5
HERE=$(cd "$(dirname "$0")" && pwd)
export GOMAXPROCS=1 OMP_NUM_THREADS=1 OPENBLAS_NUM_THREADS=1 MKL_NUM_THREADS=1
mkdir -p "$S"

"$BIN" fetch -name glove-100-angular -dir "$S" -sums "$HERE/../../../bench/data.sha256" > "$HERE/fetch.txt"
rm -f "$HERE/vecindex-m16.jsonl"
"$BIN" search -impl vecindex -dataset glove-100-angular -dir "$D/glove-100-angular" -graph "$G" -m 16 -efc 500 \
  -ef 10,20,40 -rep 0 -min-pass 0 -preheat 0 -out "$HERE/vecindex-m16.jsonl" -dump "$S/vecindex-m16"
"$PY" -E -s "$HERE/file_vs_truth.py" "$S/glove-100-angular.hdf5" "$D/glove-100-angular" "$S/vecindex-m16" > "$HERE/file-vs-truth.txt"

# hnswlib as ann-benchmarks built it for its April 2023 results: install/Dockerfile.hnswlib checks out branch denorm.
rm -rf "$S/hnsw" "$S/lib"
git clone -q --branch denorm --single-branch https://github.com/nmslib/hnsw.git "$S/hnsw"
test "$(git -C "$S/hnsw" rev-parse HEAD)" = 4b2cb72c3c1bbddee55535ec6f360a0b2e40a81e
(cd "$S/hnsw/python_bindings" && "$PY" -E -s setup.py -q build_ext -b "$S/lib" > /dev/null 2>&1)
"$PY" -E -s "$HERE/old_hnswlib.py" "$S/glove-100-angular.hdf5" "$D/glove-100-angular" "$S" > "$HERE/old-hnswlib.txt"
