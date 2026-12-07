"""Run list and slot forecast from step 7's untimed passes.
usage: python -E -s forecast.py DONE_JSONL REC_DIR > run-list.txt

Run list: each series (dataset, implementation, M) up to its first ef with recall >= 0.99, coder/hnsw's up to
ef 400 (D015), with its graph's SHA-256. Forecast per slot (A glove; B nytimes and yandex): 3 repetitions of one process per series, each
loading its graph, preheating 30 s in whole runs of the query set at its first ef, then per ef 1,000 warmup
queries and a pass of whole runs adding up to at least 10 s; one batch process per hnswlib and faiss series
(load plus one call per ef, an upper bound for the headline points); 10% of the passes run again; up to
20 min of idle wait before the start. Two estimates: "busy" uses the untimed passes' times as measured, beside
other jobs; "quiet" scales them by the slot median of the fourth pilot's Go sentinels (0.920 ms) over each Go
pass's median sentinel, and the Python passes by the median of that ratio over the dataset's Go passes."""
import glob
import json
import math
import statistics
import sys

DONE, REC = sys.argv[1], sys.argv[2]
QUIET_SENT, MIN_PASS, PREHEAT, WARMUP, REPS, RERUN, IDLE = 0.920e6, 10.0, 30.0, 1000, 3, 0.10, 20 * 60
SLOTS = {"A": ("glove-100-angular",), "B": ("nytimes-256-angular", "yandex-200-cosine")}

done = {}
for line in open(DONE):
    r = json.loads(line)
    done[tuple(r["job"])] = r

series = {}
for f in sorted(glob.glob(f"{REC}/*.jsonl")):
    recs = sorted((json.loads(l) for l in open(f)), key=lambda r: r["ef"])
    cut = next((i for i, r in enumerate(recs) if r["recall"] >= 0.99 or (r["impl"] == "coder-hnsw" and r["ef"] == 400)), len(recs) - 1)
    r0 = recs[0]
    series[(r0["dataset"], r0["impl"], r0["m"])] = (recs, recs[: cut + 1])

go_ratio = {}
for (ds, impl, m), (recs, _) in series.items():
    if recs[0]["lang"] == "go":
        go_ratio.setdefault(ds, []).extend(QUIET_SENT / statistics.median(r["sentinel_ns"]) for r in recs)
go_ratio = {ds: statistics.median(v) for ds, v in go_ratio.items()}

print("dataset\timpl\tM\tef timed\trecall at last ef\tgraph SHA-256")
for (ds, impl, m), (recs, run) in sorted(series.items()):
    g = {r["graph_sha256"] for r in recs}
    assert len(g) == 1, (ds, impl, m, g)
    print(f"{ds}\t{impl}\t{m}\t{','.join(str(r['ef']) for r in run)}\t{run[-1]['recall']:.5f}\t{g.pop()}")

print()
for slot, sets in SLOTS.items():
    tot = {"busy": 0.0, "quiet": 0.0}
    procs = 0
    for (ds, impl, m), (recs, run) in sorted(series.items()):
        if ds not in sets:
            continue
        job = done[("search", impl, ds, m)]
        measured = sum(r["total_ns"] / 1e9 * (1 + r["warmup"] / r["queries"]) for r in recs)
        load = max(0.0, job["seconds"] - measured)
        for name in tot:
            scale = 1.0
            t = []
            for r in run:
                s = 1.0
                if name == "quiet":
                    s = QUIET_SENT / statistics.median(r["sentinel_ns"]) if r["lang"] == "go" else go_ratio[ds]
                t.append(r["total_ns"] / 1e9 * s)
            scale = s
            pre = math.ceil(PREHEAT / t[0]) * t[0]
            passes = sum(math.ceil(MIN_PASS / x) * x for x in t)
            warm = sum(x * WARMUP / run[0]["queries"] for x in t)
            proc = load * scale + pre + warm + passes
            batch = load * scale + sum(t) if impl in ("hnswlib", "faiss") else 0.0
            tot[name] += REPS * proc + RERUN * REPS * passes + batch
        procs += REPS
    print(f"slot {slot} ({', '.join(sets)}): {procs} processes; quiet {tot['quiet'] / 3600:.2f} h, busy {tot['busy'] / 3600:.2f} h, "
          f"each plus up to {IDLE / 60:.0f} min of idle wait; quiet ratio Go passes {', '.join(f'{d} {go_ratio[d]:.2f}' for d in sets if d in go_ratio)}")
