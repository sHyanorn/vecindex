#!/bin/bash
# S4's timed slot (D029; its rule is D030), on S3's laptop under S3's protocol (docs/BENCHMARKS.md,
# D018): vecindex's L2 graphs against hnswlib's space l2 on sift-128-euclidean, and this commit's
# inner-product search (BL) against S3's B2 on glove-100-angular's S1 graphs. W is the work directory,
# outside any git repository.
#
#   W=<dir> DATA=<dir> GRAPHS=<dir> PY=<python> bash s4-slot.sh prep <tree tar> <B2 tar> <S3 tree tar>
#   W=<dir> DATA=<dir> GRAPHS=<dir> PY=<python> [CPU=2] [CAP=<s>] [DRY=1] bash <W>/src/bench/s4-slot.sh run
#
# Every tar is a `git archive` of a commit. prep extracts the tree tar, the commit of this script, to
# W/src. It builds annbench-B2 from B2 8c689cc's library and annbench-BL from this commit's, each with
# the bench/ tree of S3's tree 9abae61, as S3 built B2, so that the two differ in the library only, and
# writes W/s4/builds.tsv (B2, then BL); and annbench-L2 from W/src, which runs and reports L2. Each
# carries -X main.commit=<its library's commit>, so L2's records name BL's commit. It fetches sift-128-euclidean into DATA/hdf5 against
# bench/data.sha256, converts it to DATA/sift-128-euclidean, computes its truth and checks the file's
# neighbors against it. It builds vecindex's L2 graphs with BL and hnswlib's l2 graphs at M 16 and 32
# and efConstruction 500 into GRAPHS/sift-128-euclidean, the four builds at once, one thread each,
# records their SHA-256 and runs one untimed pass of each at every ef into W/s4/untimed. It checks
# glove-100-angular's S1 graphs in GRAPHS against the run list. A step whose output is there is skipped.
# run checks the binaries and graphs, waits up to 20 min for an idle machine (exit 3 if not), records
# it, then runs 3 repetitions of each dataset and M, one process each pinned to vCPU CPU: hnswlib and
# L2 on sift-128-euclidean, B2 and BL on glove-100-angular, their order reversed in the second
# repetition; then one batch pass per hnswlib series; then, at most twice, every point short of 3
# valid single-query passes or of 1 valid batch pass again (rep 4, then 5). Every timed vecindex pass
# is checked as it ends against its untimed pass, W/s4/untimed's on sift and S1's on glove (annbench
# search -expect), and `annbench report` checks every timed pass after each round: a difference
# stops the slot for good (exit 4). Before each process it stops when W/PAUSE exists (exit 5) or CAP
# seconds have passed since the slot's first start (exit 6; default 10800). Resumable: a (process,
# rep) whose records are all there is skipped, a partial one dropped and run again.
# The slot ends with W/s4/report.txt and W/s4/report/tables.md: the QPS at recall 0.90 and 0.95 of
# L2, named vecindex-BL there, and hnswlib on sift-128-euclidean with their ratio, and C1, BL against B2
# on glove, whose median r S4's rule reads; the status C1's line gives is D018's rule's, which S4 does
# not apply.
set -euo pipefail
W=${W:?work directory}
SRC=$W/src S4=$W/s4
RL=$SRC/bench-results/ann/run-list.txt UNTIMED=$SRC/bench-results/ann/rec PYR=$SRC/bench/py/annbench.py
B2=8c689cca49650cd32fce8b496413411fa0e8718e S3TREE=9abae61d23d64f2790d2d4f66f89b8e725fb1772
SIFT=sift-128-euclidean GLOVE=glove-100-angular EFS=10,20,40,80,120,200,400,600,800

commit_of() {  # tar: the commit it was archived from
  local c
  c=$(git get-tar-commit-id < "$1") || true
  [ -n "$c" ] || { echo "$1 is no git archive of a commit" >&2; exit 2; }
  echo "$c"
}

same_script() {
  cmp -s "$0" "$SRC/bench/s4-slot.sh" || { echo "$0 differs from $SRC/bench/s4-slot.sh, the tree prep took"; exit 2; }
}

