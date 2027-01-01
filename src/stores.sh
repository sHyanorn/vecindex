#!/bin/bash
: "${S:?}"; export LD_LIBRARY_PATH=$S/src/zvec-go-src/lib/linux_amd64; cd $S
for r in 0 1 2; do
  for set in sift cohere; do
    case $r in 0) o="vi by zv vg hn fa";; 1) o="zv vg hn fa vi by";; 2) o="hn fa vi by zv vg";; esac
    for l in $o; do
      case $l in
        vi) ./st vecindex $set 200000 1000 40000;;
        by) ./st vecindex-bytes $set 200000 1000 40000;;
        zv) timeout 900 ./sz $set 200000 1000 40000;;
        vg) [ $set = sift ] && timeout 900 ./st vecgo $set 200000 1000 2000;;
        hn) N=200000 env/bin/python -I src/py.py build $set hnswlib f32 16;;
        fa) N=200000 env/bin/python -I src/py.py build $set faiss f32 16;;
      esac 2>>logs/stores.err | sed "s/^{/{\"round\": $r, \"on\": \"$set\", /"
    done
  done
  ./st vecindex sift 1000000 1000 150000 2>>logs/stores.err | sed "s/^{/{\"round\": $r, \"on\": \"sift1M\", /"
done
echo done
