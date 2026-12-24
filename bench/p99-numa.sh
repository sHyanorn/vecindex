#!/bin/bash
# Whether Linux's automatic NUMA balancing makes vecindex's p99 higher than hnswlib's (D043). Run it as the
# user who ran s4-slot.sh, on the same machine, after that run has ended:
#
#   bash bench/p99-numa.sh RUN OUT     # RUN: the run's work directory (its W), OUT: a directory for the results
#
# TOOLS is the run's (default ~/s4-tools). It takes the run's programs, data and graphs and writes only to OUT.
# It ends within 25 minutes, whatever happens, and writes what it has: OUT/outcome.txt first, and
# OUT/p99-numa.tar.xz with all of it. The status is 0 when it has measured and judged, 1 when it could not,
# 2 when OUT cannot be used.
#
# At each of two points four programs run in turn, one process and one pass each, by the commands of s4-slot.sh and on
# one CPU that its pick_cpu takes: vecindex and hnswlib as they were timed; hnswlib beside a thread that sleeps;
# and vecindex under a memory policy that the balancing skips or, where the container forbids set_mempolicy,
# with its rows in a file mapped for reading, which the balancing skips too.
set -euo pipefail
[ $# = 2 ] || { echo "usage: p99-numa.sh RUN OUT"; exit 2; }
HERE=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$2" && OUT=$(cd "$2" && pwd) && touch "$OUT/log.txt" || { echo "cannot write to $2"; exit 2; }
if [ -z "${P99_LIMITED:-}" ]; then  # everything under one limit: at its end the whole group gets TERM
  [ ! -e "$OUT/passes.tsv" ] || { echo "$2 holds the results of an earlier run"; exit 2; }
  P99_LIMITED=1 exec timeout --preserve-status -k 25 1465 bash "$HERE/p99-numa.sh" "$1" "$OUT"
fi
exec > >(trap '' TERM INT HUP; exec tee -p -a "$OUT/log.txt") 2>&1  # it has to outlive the limit, and a reader that is gone

W=$(realpath -m "$1")
TOOLS=${TOOLS:-$HOME/s4-tools}
. <(sed '/^case /,$d' "$HERE/s4-slot.sh")  # its functions and settings, without its commands
START=$(date +%s) CAP=1380 D=$OUT TMP=$OUT/tmp REASON="" LONGEST=50 BAD=" " FAILED=""
P99=$HERE/py/p99numa.py
NODES=unknown BALANCING=unknown
# S4's widest gap in p99 over p50, and the point its README quotes: dataset, unit, M and ef.
POINTS=("$SIFT L2 16 40" "$GLOVE BL 16 200")
# Each program takes each place once and follows each other program once.
ORDERS=("vecindex hnswlib third idle" "hnswlib idle vecindex third" "idle third hnswlib vecindex" "third vecindex idle hnswlib")

numa_lines() { grep '^numa_' /proc/vmstat || echo "no numa_ lines"; }

end() {  # status: the outcome and the archive, from whatever is there
  set +e
  trap - EXIT
  trap '' TERM INT HUP PIPE
  rm -rf "$TMP"
  { echo "/proc/vmstat, the whole server's, after:"; numa_lines; } >> "$OUT/machine.txt"
  {
    [ -z "$REASON" ] || echo "Ended early: $REASON"
    [ -z "$FAILED" ] || echo "Failed and left out from then on: $FAILED"
    "$PY" -B -E -s "$P99" judge --passes "$OUT/passes.tsv" --nodes "$NODES" --balancing "$BALANCING" ||
      echo "Outcome: none, nothing was judged"
  } > "$OUT/outcome.txt" 2>&1
  cat "$OUT/outcome.txt"
  ! grep -q '^Outcome: none' "$OUT/outcome.txt" || [ "$1" != 0 ] || set -- 1
  say "ended with status $1 after $(($(date +%s) - START)) s"
  sleep 0.2  # for tee
  tar -C "$OUT" --exclude=./p99-numa.tar.xz* --exclude=./tmp -cf - . | xz > "$OUT/p99-numa.tar.xz"
  (cd "$OUT" && sha256sum p99-numa.tar.xz > p99-numa.tar.xz.sha256)
  exit "$1"
}

give_up() { REASON=$*; exit 1; }

check() {  # what the run must have left
  local f p u ds m
  [ -d "$W" ] || give_up "$W does not exist"
  for f in "$PY" "$P99" "$PYR" "$S4/cores.txt"; do [ -r "$f" ] || give_up "$f is missing or not readable"; done
  "$PY" -B -E -s -c 'import hnswlib, numpy' || give_up "$PY cannot load hnswlib"
  if [ -e "$W/lock" ]; then  # held by the run and by what a killed run left behind
    exec 8< "$W/lock"
    flock -w 60 8 || give_up "the run in $W has not ended"
  fi
  for p in "${!POINTS[@]}"; do
    read -r ds u m _ <<< "${POINTS[$p]}"
    for f in "$W/bin/annbench-$u" "$DATA/$ds"/{train.f32,test.f32,truth-dist.f64} "$(graph "$ds" "$u" "$m")" \
      "$(graph "$ds" hnswlib "$m")" "$S4/untimed/$u/$ds-m$m.jsonl"; do
      [ -r "$f" ] && continue
      say "no point on $ds: $f is missing or not readable"
      unset "POINTS[$p]"
      break
    done
  done
  POINTS=("${POINTS[@]}")
  [ ${#POINTS[@]} -gt 0 ] || give_up "no point can be measured"
}

settings() {
  local n=(/sys/devices/system/node/node[0-9]*)
  [ ! -e "${n[0]}" ] || NODES=${#n[@]}
  BALANCING=$(cat /proc/sys/kernel/numa_balancing 2> /dev/null) || BALANCING=unknown
  {
    echo "NUMA nodes $NODES, kernel.numa_balancing $BALANCING"
    grep -s . /sys/devices/system/node/node[0-9]*/cpulist /sys/kernel/debug/sched/numa_balancing/* || true
    grep -E '^(Cpus_allowed_list|Mems_allowed_list|CapEff|Seccomp):' /proc/self/status
    uname -r
    grep -m 1 'model name' /proc/cpuinfo
    echo "load $(cat /proc/loadavg)"
    echo "commit of the run: $(cat "$S4/commit" 2> /dev/null || echo unknown), of this script: $(git -C "$HERE" rev-parse HEAD 2> /dev/null || echo unknown)"
    echo "/proc/vmstat, the whole server's, before:"
    numa_lines
  } > "$OUT/machine.txt"
  cat "$OUT/machine.txt"
}

third() {  # the program with which vecindex escapes the balancing
  THIRD=vecindex+local
  if ! "$PY" -B -E -s "$P99" local true; then
    THIRD=vecindex+mapped
    say "set_mempolicy is not allowed: vecindex runs with its rows in a mapped file instead"
    mkdir -p "$TMP"
    (cd "$SRC/bench" && GOCACHE=$TMP/gocache GOPROXY=off limited go build -ldflags "-X main.commit=$(cat "$S4/commit")" \
      -o "$TMP/annbench-mapped" ./cmd/annbench) || { THIRD=none; say "no annbench that maps the rows: its build failed"; }
  fi
  echo "third program: $THIRD" >> "$OUT/machine.txt"
}

# After a failure of vecindex or hnswlib as timed, its point runs no more. After one of another program, that program.
pass() {  # program dataset unit M ef rep: one process
  local prog=$1 ds=$2 u=$3 m=$4 ef=$5 rep=$6 f before t rc=0
  case $prog in idle) prog=hnswlib+thread ;; third) prog=$THIRD ;; esac
  [ "$prog" != none ] && [[ "$BAD" != *" $prog "* ]] && [[ "$BAD" != *" $ds "* ]] || return 0
  f=$OUT/rec/$prog-$ds-m$m.jsonl
  if [[ $prog == hnswlib* ]]; then
    search "$ds" hnswlib "$m" "$ef" $PASS "$f" --rep "$rep" --slot p99-numa
    [ "$prog" = hnswlib ] || CMD=("$PY" -B -E -s "$P99" idle "${CMD[@]:3}")
  else
    search "$ds" "$u" "$m" "$ef" $PASS "$f" -rep "$rep" -slot p99-numa -expect "$S4/untimed/$u"
    [ "$prog" != vecindex+local ] || CMD=("$PY" -B -E -s "$P99" local "${CMD[@]}")
    [ "$prog" != vecindex+mapped ] || CMD[0]=$TMP/annbench-mapped
  fi
  before=$(cpu_stat) t=$(date +%s)
  "$PY" -B -E -s "$P99" watch --cpu "$CPU" --limit 150 --rec "$f" --log "$OUT/programs.txt" --out "$OUT/passes.tsv" \
    --point "$ds M $m ef $ef" --program "$prog" -- "${CMD[@]}" || rc=$?
  t=$(($(date +%s) - t))
  [ $t -le $LONGEST ] || LONGEST=$t
  if [ $rc = 0 ]; then
    record_cpu "$before" "$(cpu_stat)" "$prog" "$m" "$ef" "$rep" single
    return
  fi
  say "$prog on $ds M $m ef $ef rep $rep failed with status $rc:"
  tail -n 5 "$OUT/programs.txt"
  case $prog in vecindex | hnswlib) BAD+="$ds " ;; *) BAD+="$prog " ;; esac
  FAILED+="${FAILED:+, }$prog on $ds"
}

trap 'end $?' EXIT
trap 'REASON="stopped by a signal, or at the limit"; exit 1' TERM INT HUP
export PATH=$TOOLS/go/go/bin:$PATH GOTOOLCHAIN=local GOPATH=$TOOLS/gopath GOFLAGS=-mod=readonly
export OMP_NUM_THREADS=1 MKL_NUM_THREADS=1 OPENBLAS_NUM_THREADS=1
say "p99-numa on $W, $(left) s"
settings
check
third
mkdir -p "$OUT/rec"
printf 'end\tprogram\tM\tef\trep\tmode\tCPU\tbusy\tother CPUs of its core\tstolen\tall CPUs\tMHz\n' > "$OUT/cpu.tsv"
for rep in 1 2 3 4 5 6; do
  for p in "${!POINTS[@]}"; do
    read -r ds u m ef <<< "${POINTS[$p]}"
    [[ "$BAD" != *" $ds "* ]] || continue
    pick_cpu
    say "repetition $rep, $ds M $m ef $ef on CPU $CPU, sentinel $SPEED us"
    for prog in ${ORDERS[$(((rep + p) % 4))]}; do
      [ "$(left)" -gt $((LONGEST + 10)) ] || { say "no time for another pass"; break 3; }
      pass "$prog" "$ds" "$u" "$m" "$ef" "$rep"
    done
  done
done
