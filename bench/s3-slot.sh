#!/bin/bash
# S3's timed slots (docs/BENCHMARKS.md, S3; D018): vecindex's builds B0, B1 and B2 and hnswlib on
# S1's graphs and run list. W is the work directory; this script's checkout gives the bench/ tree
# of every build, the run list and S1's untimed records.
#
#   W=<dir> GRAPHS=<dir> bash s3-slot.sh prep <B0 tar> <B1 tar> <B2 tar>
#   W=<dir> DATA=<dir> GRAPHS=<dir> PY=<python> SLOT=<name> [SETS=<datasets>] [CPU=2] [CAP=<s>] [DRY=1] \
#     bash s3-slot.sh run
#   W=<dir> bash s3-slot.sh report
#
# prep takes `git archive` tars of the three commits, reads each tar's commit, builds annbench from
# that commit's library and this checkout's bench/ tree with -X main.commit=<commit> (W lies outside
# any git repository, so that the version is that commit alone), writes W/s3/builds.tsv (label,
# commit, SHA-256 of the binary) and checks every vecindex and hnswlib graph of the run list against
# its SHA-256 there.
# run checks the binaries against builds.tsv, waits up to 20 min for an idle machine (1 min load
# < 0.5 and 5 min < 1.0, read every 30 s; exit 3 if not), records the machine, then runs 3
# repetitions of every dataset and M of the slot: hnswlib, B0, B1 and B2, one process each pinned
# to vCPU CPU, their order rotated by one per repetition; then one batch pass per hnswlib series;
# then, at most twice, every point short of 3 valid single-query passes or of 1 valid batch pass
# again (rep 4, then 5). A slot whose name starts with A runs glove-100-angular, with B
# nytimes-256-angular and yandex-200-cosine, unless SETS names the datasets; a slot run once more
# under D018's rule 4 takes a new name, such as A2. Every timed vecindex pass is checked as it ends
# (annbench search -expect): its graph and the SHA-256 of its IDs, 10 per query, equal S1's
# untimed pass's, and each later run of the query set returned the first run's IDs query by query.
# A difference stops the slot (exit 4), as does a failed check of `annbench report` after each
# round. Records go to W/s3/slot-<SLOT>/rec beside copies of S1's untimed records. Resumable: a
# (process, rep) whose records are all there is skipped, a partial one dropped and run again.
# Before each process it stops when W/PAUSE exists (exit 5) or CAP seconds have passed since the
# start (exit 6; default 5400 for A and 9900 for B, D018's caps).
# DRY=1 prints the commands and runs nothing, in W/s3-dry.
# report writes the report over every slot under W/s3 to W/s3/report and W/s3/report.txt.
set -euo pipefail
W=${W:?work directory}
SRC=$(cd "$(dirname "$0")/.." && pwd)
RL=$SRC/bench-results/ann/run-list.txt UNTIMED=$SRC/bench-results/ann/rec PYR=$SRC/bench/py/annbench.py

