#!/bin/bash
# S4 on a rented Linux machine (D042, which amends D018 and D030): the library of this commit (BL)
# against hnswlib and against v0.4.0 (B2, 8c689cc) on S1's three sets, and vecindex's L2 (L2) against
# hnswlib's on sift-128-euclidean. Run it as root from a clone with its history:
#
#   bash bench/s4-slot.sh start     # everything, in the background; the same command goes on after a stop
#   bash bench/s4-slot.sh status    # how far it is
#
# W is the work directory (default ~/s4, outside git), TOOLS the one of the downloaded tools (~/s4-tools),
# CAP the seconds after the first start at which it stops (57600), JOBS the graphs built at once (8), SETS
# the datasets.
# TRIAL=1 runs every step on four small synthetic sets in ~/s4-trial, in about half an hour.
#
# Steps, each skipped once it is done: tools (g++, Go, D014's environment and hnswlib, against the hashes
# here and in py/conda-lock.txt); machine; binaries (B2 and BL with the bench/ tree of S3, 9abae61, so
# that they differ in the library only, and L2 with this commit's); pilot; data; graphs, on one thread
# each; untimed passes; the plan of the timed ones; one slot per set; reports. S1's graphs are built again
# and must have the SHA-256 of run-list.txt.
#
# A round is one point, a set, M and ef, searched by each program in turn, one process and one pass each,
# pinned to one CPU. Three repetitions run every round, their orders in ORDERS; then, at most four times,
# the rounds of the points at which a program has fewer than three valid passes. hnswlib's batch passes
# run at the end of the rounds at which it first reaches recall 0.90 and 0.95. Each round runs on the CPU
# that is fastest before it (pick_cpu). cpu.tsv records per pass what else ran on its core.
#
# It stops for good (exit 4) when a pass searched another graph or returned other IDs than its untimed
# pass, and before the next process when W/PAUSE exists (exit 5). An unfit machine ends it at the pilot
# (exit 3), another failure with exit 7. At every end it writes W/s4.tar.xz and its SHA-256.
set -euo pipefail
TRIAL=${TRIAL:-}
W=${W:-$HOME/s4${TRIAL:+-trial}} TOOLS=${TOOLS:-$HOME/s4-tools} CAP=${CAP:-57600} JOBS=${JOBS:-8}
REPO=$(cd "$(dirname "$0")/.." && pwd)
SRC=$W/src S4=$W/s4 DATA=$W/data GRAPHS=$W/graphs PY=$TOOLS/env/bin/python
RL=$SRC/bench-results/ann/run-list.txt S1=$SRC/bench-results/ann/rec PYR=$SRC/bench/py/annbench.py
B2=8c689cca49650cd32fce8b496413411fa0e8718e S3TREE=9abae61d23d64f2790d2d4f66f89b8e725fb1772
HNSWLIB=d9b3608c83d83b46c96e25088cb1d729b29dcfe9
GO_URL=https://dl.google.com/go/go1.27.3.linux-amd64.tar.gz
GO_SUM=65efbc80fdc1fa2cd2631cad5b481777a68e8725f34e89f50fc6ac714e379b40
MAMBA_URL=https://conda.anaconda.org/conda-forge/linux-64/micromamba-2.10.0-1.tar.bz2
MAMBA_SUM=ac4e93e4e20c41525042e7c789efc6a3a615a954dfed52afebe83ddafe4199ad
SIFT=sift-128-euclidean GLOVE=glove-100-angular YANDEX=yandex-200-cosine NYTIMES=nytimes-256-angular
SETS=${SETS:-$SIFT $GLOVE $YANDEX $NYTIMES}  # in the slots' order
EFS=10,20,40,80,120,200,400,600,800 EFC=500 PASS=10 PILOT=200000 RERUNS="4 5 6 7"
[ -z "$TRIAL" ] || { EFS=10,40,80; EFC=100; PASS=1; PILOT=20000; RERUNS=4; }
# The programs' order in repetitions 1 to 3, for the points in even and in odd places: in both each takes
# every place once, and the two run in opposite directions. On sift L2 takes BL's place, and B2 is left out.
ORDERS=("hnswlib BL B2" "BL B2 hnswlib" "B2 hnswlib BL" "hnswlib B2 BL" "B2 BL hnswlib" "BL hnswlib B2")
CPU="" SPEED="" PICK=""

