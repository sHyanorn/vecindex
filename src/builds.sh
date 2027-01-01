#!/bin/bash
# builds.sh round set: each library builds its index on 4 threads, one after the other, the first one moved on by a round
export LD_LIBRARY_PATH=$S/src/zvec-go-src/lib/linux_amd64 OMP_NUM_THREADS=4
r=$1; set=$2
all=("vi f32 16" "py hnswlib f32 16" "py faiss f32 16" "py usearch f32 16" "zv none 16" "vi bytes 16" "py faiss sq8 16" "py usearch i8 16" "zv int8 16")
[ -n "$M32" ] && all=("vi f32 32" "py hnswlib f32 32" "py faiss f32 32" "zv none 32")
n=${#all[@]}
for ((i=0;i<n;i++)); do
  c=(${all[$(( (i+r*2) % n ))]})
  case ${c[0]} in
    vi) $S/vi build $set ${c[1]} ${c[2]};;
    zv) $S/zv build $set ${c[1]} ${c[2]};;
    py) $S/env/bin/python -I $S/src/py.py build $set ${c[1]} ${c[2]} ${c[3]};;
  esac 2>$S/logs/build-$set-$r-$i.err | sed "s/^{/{\"round\": $r, /"
done
echo "done $r $set $(date -u +%T)"