prep() {
  [ $# -eq 3 ] || { echo "prep takes the tars of B0, B1 and B2"; exit 2; }
  GRAPHS=${GRAPHS:?graph directories}
  mkdir -p "$W/bin" "$W/s3"
  local i=0 tar commit lib sum
  : > "$W/s3/builds.tsv.tmp"
  for tar in "$@"; do
    commit=$(git get-tar-commit-id < "$tar")
    [ -n "$commit" ] || { echo "$tar names no commit"; exit 2; }
    lib=$W/lib-B$i
    rm -rf "$lib" && mkdir -p "$lib" && tar -xf "$tar" -C "$lib"
    rm -rf "$lib/bench" && cp -a "$SRC/bench" "$lib/bench"
    (cd "$lib/bench" && go build -ldflags "-X main.commit=$commit" -o "$W/bin/annbench-B$i" ./cmd/annbench)
    # A tree inside a git repository would add +modified to the records' version, which no build has.
    go version -m "$W/bin/annbench-B$i" | grep -q 'vcs\.' && { echo "annbench-B$i holds a VCS stamp: W must lie outside git"; exit 2; }
    printf 'B%d\t%s\t%s\n' "$i" "$commit" "$(sha256sum < "$W/bin/annbench-B$i" | cut -d' ' -f1)" >> "$W/s3/builds.tsv.tmp"
    i=$((i + 1))
  done
  mv "$W/s3/builds.tsv.tmp" "$W/s3/builds.tsv"
  cat "$W/s3/builds.tsv"
  awk -F'\t' '{ sub(/\r$/, "") } NF == 6 && ($2 == "vecindex" || $2 == "hnswlib") { print $1, $2, $3, $6 }' "$RL" | while read -r ds impl m want; do
    sum=$(sha256sum < "$GRAPHS/$ds/$impl-m$m" | cut -d' ' -f1)
    [ "$sum" = "$want" ] || { echo "$ds/$impl-m$m: SHA-256 $sum, run list $want"; exit 4; }
  done
  echo "every graph equal to the run list"
}

report_all() {
  "$W/bin/annbench-B0" report -builds "$W/s3/builds.tsv" -in "$(ls -d "$W"/s3/slot-*/rec | paste -sd, -)" \
    -out "$W/s3/report" > "$W/s3/report.txt"
  grep -E '^C[0-9]+, ' "$W/s3/report.txt"
}

slot() {
  DATA=${DATA:?dataset directories} GRAPHS=${GRAPHS:?graph directories} PY=${PY:?python of the conda environment}
  SLOT=${SLOT:?slot name} CPU=${CPU:-2} DRY=${DRY:-}
  local sets cap
  case $SLOT in
    A*) sets="glove-100-angular" cap=5400 ;;
    B*) sets="nytimes-256-angular yandex-200-cosine" cap=9900 ;;
    *) sets="" cap=9900 ;;
  esac
  SETS=${SETS:-$sets} CAP=${CAP:-$cap}
  [ -n "$SETS" ] || { echo "SETS names no dataset"; exit 2; }
  D=$W/s3${DRY:+-dry}/slot-$SLOT
  mkdir -p "$D/rec"
  local label commit want sum
  LABELS=()
  while IFS=$'\t' read -r label commit want; do
    sum=$(sha256sum < "$W/bin/annbench-$label" | cut -d' ' -f1)
    [ "$sum" = "$want" ] || { echo "annbench-$label: SHA-256 $sum, builds.tsv $want"; exit 2; }
    LABELS+=("$label")
  done < "$W/s3/builds.tsv"
  UNITS=(hnswlib "${LABELS[@]}")
  export GOMAXPROCS=1 OMP_NUM_THREADS=1 MKL_NUM_THREADS=1 OPENBLAS_NUM_THREADS=1
  for ds in $SETS; do cp --update=none "$UNTIMED"/vecindex-"$ds"-m*.jsonl "$UNTIMED"/hnswlib-"$ds"-m*.jsonl "$D/rec/"; done
  mapfile -t G < <(awk -F'\t' -v sets=" $SETS " '{ sub(/\r$/, "") } NF == 6 && $2 == "vecindex" && index(sets, " " $1 " ") { print $1, $3 }' "$RL")
  echo "slot S3-$SLOT: $SETS; ${#G[@]} pairs of dataset and M, each run by ${UNITS[*]}; cap $CAP s"

  if [ -z "$DRY" ]; then
    local end=$((SECONDS + 1200)) l1 l5 l15
    while :; do
      read -r l1 l5 l15 _ < /proc/loadavg
      awk -v a="$l1" -v b="$l5" 'BEGIN { exit !(a < 0.5 && b < 1.0) }' && break
      [ $SECONDS -ge $end ] && { echo "$(date -u +%FT%TZ) not idle within 20 min: load $l1 $l5 $l15"; exit 3; }
      sleep 30
    done
    echo "$(date -u +%FT%TZ) start load: 1 min $l1, 5 min $l5, 15 min $l15" | tee -a "$D/start-load.txt"
    [ -f "$D/machine.json" ] || "$W/bin/annbench-B0" machine > "$D/machine.json"
    SECONDS=0
  fi

  local rep g ds m u i short again
  for rep in 1 2 3; do
    for g in "${G[@]}"; do
      read -r ds m <<< "$g"
      for ((i = 0; i < ${#UNITS[@]}; i++)); do
        u=${UNITS[$(((i + rep - 1) % ${#UNITS[@]}))]}
        run "$ds" "$u" "$m" "$(efs "$ds" "$u" "$m")" "$rep"
      done
    done
    report
  done
  for g in "${G[@]}"; do
    read -r ds m <<< "$g"
    run "$ds" hnswlib "$m" "$(efs "$ds" hnswlib "$m")" 1 batch
  done
  report
  for rep in 4 5; do
    [ -n "$DRY" ] && break
    again=0
    for g in "${G[@]}"; do
      read -r ds m <<< "$g"
      for u in "${UNITS[@]}"; do
        short=$(short "$ds" "$u" "$m" single 3)
        [ -n "$short" ] && { run "$ds" "$u" "$m" "$short" "$rep"; again=1; }
      done
      short=$(short "$ds" hnswlib "$m" batch 1)
      [ -n "$short" ] && { run "$ds" hnswlib "$m" "$short" "$rep" batch; again=1; }
    done
    [ $again = 1 ] || break
    report
  done
  echo "$(date -u +%FT%TZ) slot S3-$SLOT done"
  cat /proc/loadavg
}

impl() { if [ "$1" = hnswlib ]; then echo hnswlib; else echo vecindex; fi; }
name() { if [ "$1" = hnswlib ]; then echo hnswlib; else echo "vecindex-$1"; fi; }  # as report names it

efs() {  # dataset unit M: the run list's ef values
  awk -F'\t' -v ds="$1" -v impl="$(impl "$2")" -v m="$3" '{ sub(/\r$/, "") } $1 == ds && $2 == impl && $3 == m { print $4 }' "$RL"
}

short() {  # dataset unit M mode need: the ef values with fewer than need valid passes in report.txt
  awk -v ds="$1" -v impl="$(name "$2")" -v m="$3" -v efs="$(efs "$1" "$2" "$3")" -v mode="$4" -v need="$5" '
    $3 == mode && $9 == "valid" { sub(":", "", $7); n[$1 " " $2 " " $5 " " $7] = $8 }
    END { k = split(efs, e, ","); out = ""
          for (i = 1; i <= k; i++) if (n[ds " " impl " " m " " e[i]] + 0 < need) out = out (out == "" ? "" : ",") e[i]
          print out }' "$D/report.txt"
}

run() {  # dataset unit M efs rep [batch]
  local ds=$1 u=$2 m=$3 efs=$4 rep=$5 batch=${6:-}
  local f=$D/rec/timed-$(name "$u")-$ds-m$m${batch:+-batch}.jsonl n have cmd
  n=$(tr , '\n' <<< "$efs" | wc -l)
  have=$(grep -c -E "\"rep\": ?$rep," "$f" 2>/dev/null || true)
  [ "${have:-0}" -ge "$n" ] && return 0
  if [ "${have:-0}" -gt 0 ]; then grep -v -E "\"rep\": ?$rep," "$f" > "$f.tmp" || true; mv "$f.tmp" "$f"; fi
  [ -e "$W/PAUSE" ] && { echo "$(date -u +%FT%TZ) PAUSE: stopped before $u $ds M $m rep $rep"; exit 5; }
  [ $SECONDS -ge "$CAP" ] && { echo "$(date -u +%FT%TZ) cap: stopped before $u $ds M $m rep $rep"; exit 6; }
  case $u in
    hnswlib) cmd=("$PY" -E -s "$PYR" search --impl hnswlib --dataset "$ds" --dir "$DATA/$ds" --graph "$GRAPHS/$ds/hnswlib-m$m"
                  --m "$m" --efc 500 --ef "$efs" --rep "$rep" --slot "S3-$SLOT" --out "$f" ${batch:+--batch}) ;;
    *) cmd=("$W/bin/annbench-$u" search -impl vecindex -dataset "$ds" -dir "$DATA/$ds" -graph "$GRAPHS/$ds/vecindex-m$m"
            -m "$m" -efc 500 -ef "$efs" -rep "$rep" -slot "S3-$SLOT" -expect "$UNTIMED" -out "$f") ;;
  esac
  echo "$(date -u +%FT%TZ) $u $ds M $m rep $rep ef $efs${batch:+ batch}"
  if [ -n "$DRY" ]; then echo "  taskset -c $CPU ${cmd[*]}"; return 0; fi
  taskset -c "$CPU" "${cmd[@]}" >> "$D/slot.log" 2>&1 || { tail -n 5 "$D/slot.log"; echo "$u $ds M $m rep $rep failed: slot stopped"; exit 4; }
}

report() {
  [ -n "$DRY" ] && return 0
  "$W/bin/annbench-B0" report -builds "$W/s3/builds.tsv" -in "$D/rec" -out "$D/report" > "$D/report.txt" 2>&1 \
    || { tail -n 20 "$D/report.txt"; echo "check failed: slot stopped"; exit 4; }
  head -n 1 "$D/report.txt"
}

case ${1:-} in
  prep) shift; prep "$@" ;;
  run) slot ;;
  report) report_all ;;
  *) echo "usage: s3-slot.sh prep <B0 tar> <B1 tar> <B2 tar> | run | report"; exit 2 ;;
esac
