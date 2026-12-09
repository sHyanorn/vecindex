#!/bin/bash
# S3's timed slots (docs/BENCHMARKS.md, S3; D018): vecindex's builds B0, B1 and B2 and hnswlib on
# S1's graphs and run list. W is the work directory.
#
#   W=<dir> GRAPHS=<dir> bash s3-slot.sh prep <tree tar> <B0 tar> <B1 tar> <B2 tar>
#   W=<dir> DATA=<dir> GRAPHS=<dir> PY=<python> SLOT=<name> [SETS=<datasets>] [CPU=2] [CAP=<s>] [DRY=1] \
#     bash <W>/src/bench/s3-slot.sh run
#   W=<dir> bash <W>/src/bench/s3-slot.sh report
#
# Every tar is a `git archive` of a commit, whose id git get-tar-commit-id reads, so none holds an
# uncommitted change. prep extracts the tree tar, the commit of this script, to W/src, whose bench/
# tree, run list, S1's untimed records and Python runner every step uses, and refuses to run from
# another copy of this script. It refuses builds other than B0 30ece5f, B1 b49d6a7 and B2 8c689cc,
# in that order, and a work directory whose slots have begun. It builds annbench from each build's
# library and W/src's bench/ tree with -X main.commit=<commit> (W lies outside any git repository,
# so that the version is that commit alone), writes W/s3/builds.tsv (label, commit, SHA-256 of the
# binary, the tree's commit) and checks every vecindex and hnswlib graph of the run list against its
# SHA-256 there.
# run checks the binaries against builds.tsv, waits up to 20 min for an idle machine (1 min load
# < 0.5 and 5 min < 1.0, read every 30 s; exit 3 if not), records the machine, then runs 3
# repetitions of every dataset and M of the slot: hnswlib, B0, B1 and B2, one process each pinned
# to vCPU CPU, in the repetition's order in ORDERS; then one batch pass per hnswlib series;
# then, at most twice, every point short of 3 valid single-query passes or of 1 valid batch pass
# again (rep 4, then 5). Slot A runs glove-100-angular, slot B nytimes-256-angular and
# yandex-200-cosine. A slot run once more under D018's rule 4 takes a new name that starts with its
# letter, such as A2, and runs only the datasets SETS names, each of which the report over all slots
# must list for a rerun.
# Every timed vecindex pass is checked as it ends (annbench search -expect): its graph and the
# SHA-256 of its IDs, 10 per query, equal S1's untimed pass's, and each later run of the query set
# returned the first run's IDs query by query. A difference, or a failed check of `annbench report`
# after each round, stops the slot for good (exit 4): W/s3/slot-<SLOT>/STOPPED says why, every
# record stays as it is, and the slot does not resume. A process that fails otherwise stops the slot
# with exit 7. Records go to W/s3/slot-<SLOT>/rec beside copies of S1's untimed records. Resumable:
# a (process, rep) whose records are all there is skipped, a partial one dropped and run again.
# Before each process it stops when W/PAUSE exists (exit 5) or CAP seconds have passed since the
# slot's first start, which its start-epoch file keeps (exit 6; default 5400 for A and 9900 for B,
# D018's caps).
# DRY=1 prints the commands and runs nothing, in W/s3-dry; a rerun reads W/s3/report.txt as it is.
# report writes the report over all slots under W/s3, the outcome of D018's rule included, to
# W/s3/report and W/s3/report.txt, and prints its sentinel, outcome and rerun lines.
set -euo pipefail
W=${W:?work directory}
SRC=$W/src
RL=$SRC/bench-results/ann/run-list.txt UNTIMED=$SRC/bench-results/ann/rec PYR=$SRC/bench/py/annbench.py
BUILDS=(30ece5f455edea9f780d6dbd8c9c79678bf22941 b49d6a7fb389e34e124a63da4a8f35820515b925
  8c689cca49650cd32fce8b496413411fa0e8718e)
# The processes' order in repetitions 1, 2 and 3 (D018, amended 2026-12-09): rows 1 to 3 of a
# Williams square on hnswlib, B0, B1 and B2. Each unit takes another place in each repetition, and no
# unit runs directly after the same unit twice. The rounds run again, 4 and 5, take rows 1 and 2.
ORDERS=("hnswlib B0 B2 B1" "B0 B1 hnswlib B2" "B1 B2 B0 hnswlib")

commit_of() {  # tar: the commit it was archived from
  local c
  c=$(git get-tar-commit-id < "$1") || true
  [ -n "$c" ] || { echo "$1 is no git archive of a commit" >&2; exit 2; }
  echo "$c"
}

same_script() {
  cmp -s "$0" "$SRC/bench/s3-slot.sh" || { echo "$0 differs from $SRC/bench/s3-slot.sh, the tree prep took"; exit 2; }
}