build_annbench() {  # label commit library tree: annbench from the library's bench/ tree; prints builds.tsv's line
  local label=$1 commit=$2 lib=$3
  (cd "$lib/bench" && go build -ldflags "-X main.commit=$commit" -o "$W/bin/annbench-$label" ./cmd/annbench)
  # A tree inside a git repository would add +modified to the records' version, which no build has.
  go version -m "$W/bin/annbench-$label" | grep -q 'vcs\.' && { echo "annbench-$label holds a VCS stamp: W must lie outside git"; exit 2; }
  printf '%s\t%s\t%s\t%s\n' "$label" "$commit" "$(sha256sum < "$W/bin/annbench-$label" | cut -d' ' -f1)" "$4"
}

prep() {
  [ $# -eq 3 ] || { echo "prep takes the tars of the tree, B2 and S3's tree"; exit 2; }
  DATA=${DATA:?dataset directories} GRAPHS=${GRAPHS:?graph directories} PY=${PY:?python of the conda environment}
  local tree m impl sum
  ! ls -d "$S4"/rec > /dev/null 2>&1 || { echo "$S4 holds a slot's records: its builds stay"; exit 2; }
  tree=$(commit_of "$1")
  [ "$(commit_of "$2")" = "$B2" ] || { echo "$2 is no archive of B2 $B2"; exit 2; }
  [ "$(commit_of "$3")" = "$S3TREE" ] || { echo "$3 is no archive of S3's tree $S3TREE"; exit 2; }
  rm -rf "$SRC" "$W/lib-B2" "$W/lib-BL" && mkdir -p "$SRC" "$W/lib-B2" "$W/lib-BL" "$W/bin" "$S4/untimed"
  tar -xf "$1" -C "$SRC" && tar -xf "$2" -C "$W/lib-B2" && tar -xf "$1" -C "$W/lib-BL"
  same_script
  rm -rf "$W/lib-B2/bench" "$W/lib-BL/bench"
  tar -xf "$3" -C "$W/lib-B2" bench && tar -xf "$3" -C "$W/lib-BL" bench
  { build_annbench B2 "$B2" "$W/lib-B2" "$S3TREE"; build_annbench BL "$tree" "$W/lib-BL" "$S3TREE"; } > "$S4/builds.tsv"
  build_annbench L2 "$tree" "$SRC" "$tree" > "$S4/l2.tsv"
  cat "$S4/builds.tsv" "$S4/l2.tsv"

  awk -F'\t' '{ sub(/\r$/, "") } $1 == "'$GLOVE'" && $2 == "vecindex" { print $3, $6 }' "$RL" | while read -r m want; do
    sum=$(sha256sum < "$GRAPHS/$GLOVE/vecindex-m$m" | cut -d' ' -f1)
    [ "$sum" = "$want" ] || { echo "$GLOVE/vecindex-m$m: SHA-256 $sum, run list $want"; exit 4; }
  done
  echo "$GLOVE's vecindex graphs equal to the run list"

  mkdir -p "$DATA/hdf5" "$GRAPHS/$SIFT"
  "$W/bin/annbench-L2" fetch -name "$SIFT" -dir "$DATA/hdf5" -sums "$SRC/bench/data.sha256"
  [ -f "$DATA/$SIFT/space" ] || "$PY" -E -s "$SRC/bench/py/convert.py" "$DATA/hdf5/$SIFT.hdf5" "$DATA/$SIFT"
  [ -f "$DATA/$SIFT/truth-dist.f64" ] || "$W/bin/annbench-L2" truth -dir "$DATA/$SIFT" -k 100 -workers "$(nproc)"
  "$W/bin/annbench-L2" check -dir "$DATA/$SIFT"

  export GOMAXPROCS=1 OMP_NUM_THREADS=1 MKL_NUM_THREADS=1 OPENBLAS_NUM_THREADS=1
  local pids=()
  for m in 16 32; do
    [ -f "$S4/build-vecindex-m$m.json" ] || { "$W/bin/annbench-L2" build -impl vecindex -dir "$DATA/$SIFT" -m $m -efc 500 \
      -graph "$GRAPHS/$SIFT/vecindex-m$m" > "$S4/build-vecindex-m$m.json" & pids+=($!); }
    [ -f "$S4/build-hnswlib-m$m.json" ] || { "$PY" -E -s "$PYR" build --impl hnswlib --dir "$DATA/$SIFT" --m $m --efc 500 \
      --graph "$GRAPHS/$SIFT/hnswlib-m$m" > "$S4/build-hnswlib-m$m.json" & pids+=($!); }
  done
  for p in "${pids[@]}"; do
    wait "$p" || { echo "a build failed: the outputs of the builds in $S4 are partial; remove them and run prep again"; exit 7; }
  done
  (cd "$GRAPHS/$SIFT" && sha256sum vecindex-m16 vecindex-m32 hnswlib-m16 hnswlib-m32) > "$S4/graphs.sha256"
  for m in 16 32; do
    for impl in vecindex hnswlib; do
      local f=$S4/untimed/$impl-$SIFT-m$m.jsonl
      [ -f "$f" ] && continue
      if [ $impl = vecindex ]; then
        "$W/bin/annbench-L2" search -impl vecindex -dataset $SIFT -dir "$DATA/$SIFT" -graph "$GRAPHS/$SIFT/vecindex-m$m" \
          -m $m -efc 500 -ef $EFS -min-pass 0s -preheat 0s -out "$f.tmp"
      else
        "$PY" -E -s "$PYR" search --impl hnswlib --dataset $SIFT --dir "$DATA/$SIFT" --graph "$GRAPHS/$SIFT/hnswlib-m$m" \
          --m $m --efc 500 --ef $EFS --min-pass 0 --preheat 0 --out "$f.tmp"
      fi
      mv "$f.tmp" "$f"
    done
  done
  echo "$(date -u +%FT%TZ) prep done"
}

slot() {
  DATA=${DATA:?dataset directories} GRAPHS=${GRAPHS:?graph directories} PY=${PY:?python of the conda environment}
  CPU=${CPU:-2} DRY=${DRY:-} CAP=${CAP:-10800}
  D=$S4${DRY:+-dry}
  [ ! -e "$D/STOPPED" ] || { cat "$D/STOPPED"; echo "slot S4 stopped at a failed check: it does not resume"; exit 4; }
  mkdir -p "$D/rec"
  local label commit want sum
  while IFS=$'\t' read -r label commit want _; do
    sum=$(sha256sum < "$W/bin/annbench-$label" | cut -d' ' -f1)
    [ "$sum" = "$want" ] || { echo "annbench-$label: SHA-256 $sum, builds.tsv $want"; exit 2; }
  done < <(cat "$S4/builds.tsv" "$S4/l2.tsv")
  (cd "$GRAPHS/$SIFT" && sha256sum -c --quiet "$S4/graphs.sha256") || { echo "$SIFT's graphs differ from prep's"; exit 2; }
  export GOMAXPROCS=1 OMP_NUM_THREADS=1 MKL_NUM_THREADS=1 OPENBLAS_NUM_THREADS=1
  cp --update=none "$S4"/untimed/*.jsonl "$UNTIMED"/vecindex-$GLOVE-m*.jsonl "$D/rec/"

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
    [ -f "$D/machine.json" ] || "$W/bin/annbench-L2" machine > "$D/machine.json"
    [ -f "$D/start-epoch" ] || date -u +%s > "$D/start-epoch"
    START=$(cat "$D/start-epoch")
  fi
  echo "slot S4: $SIFT by hnswlib and L2, $GLOVE by B2 and BL, M 16 and 32; cap $CAP s, $(($(date -u +%s) - START)) s used"

  local rep ds m u short again
  for rep in 1 2 3; do
    for ds in $SIFT $GLOVE; do
      for m in 16 32; do
        for u in $(units "$ds" "$rep"); do run "$ds" "$u" "$m" "$(efs "$ds" "$u" "$m")" "$rep"; done
      done
    done
    report
  done
  for m in 16 32; do run $SIFT hnswlib "$m" $EFS 1 batch; done
  report
  for rep in 4 5; do
    [ -n "$DRY" ] && break
    again=0
    for ds in $SIFT $GLOVE; do
      for m in 16 32; do
        for u in $(units "$ds" "$rep"); do
          short=$(short "$ds" "$u" "$m" single 3)
          [ -n "$short" ] && { run "$ds" "$u" "$m" "$short" "$rep"; again=1; }
        done
        [ $ds = $SIFT ] || continue
        short=$(short "$ds" hnswlib "$m" batch 1)
        [ -n "$short" ] && { run "$ds" hnswlib "$m" "$short" "$rep" batch; again=1; }
      done
    done
    [ $again = 1 ] || break
    report
  done
  [ -n "$DRY" ] || "$W/bin/annbench-L2" report -builds "$S4/builds.tsv" -outcome -in "$D/rec" -out "$S4/report" > "$S4/report.txt"
  echo "$(date -u +%FT%TZ) slot S4 done"
  cat /proc/loadavg
}

units() {  # dataset rep: the units in the repetition's order
  local a=hnswlib b=L2
  [ "$1" = $GLOVE ] && a=B2 b=BL
  if [ $(($2 % 2)) = 0 ]; then echo "$b $a"; else echo "$a $b"; fi
}

name() {  # unit: as report names it
  case $1 in hnswlib) echo hnswlib ;; L2) echo vecindex-BL ;; *) echo "vecindex-$1" ;; esac
}

efs() {  # dataset unit M: the ef values, the run list's on glove
  [ "$1" = $SIFT ] && { echo $EFS; return; }
  awk -F'\t' -v ds="$1" -v m="$3" '{ sub(/\r$/, "") } $1 == ds && $2 == "vecindex" && $3 == m { print $4 }' "$RL"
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
  echo "slot S4 stopped at a failed check; its records stay and it does not resume"
  exit 4
}

run() {  # dataset unit M efs rep [batch]
  local ds=$1 u=$2 m=$3 efs=$4 rep=$5 batch=${6:-}
  local f=$D/rec/timed-$(name "$u")-$ds-m$m${batch:+-batch}.jsonl n have cmd rc=0 expect=$S4/untimed
  [ "$ds" = $GLOVE ] && expect=$UNTIMED
  n=$(tr , '\n' <<< "$efs" | wc -l)
  have=$(grep -c -E "\"rep\": ?$rep," "$f" 2> /dev/null || true)
  [ "${have:-0}" -ge "$n" ] && return 0
  if [ "${have:-0}" -gt 0 ]; then grep -v -E "\"rep\": ?$rep," "$f" > "$f.tmp" || true; mv "$f.tmp" "$f"; fi
  [ -e "$W/PAUSE" ] && { echo "$(date -u +%FT%TZ) PAUSE: stopped before $u $ds M $m rep $rep"; exit 5; }
  [ $(($(date -u +%s) - START)) -ge "$CAP" ] && { echo "$(date -u +%FT%TZ) cap: stopped before $u $ds M $m rep $rep"; exit 6; }
  case $u in
    hnswlib) cmd=("$PY" -E -s "$PYR" search --impl hnswlib --dataset "$ds" --dir "$DATA/$ds" --graph "$GRAPHS/$ds/hnswlib-m$m"
                  --m "$m" --efc 500 --ef "$efs" --rep "$rep" --slot S4 --out "$f" ${batch:+--batch}) ;;
    *) cmd=("$W/bin/annbench-$u" search -impl vecindex -dataset "$ds" -dir "$DATA/$ds" -graph "$GRAPHS/$ds/vecindex-m$m"
            -m "$m" -efc 500 -ef "$efs" -rep "$rep" -slot S4 -expect "$expect" -out "$f") ;;
  esac
  echo "$(date -u +%FT%TZ) $u $ds M $m rep $rep ef $efs${batch:+ batch}"
  if [ -n "$DRY" ]; then echo "  taskset -c $CPU ${cmd[*]}"; return 0; fi
  taskset -c "$CPU" "${cmd[@]}" >> "$D/slot.log" 2>&1 || rc=$?
  [ $rc = 0 ] && return 0
  tail -n 5 "$D/slot.log"
  [ $rc = 4 ] && stop "$u $ds M $m rep $rep: a timed pass searched another graph or returned other IDs than its untimed pass"
  echo "$u $ds M $m rep $rep failed with status $rc: slot stopped"
  exit 7
}

report() {
  [ -n "$DRY" ] && return 0
  local rc=0
  "$W/bin/annbench-L2" report -builds "$S4/builds.tsv" -in "$D/rec" -out "$D/report" > "$D/report.txt" 2>&1 || rc=$?
  [ $rc = 0 ] && { head -n 1 "$D/report.txt"; return 0; }
  tail -n 20 "$D/report.txt"
  [ $rc = 4 ] && stop "annbench report: a timed pass searched another graph or returned other IDs than its untimed pass"
  echo "annbench report failed with status $rc: slot stopped"
  exit 7
}

case ${1:-} in
  prep) shift; prep "$@" ;;
  run) same_script; slot ;;
  *) echo "usage: s4-slot.sh prep <tree tar> <B2 tar> <S3 tree tar> | run"; exit 2 ;;
esac
