#!/bin/bash
# The final series: old and head interleaved, two search goroutines and none, and the instrumented head.
cd "$(dirname "$0")"
{
for k in 1 2 3 4 5; do
  for v in old head instr; do
    echo "# load $(cut -d' ' -f1-3 /proc/loadavg) $v pass $k searchers 2"
    ./measure-$v -file idx.bin -runs 2 -searchers 2 2>>final-instr.err | tail -n +2 | sed "s/^/$v\t2\t$k\t/"
  done
done
for k in 1 2 3; do
  for v in old head; do
    echo "# load $(cut -d' ' -f1-3 /proc/loadavg) $v pass $k searchers 0"
    ./measure-$v -file idx.bin -runs 2 -searchers 0 | tail -n +2 | sed "s/^/$v\t0\t$k\t/"
  done
done
} > final.log 2>&1