prep() {
  [ $# -eq 4 ] || { echo "prep takes the tars of the tree, B0, B1 and B2"; exit 2; }
  GRAPHS=${GRAPHS:?graph directories}
  local tree_tar=$1 tree i commit lib sum
  shift
  ! ls -d "$W"/s3/slot-* > /dev/null 2>&1 || { echo "$W/s3 holds slots: their builds stay"; exit 2; }
  tree=$(commit_of "$tree_tar")
  local tars=("$@")
  for i in 0 1 2; do
    commit=$(commit_of "${tars[$i]}")
    [ "$commit" = "${BUILDS[$i]}" ] || { echo "B$i: ${tars[$i]} holds $commit, S3's B$i is ${BUILDS[$i]}"; exit 2; }
  done
  rm -rf "$SRC" && mkdir -p "$SRC" "$W/bin" "$W/s3" && tar -xf "$tree_tar" -C "$SRC"
  same_script
  : > "$W/s3/builds.tsv.tmp"
  for i in 0 1 2; do
    lib=$W/lib-B$i
    rm -rf "$lib" && mkdir -p "$lib" && tar -xf "${tars[$i]}" -C "$lib"
    rm -rf "$lib/bench" && cp -a "$SRC/bench" "$lib/bench"
    (cd "$lib/bench" && go build -ldflags "-X main.commit=${BUILDS[$i]}" -o "$W/bin/annbench-B$i" ./cmd/annbench)
    # A tree inside a git repository would add +modified to the records' version, which no build has.
    go version -m "$W/bin/annbench-B$i" | grep -q 'vcs\.' && { echo "annbench-B$i holds a VCS stamp: W must lie outside git"; exit 2; }
    sum=$(sha256sum < "$W/bin/annbench-B$i" | cut -d' ' -f1)
    printf 'B%d\t%s\t%s\t%s\n' "$i" "${BUILDS[$i]}" "$sum" "$tree" >> "$W/s3/builds.tsv.tmp"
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
  local dirs
  dirs=$(ls -d "$W"/s3/slot-*/rec 2> /dev/null | paste -sd, -) || true
  [ -n "$dirs" ] || { echo "no slot has run under $W/s3"; exit 2; }
  "$W/bin/annbench-B0" report -builds "$W/s3/builds.tsv" -outcome -in "$dirs" -out "$W/s3/report" > "$W/s3/report.txt"
  grep -E '^(S3-.* Go sentinel median|C[0-9]+, |Rule 4 reruns)' "$W/s3/report.txt"
}

slot() {
  DATA=${DATA:?dataset directories} GRAPHS=${GRAPHS:?graph directories} PY=${PY:?python of the conda environment}
  SLOT=${SLOT:?slot name} CPU=${CPU:-2} DRY=${DRY:-} SETS=${SETS:-}
  local all cap ds
  case $SLOT in
    A*) all="glove-100-angular" cap=5400 ;;
    B*) all="nytimes-256-angular yandex-200-cosine" cap=9900 ;;
    *) echo "a slot's name starts with A or B"; exit 2 ;;
  esac
  CAP=${CAP:-$cap}
  if [ "$SLOT" = A ] || [ "$SLOT" = B ]; then
    [ -z "$SETS" ] || { echo "slot $SLOT runs all its datasets; SETS is for a rerun"; exit 2; }
    SETS=$all
  else
    [ -n "$SETS" ] || { echo "slot $SLOT is a rerun (rule 4): SETS must name the datasets it runs"; exit 2; }
    [ -n "$DRY" ] || report_all
    [ -f "$W/s3/report.txt" ] || { echo "no report over the slots in $W/s3"; exit 2; }
    for ds in $SETS; do
      [[ " $all " == *" $ds "* ]] || { echo "$ds is no dataset of slot ${SLOT:0:1}"; exit 2; }
      grep -q -E "^Rule 4 reruns:.* $ds( |\$)" "$W/s3/report.txt" || { echo "the report over the slots runs $ds no more"; exit 2; }
    done
  fi
  D=$W/s3${DRY:+-dry}/slot-$SLOT
  [ ! -e "$D/STOPPED" ] || { cat "$D/STOPPED"; echo "slot S3-$SLOT stopped at a failed check: it does not resume"; exit 4; }
  mkdir -p "$D/rec"
  local label commit want sum
  LABELS=()
  while IFS=$'\t' read -r label commit want _; do
    sum=$(sha256sum < "$W/bin/annbench-$label" | cut -d' ' -f1)
    [ "$sum" = "$want" ] || { echo "annbench-$label: SHA-256 $sum, builds.tsv $want"; exit 2; }
    LABELS+=("$label")
  done < "$W/s3/builds.tsv"
  UNITS=(hnswlib "${LABELS[@]}")
  export GOMAXPROCS=1 OMP_NUM_THREADS=1 MKL_NUM_THREADS=1 OPENBLAS_NUM_THREADS=1
  for ds in $SETS; do cp --update=none "$UNTIMED"/vecindex-"$ds"-m*.jsonl "$UNTIMED"/hnswlib-"$ds"-m*.jsonl "$D/rec/"; done
  mapfile -t G < <(awk -F'\t' -v sets=" $SETS " '{ sub(/\r$/, "") } NF == 6 && $2 == "vecindex" && index(sets, " " $1 " ") { print $1, $3 }' "$RL")

  START=$(date -u +%s)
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
    [ -f "$D/start-epoch" ] || date -u +%s > "$D/start-epoch"
    START=$(cat "$D/start-epoch")
  fi
  echo "slot S3-$SLOT: $SETS; ${#G[@]} pairs of dataset and M, each run by ${UNITS[*]}; cap $CAP s, $(($(date -u +%s) - START)) s used"

  local rep g m u short again
  for rep in 1 2 3; do
    for g in "${G[@]}"; do
      read -r ds m <<< "$g"
      for u in ${ORDERS[rep - 1]}; do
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
      for u in ${ORDERS[(rep - 1) % 3]}; do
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

