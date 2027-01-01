#!/bin/bash
# searches.sh round set [ms]: each library loads its index and runs the curve on 1 and on 4 threads; the first one moves on by a round
export LD_LIBRARY_PATH=$S/src/zvec-go-src/lib/linux_amd64
r=$1; set=$2; ms=${3:-1500}
ef=12,20,32,48,72,110,160,240,360,540,800
all=("vi f32 16" "py hnswlib f32 16" "py faiss f32 16" "py usearch f32 16" "zv none 16" "vi bytes 16" "py faiss sq8 16" "py usearch i8 16" "zv int8 16" "rf int8 16" "vi bytesrr 16" "py faiss sq8rr 16" "vi f32 32" "py hnswlib f32 32" "py faiss f32 32" "zv none 32")
[ -n "$ONLY" ] && all=("$ONLY")
n=${#all[@]}
for ((i=0;i<n;i++)); do
  c=(${all[$(( (i+r*3) % n ))]})
  case ${c[0]} in
    vi) $S/vi search $set ${c[1]} ${c[2]} $ef $ms;;
    zv) $S/zv search $set ${c[1]} ${c[2]} $ef $ms;;
    rf) REFINE=1 $S/zv search $set ${c[1]} ${c[2]} $ef $ms;;
    py) $S/env/bin/python -I $S/src/py.py search $set ${c[1]} ${c[2]} ${c[3]} $ef $ms;;
  esac 2>$S/logs/search-$set-$r-$i.err | sed "s/^{/{\"round\": $r, /"
done
echo "done $r $set $(date -u +%T)"