say() { echo "$(date -u +%FT%TZ) $(awk -v s=$(($(date +%s) - ${START:-$(date +%s)})) 'BEGIN { printf "%.2f", s / 3600 }') h: $*"; }
left() { echo $((START + CAP - $(date +%s))); }
over() { [ "$(left)" -le 0 ]; }
limited() {  # command: stopped at the deadline; it stays in this process group, which finish and all end
  local s
  s=$(left)
  timeout --foreground $((s > 0 ? s : 1)) "$@"
}

step() {  # name command: runs the command unless it has run
  local mark=$S4/done/$1
  [ -e "$mark" ] && return 0
  over && return 0
  say "$1"
  shift
  "$@"
  over || touch "$mark"
}

download() {  # URL SHA-256 directory: extracts the archive into a new directory
  local dl=$TOOLS/download/${1##*/}
  rm -rf "$3" "$dl" && mkdir -p "$3" "$dl"
  curl -fsSL --retry 5 -o "$dl/archive" "$1"
  echo "$2  $dl/archive" | sha256sum -c --quiet
  tar -xf "$dl/archive" -C "$3"
  rm -rf "$dl"
}

tools() {
  [ -e "$TOOLS/done" ] && return 0
  local c missing=
  for c in g++ curl xz bzip2 objdump; do command -v $c > /dev/null || missing=1; done
  if [ -n "$missing" ]; then
    apt-get -qq update
    DEBIAN_FRONTEND=noninteractive apt-get -qq -y install --no-install-recommends g++ curl ca-certificates xz-utils bzip2 binutils > /dev/null
  fi
  download "$GO_URL" $GO_SUM "$TOOLS/go"
  download "$MAMBA_URL" $MAMBA_SUM "$TOOLS/mamba"
  rm -rf "$TOOLS/env"
  MAMBA_ROOT_PREFIX=$TOOLS/root "$TOOLS/mamba/bin/micromamba" create -y -q -p "$TOOLS/env" --file "$SRC/bench/py/conda-lock.txt"
  "$TOOLS/env/bin/pip" install -q --root-user-action ignore --no-build-isolation --no-deps "git+https://github.com/nmslib/hnswlib@$HNSWLIB"
  grep -q $HNSWLIB "$TOOLS"/env/lib/python3.12/site-packages/hnswlib-*.dist-info/direct_url.json
  touch "$TOOLS/done"
}

machine() {  # what a shared machine can differ in from S3's laptop
  local so
  so=$(ls "$TOOLS"/env/lib/python3.12/site-packages/hnswlib*.so)
  cores > "$S4/cores.txt"
  {
    uname -r
    lscpu
    grep -s . /sys/fs/cgroup/cpu.max /sys/fs/cgroup/memory.max /sys/fs/cgroup/cpuset.cpus.effective \
      /sys/fs/cgroup/cpu/cpu.cfs_quota_us /sys/fs/cgroup/memory/memory.limit_in_bytes \
      /sys/kernel/mm/transparent_hugepage/enabled /sys/devices/system/cpu/cpu0/cpufreq/scaling_governor || true
    grep Cpus_allowed_list /proc/self/status
    stat -f -c 'file system %T' "$W"
    echo "load $(cat /proc/loadavg)"
    df -h "$W" | tail -n 1
    g++ --version | head -n 1
    g++ -march=native -Q --help=target | grep -E '^ *-(march=|mavx2 |mavx512f )'
    echo "instructions of hnswlib on 512-bit registers: $(objdump -d "$so" | grep -c zmm)"
  } > "$S4/machine.txt"
  # vec runs its assembly on AVX2 and FMA and has no other; without them the run would time its Go code.
  [ "$(grep -m 1 '^flags' /proc/cpuinfo | tr ' ' '\n' | grep -c -x -e avx2 -e fma)" = 2 ] || { say "no AVX2 and FMA: unfit"; exit 3; }
}

cores() {  # per CPU: its number, the first CPU of its core, and 1 if this process may run on it
  local d c allowed=" " r t
  for r in $(sed -n 's/^Cpus_allowed_list:[[:space:]]*//p' /proc/self/status | tr , ' '); do
    allowed+="$(seq -s ' ' "${r%-*}" "${r#*-}") "
  done
  for d in /sys/devices/system/cpu/cpu[0-9]*; do
    c=${d##*/cpu}
    t=$(cat "$d/topology/thread_siblings_list" 2> /dev/null || echo "$c")
    echo "$c ${t%%[,-]*} $([[ $allowed == *" $c "* ]] && echo 1 || echo 0)"
  done
}

cpu_stat() { grep '^cpu[0-9]' /proc/stat; }

probe() {  # CPU: the mean of 200 of the Python runner's sentinels there, in microseconds
  taskset -c "$1" "$PY" -E -s -c 'import sys; sys.path.insert(0, sys.argv[1]); import annbench
print(sum(annbench.sentinel() for _ in range(200)) // 200000)' "$SRC/bench/py"
}

# Files do not tell which CPUs share a core on every machine, nor what a virtual machine's neighbors do, so
# the sentinel decides between the three cores that work least and the CPU of the round before, which stays
# unless another is 3% faster.
pick_cpu() {
  local a b c t new=
  a=$(cpu_stat) && sleep 1 && b=$(cpu_stat)
  SPEED=
  for c in $CPU $(awk '
      FNR == 1 { file++ }
      file == 1 { core[$1] = $2; ok[$1] = $3; next }
      { c = substr($1, 4); t = 0; for (i = 2; i <= 9; i++) t += $i; idle = $5 + $6 }
      file == 2 { t0[c] = t; idle0[c] = idle; next }
      t > t0[c] { busy[core[c]] += 1 - (idle - idle0[c]) / (t - t0[c]) }
      END { for (c in ok) if (ok[c] && !(core[c] in seen)) { seen[core[c]] = 1; printf "%.2f %d\n", busy[core[c]], c } }
    ' "$S4/cores.txt" <(echo "$a") <(echo "$b") | sort -k1,1n -k2,2nr | head -n 3 | cut -d' ' -f2); do
    t=$(probe "$c")
    if [ -z "$SPEED" ] || [ $((t * 103)) -lt $((SPEED * 100)) ]; then SPEED=$t new=$c; fi
  done
  CPU=$new
}

record_cpu() {  # before after, of cpu_stat, and the fields of the pass: a line of cpu.tsv
  local a=$1 b=$2 mhz
  shift 2
  mhz=$(awk -v c="$CPU" '$1 == "processor" { p = $3 } /^cpu MHz/ && p == c { print $4 }' /proc/cpuinfo)
  awk -v cpu="$CPU" -v pass="$*" -v mhz="${mhz:-none}" -v now="$(date -u +%FT%TZ)" '
    FNR == 1 { file++ }
    file == 1 { core[$1] = $2; next }
    { c = substr($1, 4); t = 0; for (i = 2; i <= 9; i++) t += $i; idle = $5 + $6 }
    file == 2 { t0[c] = t; idle0[c] = idle; steal0[c] = $9; next }
    t > t0[c] {
      b = 1 - (idle - idle0[c]) / (t - t0[c]); all += b; n++
      if (c == cpu) { own = b; steal = ($9 - steal0[c]) / (t - t0[c]) } else if (core[c] == core[cpu]) other += b
    }
    END {
      gsub(" ", "\t", pass)
      printf "%s\t%s\t%s\t%.3f\t%.3f\t%.3f\t%.3f\t%s\n", now, pass, cpu, own, other, steal, n ? all / n : 0, mhz
    }' "$S4/cores.txt" <(echo "$a") <(echo "$b") >> "$D/cpu.tsv"
}

annbench() {  # label commit tree: the binary of W/lib-<label>, its line of builds.tsv
  (cd "$W/lib-$1/bench" && go build -ldflags "-X main.commit=$2" -o "$W/bin/annbench-$1" ./cmd/annbench)
  # A tree inside a git repository would add +modified to the records' version, which no build has.
  [ -z "$(go version -m "$W/bin/annbench-$1" | grep 'vcs\.')" ] || { say "annbench-$1 holds a VCS stamp: W must lie outside git"; exit 2; }
  printf '%s\t%s\t%s\t%s\n' "$1" "$2" "$(sha256sum < "$W/bin/annbench-$1" | cut -d' ' -f1)" "$3"
}

binaries() {
  local u
  rm -rf "$W"/lib-* && mkdir -p "$W"/lib-{B2,BL} "$W/bin"
  git -C "$REPO" archive $B2 | tar -x -C "$W/lib-B2"
  git -C "$REPO" archive "$COMMIT" | tar -x -C "$W/lib-BL"
  cp -a "$W/lib-BL" "$W/lib-L2"
  for u in B2 BL; do
    rm -rf "$W/lib-$u/bench"
    git -C "$REPO" archive $S3TREE bench | tar -x -C "$W/lib-$u"
  done
  # The rows in the process's own memory, as hnswlib has them, where annbench maps their file (D042).
  for u in B2 BL L2; do
    sed -i 's/train, err = ann.MapMatrix\[/train, err = ann.ReadMatrix[/' "$W/lib-$u/bench/cmd/annbench/main.go"
    [ "$(grep -c 'train, err = ann.ReadMatrix\[' "$W/lib-$u/bench/cmd/annbench/main.go")" = 1 ] || { say "no loadSet to change in lib-$u"; exit 2; }
  done
  { annbench B2 $B2 $S3TREE+heap; annbench BL "$COMMIT" $S3TREE+heap; } > "$S4/builds.tsv"
  annbench L2 "$COMMIT" "$COMMIT+heap" > "$S4/l2.tsv"
}

pilot() {  # S1's, on fewer rows: six passes at each ef, of which five must be valid, their QPS within 10%
  local d=$W/pilot i bad
  D=$S4/pilot
  rm -rf "$d" "$D" && mkdir -p "$D/rec"
  "$W/bin/annbench-L2" synth -dir "$d" -n $PILOT -q 10000 -dim 100
  "$W/bin/annbench-L2" truth -dir "$d" -k 10 -workers "$JOBS"
  "$W/bin/annbench-L2" build -dir "$d" -efc 100 -graph "$d/graph" > /dev/null
  "$W/bin/annbench-L2" search -dataset pilot -dir "$d" -graph "$d/graph" -efc 100 -ef 40,200 -min-pass 0s -preheat 0s -out "$D/rec/untimed.jsonl"
  for i in 1 2 3 4 5 6; do
    pick_cpu
    taskset -c "$CPU" "$W/bin/annbench-L2" search -dataset pilot -dir "$d" -graph "$d/graph" -efc 100 -ef 40,200 -rep $i -slot pilot \
      -min-pass ${PASS}s -preheat ${PASS}s -out "$D/rec/timed.jsonl"
  done
  "$W/bin/annbench-L2" report -in "$D/rec" -out "$D/report" | tee "$D/report.txt"
  bad=$(awk '$3 == "single" && $8 >= 5 && $13 + 0 <= 10 { n++ } END { print n != 2 }' "$D/report.txt")
  if [ "$bad" = 1 ]; then
    [ -z "$TRIAL" ] || { say "the pilot failed; the trial goes on"; return 0; }
    say "the pilot failed: this machine is unfit, or was during these minutes"
    exit 3
  fi
  rm -rf "$d"
}

data() {  # dataset
  local ds=$1 d=$DATA/$1
  if [ -n "$TRIAL" ]; then
    "$W/bin/annbench-L2" synth -dir "$d" -n 10000 -q 500 -dim 32 -seed ${#ds}
    [ "$ds" != $SIFT ] || echo euclidean > "$d/space"
  else
    mkdir -p "$DATA/hdf5"
    "$W/bin/annbench-L2" fetch -name "$ds" -dir "$DATA/hdf5" -sums "$SRC/bench/data.sha256"
    "$PY" -E -s "$SRC/bench/py/convert.py" "$DATA/hdf5/$ds.hdf5" "$d"
    rm "$DATA/hdf5/$ds.hdf5"
  fi
  "$W/bin/annbench-L2" truth -dir "$d" -k 100 -workers "$JOBS"
  [ -n "$TRIAL" ] || "$W/bin/annbench-L2" check -dir "$d"
}

units() { if [ "$1" = $SIFT ]; then echo "L2 hnswlib"; else echo "BL B2 hnswlib"; fi; }  # dataset

# Of glove-100-angular, where no two rows are equal, BL and B2 build one graph, S1's. The other two sets
# have equal rows, of which BL makes chains (D036), so each searches its own.
graph() {  # dataset unit M: the graph's file
  local u=$2
  [ "$1" = $GLOVE ] && [ "$u" = B2 ] && u=BL
  echo "$GRAPHS/$1/$u-m$3"
}

series() {  # every dataset, unit and M, the longest builds first
  local ds m u
  for ds in $GLOVE $SIFT $YANDEX $NYTIMES; do
    [[ " $SETS " == *" $ds "* ]] || continue
    for m in 32 16; do for u in $(units $ds); do echo "$ds $u $m"; done; done
  done
}

search() {  # dataset unit M efs seconds file [flags]: a search's command, in CMD
  local ds=$1 u=$2 m=$3 ef=$4 s=$5 f=$6
  shift 6
  if [ "$u" = hnswlib ]; then
    CMD=("$PY" -E -s "$PYR" search --impl hnswlib --dataset "$ds" --dir "$DATA/$ds" --graph "$(graph "$ds" "$u" "$m")"
         --m "$m" --efc "$EFC" --ef "$ef" --min-pass "$s" --preheat "$s" --out "$f" "$@")
  else
    CMD=("$W/bin/annbench-$u" search -impl vecindex -dataset "$ds" -dir "$DATA/$ds" -graph "$(graph "$ds" "$u" "$m")"
         -m "$m" -efc "$EFC" -ef "$ef" -min-pass "${s}s" -preheat "${s}s" -out "$f" "$@")
  fi
}

build_one() {  # dataset unit M: the graph, on one thread; its record marks it as done
  local g out=$S4/build/$1-$2-m$3.json
  g=$(graph "$@")
  [ -e "$out" ] || [ "$1 $2" = "$GLOVE B2" ] && return 0
  if [ "$2" = hnswlib ]; then
    CMD=("$PY" -E -s "$PYR" build --impl hnswlib --dir "$DATA/$1" --m "$3" --efc "$EFC" --graph "$g")
  else
    CMD=("$W/bin/annbench-$2" build -impl vecindex -dir "$DATA/$1" -m "$3" -efc "$EFC" -graph "$g")
  fi
  limited "${CMD[@]}" > "$out.tmp" || return
  mv "$out.tmp" "$out"
  say "built $1 $2 M $3"
}

untimed_one() {  # dataset unit M: the untimed pass, S1's where the graph is S1's
  local f=$S4/untimed/$2/$1-m$3.jsonl
  [ -e "$f" ] && return 0
  if [ -z "$TRIAL" ] && { [ "$2" = B2 ] || [ "$1 $2" = "$GLOVE BL" ]; }; then
    cp "$S1/vecindex-$1-m$3.jsonl" "$f"
    return
  fi
  rm -f "$f.tmp"
  search "$1" "$2" "$3" $EFS 0 "$f.tmp"
  limited "${CMD[@]}" || return
  mv "$f.tmp" "$f"
}

queue() {  # command: runs it for every series, JOBS at once
  local ds u m rc
  while read -r ds u m; do
    while [ "$(jobs -rp | wc -l)" -ge "$JOBS" ]; do sleep 1; done
    "$1" "$ds" "$u" "$m" < /dev/null &
    PIDS+=($!)
  done < <(series)
  for m in "${PIDS[@]}"; do
    rc=0
    wait "$m" || rc=$?
    [ $rc = 0 ] || over || { say "$1: a job failed with status $rc"; exit 7; }
  done
  PIDS=()
}

graphs() {
  local ds u m want sum
  mkdir -p "$S4/build"
  for ds in $SETS; do mkdir -p "$GRAPHS/$ds"; done
  queue build_one
  over && return 0
  (cd "$GRAPHS" && sha256sum -- */*) > "$S4/graphs.sha256"
  [ -z "$TRIAL" ] || return 0
  while IFS=$'\t' read -r ds u m _ _ want; do
    [ "$u" = vecindex ] && [[ " $SETS " == *" $ds "* ]] || continue
    sum=$(sha256sum < "$(graph "$ds" B2 "$m")" | cut -d' ' -f1)
    [ "$sum" = "${want%$'\r'}" ] || stop "B2's graph of $ds at M $m: SHA-256 $sum, S1's is $want"
  done < "$RL"
  say "B2's graphs are S1's"
}

plan() {  # per series: the ef values up to the first with recall 0.99, and hnswlib's batch points
  mkdir -p "$S4"/untimed/{L2,BL,B2,hnswlib}
  queue untimed_one
  over && return 0
  "$PY" -E -s - "$S4/untimed" > "$S4/plan.tsv" <<'EOF'
import glob, json, os, sys

for f in sorted(glob.glob(os.path.join(sys.argv[1], "*", "*.jsonl"))):
    recs = sorted((json.loads(line) for line in open(f)), key=lambda r: r["ef"])
    n = next((i + 1 for i, r in enumerate(recs) if r["recall"] >= 0.99), len(recs))
    unit = os.path.basename(os.path.dirname(f))
    batch = []
    if unit == "hnswlib":
        batch = sorted({next((r["ef"] for r in recs if r["recall"] >= t), 0) for t in (0.90, 0.95)} - {0})
    print(recs[0]["dataset"], unit, recs[0]["m"], ",".join(str(r["ef"]) for r in recs[:n]), ",".join(map(str, batch)) or "-", sep="\t")
EOF
  cat "$S4/plan.tsv"
}

planned() {  # dataset unit M ef [batch]: whether the plan has the point
  awk -F'\t' -v ds="$1" -v u="$2" -v m="$3" -v ef="$4" -v col="${5:+5}" '
    $1 == ds && $2 == u && $3 == m && index("," $(col ? col : 4) ",", "," ef ",") { found = 1 } END { exit !found }' "$S4/plan.tsv"
}

points() {  # dataset: M and ef of its points
  awk -F'\t' -v ds="$1" '$1 == ds { n = split($4, e, ","); for (i = 1; i <= n; i++) print $3, e[i] }' "$S4/plan.tsv" | sort -k1n -k2n -u
}

slot() {  # dataset
  local ds=$1 rep m ef i n f again
  D=$S4/slot-$ds
  over && return 0
  [ -e "$D/done" ] && return 0
  mkdir -p "$D/rec"
  for f in "$S4"/untimed/*/"$ds"-m*.jsonl; do n=${f%/*}; cp "$f" "$D/rec/untimed-${n##*/}-${f##*/}"; done
  for f in "$D"/rec/timed-*.jsonl; do  # a killed process can leave part of a line
    [ -e "$f" ] || continue
    grep '}$' "$f" > "$f.tmp" || true
    mv "$f.tmp" "$f"
  done
  [ -e "$D/cpu.tsv" ] || printf 'end\tprogram\tM\tef\trep\tmode\tCPU\tbusy\tother CPUs of its core\tstolen\tall CPUs\tMHz\n' > "$D/cpu.tsv"
  [ -e "$D/machine.json" ] || "$W/bin/annbench-L2" machine > "$D/machine.json"
  echo "$(date -u +%FT%TZ) load $(cat /proc/loadavg)" >> "$D/start.txt"
  mapfile -t POINTS < <(points "$ds")
  for rep in 1 2 3; do
    for i in "${!POINTS[@]}"; do round "$ds" ${POINTS[$i]} $rep "$i"; done
    report || return 0
    ! over || return 0
  done
  for rep in $RERUNS; do
    again=0
    for i in "${!POINTS[@]}"; do
      short "$ds" ${POINTS[$i]} || continue
      round "$ds" ${POINTS[$i]} $rep "$i"
      again=1
    done
    [ $again = 1 ] || break
    report || return 0
    ! over || return 0
  done
  touch "$D/done"
  say "slot $ds done"
}

round() {  # dataset M ef rep place
  local ds=$1 m=$2 ef=$3 rep=$4 u
  PICK="$ds repetition $rep, point $(($5 + 1)) of ${#POINTS[@]}: M $m ef $ef"
  for u in ${ORDERS[$(($5 % 2 * 3 + (rep - 1) % 3))]}; do
    if [ "$ds" = $SIFT ]; then
      [ $u = B2 ] && continue
      [ $u = BL ] && u=L2
    fi
    ! planned "$ds" $u "$m" "$ef" || run "$ds" $u "$m" "$ef" "$rep"
  done
  ! planned "$ds" hnswlib "$m" "$ef" batch || run "$ds" hnswlib "$m" "$ef" "$rep" batch
}

name() { case $1 in hnswlib) echo hnswlib ;; L2) echo vecindex-BL ;; *) echo "vecindex-$1" ;; esac; }  # as report names it

valid() {  # dataset unit M ef mode: the valid passes in report.txt
  awk -v ds="$1" -v impl="$(name "$2")" -v m="$3" -v ef="$4:" -v mode="$5" '
    $1 == ds && $2 == impl && $3 == mode && $5 == m && $7 == ef { n = $8 } END { print n + 0 }' "$D/report.txt"
}

short() {  # dataset M ef: whether a program has fewer than three valid passes there
  local u
  for u in $(units "$1"); do
    planned "$1" "$u" "$2" "$3" && [ "$(valid "$1" "$u" "$2" "$3" single)" -lt 3 ] && return 0
  done
  planned "$1" hnswlib "$2" "$3" batch && [ "$(valid "$1" hnswlib "$2" "$3" batch)" -lt 3 ]
}

stop() {  # reason: a failed check ends the run for good
  say "$*" | tee "$S4/STOPPED"
  exit 4
}

run() {  # dataset unit M ef rep [batch]
  local ds=$1 u=$2 m=$3 ef=$4 rep=$5 batch=${6:-} f before rc=0
  f=$D/rec/timed-$(name "$u")-$ds-m$m${batch:+-batch}.jsonl
  grep -s -q -E "\"ef\": ?$ef,.*\"rep\": ?$rep," "$f" && return 0
  over && return 0
  [ ! -e "$W/PAUSE" ] || { say "PAUSE: stopped before $u"; exit 5; }
  if [ -n "$PICK" ]; then  # the round's first process
    pick_cpu
    say "$PICK on CPU $CPU, sentinel $SPEED us"
    PICK=""
  fi
  if [ "$u" = hnswlib ]; then
    search "$ds" "$u" "$m" "$ef" $PASS "$f" --rep "$rep" --slot "S4-${ds%%-*}" ${batch:+--batch}
  else
    search "$ds" "$u" "$m" "$ef" $PASS "$f" -rep "$rep" -slot "S4-${ds%%-*}" -expect "$S4/untimed/$u"
  fi
  before=$(cpu_stat)
  limited taskset -c "$CPU" "${CMD[@]}" >> "$D/slot.log" 2>&1 || rc=$?
  [ $rc != 4 ] || stop "$u $ds M $m ef $ef rep $rep: a timed pass searched another graph or returned other IDs than its untimed pass"
  over && return 0
  [ $rc = 0 ] || { tail -n 5 "$D/slot.log"; say "$u $ds M $m ef $ef rep $rep failed with status $rc"; exit 7; }
  record_cpu "$before" "$(cpu_stat)" "$u" "$m" "$ef" "$rep" "${batch:-single}"
}

checked_report() {  # out-prefix flags: annbench report to <prefix>.txt and <prefix>/
  local rc=0 out=$1
  shift
  "$W/bin/annbench-L2" report -builds "$S4/builds.tsv" -out "$out" "$@" > "$out.txt" 2>&1 || rc=$?
  [ $rc = 0 ] && return 0
  tail -n 20 "$out.txt"
  [ $rc != 4 ] || stop "annbench report: a timed pass searched another graph or returned other IDs than its untimed pass"
  say "annbench report failed with status $rc"
  exit 7
}

report() {  # the slot's report; false without a timed pass
  ls "$D"/rec/timed-*.jsonl > /dev/null 2>&1 || return 1
  checked_report "$D/report" -in "$D/rec"
  say "$(head -n 1 "$D/report.txt")"
}

reports() {  # report.txt and report/, over sift and glove, which D030's rules read, and all.txt and all/ over every set
  local ds in=() all=()
  for ds in $SETS; do
    ls "$S4/slot-$ds"/rec/timed-*.jsonl > /dev/null 2>&1 || continue
    all+=("$S4/slot-$ds/rec")
    [ "$ds" = $SIFT ] || [ "$ds" = $GLOVE ] && in+=("$S4/slot-$ds/rec")
  done
  [ ${#in[@]} = 0 ] || checked_report "$S4/report" -outcome -in "$(IFS=,; echo "${in[*]}")"
  [ ${#all[@]} = 0 ] || checked_report "$S4/all" -outcome -in "$(IFS=,; echo "${all[*]}")"
}

pack() {
  [ -d "$S4" ] || return 0
  cp "$W/log" "$S4/log.txt" 2> /dev/null
  tar -C "$W" --exclude=s4/done --exclude=s4/untimed --exclude='*.tmp' -cf - s4 | xz -9e > "$W/s4.tar.xz"
  (cd "$W" && sha256sum s4.tar.xz | tee s4.tar.xz.sha256 && stat -c '%n: %s bytes' s4.tar.xz)
  [ "$(stat -c %s "$W/s4.tar.xz")" -lt 1000000 ] || say "the archive is not under 1 MB"
}

finish() {  # status: the archive, and no process of this run left over
  local group
  set +e
  trap - EXIT
  pack
  say "ended with status $1"
  read -r _ _ _ _ group _ < /proc/$$/stat
  [ "$group" != $$ ] || { trap '' TERM; kill 0; }
  exit "$1"
}

running() {  # whether the run whose process is in W/pid is alive
  local pid
  read -r pid 2> /dev/null < "$W/pid" && [ -r "/proc/$pid/status" ] && ! grep -q '^State:.*Z' "/proc/$pid/status"
}

all() {
  local ds pid id
  cd /
  exec 9> "$W/lock"
  if ! flock -n 9; then
    running && { echo "already running"; exit 8; }
    # The run was killed and left processes, which would work beside the timed ones.
    read -r pid < "$W/pid"
    kill -- "-$pid" || true
    flock -w 30 9 || { echo "processes of the killed run $pid hold $W/lock"; exit 8; }
  fi
  echo $$ > "$W/pid"
  mkdir -p "$S4/done"
  [ -s "$S4/start-epoch" ] || date +%s > "$S4/start-epoch"
  START=$(cat "$S4/start-epoch")
  trap 'finish $?' EXIT
  [ ! -e "$S4/STOPPED" ] || { cat "$S4/STOPPED"; say "a failed check stopped this run: it does not go on"; exit 4; }

  COMMIT=$(git -C "$REPO" rev-parse HEAD)
  git -C "$REPO" diff --quiet HEAD || { say "$REPO has changes that no commit holds"; exit 2; }
  id="$COMMIT $(uname -n) $(grep -m 1 'model name' /proc/cpuinfo)"
  [ -e "$W/id" ] || { rm -rf "$SRC" && mkdir -p "$SRC" && git -C "$REPO" archive "$COMMIT" | tar -x -C "$SRC" && echo "$id" > "$W/id"; }
  [ "$(cat "$W/id")" = "$id" ] || { say "the run began at another commit or on another machine: $(cat "$W/id")"; exit 2; }
  echo "$COMMIT" > "$S4/commit"

  export PATH=$TOOLS/go/go/bin:$TOOLS/env/bin:$PATH GOTOOLCHAIN=local GOPATH=$TOOLS/gopath GOCACHE=$TOOLS/gocache GOFLAGS=-mod=readonly
  export OMP_NUM_THREADS=1 MKL_NUM_THREADS=1 OPENBLAS_NUM_THREADS=1
  PIDS=()
  say "commit $COMMIT, $(left) s left"
  step tools tools
  step machine machine
  step binaries binaries
  step pilot pilot
  for ds in $SETS; do step "data-$ds" data "$ds"; done
  step graphs graphs
  step plan plan
  [ ! -e "$S4/plan.tsv" ] || for ds in $SETS; do slot "$ds"; done
  reports
  ! over || say "the deadline has passed: what has not run stays out"
  say "done"
}

case ${1:-} in
  start)
    mkdir -p "$W"
    setsid nohup bash "$REPO/bench/s4-slot.sh" run >> "$W/log" 2>&1 < /dev/null &
    echo "log: $W/log" ;;
  status)
    if running; then echo "running"; else echo "not running"; fi
    tail -n 4 "$W/log"
    ls "$W/s4.tar.xz" 2> /dev/null || true ;;
  run) mkdir -p "$W" && all ;;
  *) echo "usage: s4-slot.sh start | status | run"; exit 2 ;;
esac