stop() {  # reason: a failed check ends the slot for good
  echo "$(date -u +%FT%TZ) $*" | tee -a "$D/STOPPED"
  echo "slot S3-$SLOT stopped at a failed check; its records stay and it does not resume"
  exit 4
}

run() {  # dataset unit M efs rep [batch]
  local ds=$1 u=$2 m=$3 efs=$4 rep=$5 batch=${6:-}
  local f=$D/rec/timed-$(name "$u")-$ds-m$m${batch:+-batch}.jsonl n have cmd rc=0
  n=$(tr , '\n' <<< "$efs" | wc -l)
  have=$(grep -c -E "\"rep\": ?$rep," "$f" 2> /dev/null || true)
  [ "${have:-0}" -ge "$n" ] && return 0
  if [ "${have:-0}" -gt 0 ]; then grep -v -E "\"rep\": ?$rep," "$f" > "$f.tmp" || true; mv "$f.tmp" "$f"; fi
  [ -e "$W/PAUSE" ] && { echo "$(date -u +%FT%TZ) PAUSE: stopped before $u $ds M $m rep $rep"; exit 5; }
  [ $(($(date -u +%s) - START)) -ge "$CAP" ] && { echo "$(date -u +%FT%TZ) cap: stopped before $u $ds M $m rep $rep"; exit 6; }
  case $u in
    hnswlib) cmd=("$PY" -E -s "$PYR" search --impl hnswlib --dataset "$ds" --dir "$DATA/$ds" --graph "$GRAPHS/$ds/hnswlib-m$m"
                  --m "$m" --efc 500 --ef "$efs" --rep "$rep" --slot "S3-$SLOT" --out "$f" ${batch:+--batch}) ;;
    *) cmd=("$W/bin/annbench-$u" search -impl vecindex -dataset "$ds" -dir "$DATA/$ds" -graph "$GRAPHS/$ds/vecindex-m$m"
            -m "$m" -efc 500 -ef "$efs" -rep "$rep" -slot "S3-$SLOT" -expect "$UNTIMED" -out "$f") ;;
  esac
  echo "$(date -u +%FT%TZ) $u $ds M $m rep $rep ef $efs${batch:+ batch}"
  if [ -n "$DRY" ]; then echo "  taskset -c $CPU ${cmd[*]}"; return 0; fi
  taskset -c "$CPU" "${cmd[@]}" >> "$D/slot.log" 2>&1 || rc=$?
  [ $rc = 0 ] && return 0
  tail -n 5 "$D/slot.log"
  [ $rc = 4 ] && stop "$u $ds M $m rep $rep: a timed pass searched another graph or returned other IDs than S1's untimed pass"
  echo "$u $ds M $m rep $rep failed with status $rc: slot stopped"
  exit 7
}

report() {
  [ -n "$DRY" ] && return 0
  local rc=0
  "$W/bin/annbench-B0" report -builds "$W/s3/builds.tsv" -in "$D/rec" -out "$D/report" > "$D/report.txt" 2>&1 || rc=$?
  [ $rc = 0 ] && { head -n 1 "$D/report.txt"; return 0; }
  tail -n 20 "$D/report.txt"
  [ $rc = 4 ] && stop "annbench report: a timed pass searched another graph or returned other IDs than its untimed pass"
  echo "annbench report failed with status $rc: slot stopped"
  exit 7
}

case ${1:-} in
  prep) shift; prep "$@" ;;
  run) same_script; slot ;;
  report) same_script; report_all ;;
  *) echo "usage: s3-slot.sh prep <tree tar> <B0 tar> <B1 tar> <B2 tar> | run | report"; exit 2 ;;
esac
