#!/bin/bash
# Before (37c2db2) and after (2f7ffeb), plain and instrumented, in turns: five passes of two runs each with two and with four search goroutines.
cd "$(dirname "$0")"
{
for k in 1 2 3 4 5; do
  for s in 2 4; do
    for v in before after before-instr after-instr; do
      echo "# load $(cut -d' ' -f1-3 /proc/loadavg) $v pass $k searchers $s"
      ./measure-$v -file idx.bin -runs 2 -searchers $s 2>run.err | tail -n +2 | sed "s/^/$v\t$s\t$k\t/"
      sed "s/^/$v\t$s\t$k\t/" run.err >> swap-instr.err
    done
  done
done
rm -f run.err
} > swap.log 2>&1
