"""Plan step 7: build the graphs, one thread each, and run each graph's
untimed pass over the ef grid, two jobs at a time within a memory budget.

  python -E -s sched.py ROOT QUIET [--dry]

ROOT holds bin/annbench, env/, c-5bcda5e/ (the Python runner's checkout),
data/ and step7/; QUIET is the path of the PM's QUIET file.

Jobs run in the order of JOBS below; a job starts when a lane is free, its
build (for a pass) is done, QUIET and ROOT/PAUSE are absent (and, for a
coder/hnsw build, ROOT/HOLD-CODER), and the
estimated memory of the running jobs plus its own stays within BUDGET.
A build's estimate is calibrated per implementation by the build peaks
measured so far; a pass's estimate is its build's peak. A job estimated over
BUDGET is held for the PM's word, not run. coder/hnsw builds over 3 h or
2.5 GiB are stopped and recorded (plan §7).
Resumable: done.jsonl lists finished jobs, which are skipped.
"""

import json
import os
import subprocess
import sys
import time

R, QUIET = sys.argv[1], sys.argv[2]
GO = f"{R}/bin/annbench"
PY = [f"{R}/env/bin/python", "-E", "-s", f"{R}/c-5bcda5e/bench/py/annbench.py"]
PAUSE = f"{R}/PAUSE"
HOLD_CODER = f"{R}/HOLD-CODER"  # coder/hnsw builds wait while it exists: after the exclusive slots (PM, 2026-12-07)
OUT = f"{R}/step7"
GiB = 1 << 30
BUDGET = 3.0 * GiB
CODER_TIME, CODER_MEM = 3 * 3600, 2.5 * GiB
EFS = "10,20,40,80,120,200,400,600,800"
SETS = {"nytimes-256-angular": (289_761, 256), "glove-100-angular": (1_183_514, 100), "yandex-200-cosine": (1_000_000, 200)}
ENV = dict(os.environ, OMP_NUM_THREADS="1", MKL_NUM_THREADS="1", OPENBLAS_NUM_THREADS="1", GOMAXPROCS="1")


def estimate(impl, ds, m):
    """Peak RSS in bytes before calibration: the mapped rows plus the index."""
    n, d = SETS[ds]
    rows = n * d * 4
    return {"vecindex": rows + n * 20 * m, "hnswlib": 2 * rows + n * (8 * m + 12) + 0.1 * GiB,
            "faiss": 2 * rows + n * 9 * m + 0.3 * GiB, "coder-hnsw": rows + n * 100 * m}[impl]


def duration(impl, ds, m):
    """Build seconds before calibration, scaled from the pilot's vecindex
    build (1M × 100, M 16: 1,689 s on one thread)."""
    n, d = SETS[ds]
    return 1689 * n / 1e6 * (0.3 + 0.7 * d / 100) * (1.5 if m == 32 else 1) * {"vecindex": 1, "hnswlib": 0.7, "faiss": 1, "coder-hnsw": 3}[impl]


def graph(impl, ds, m):
    return f"{OUT}/graphs/{ds}/{impl}-m{m}"


def command(kind, impl, ds, m):
    g, d = graph(impl, ds, m), f"{R}/data/{ds}"
    if impl in ("vecindex", "coder-hnsw"):
        if kind == "build":
            return [GO, "build", "-impl", impl, "-dir", d, "-m", str(m), "-efc", "500", "-graph", g]
        return [GO, "search", "-impl", impl, "-dataset", ds, "-dir", d, "-graph", g, "-m", str(m), "-efc", "500",
                "-ef", EFS, "-rep", "0", "-out", f"{OUT}/rec/{impl}-{ds}-m{m}.jsonl"]
    if kind == "build":
        return PY + ["build", "--impl", impl, "--dir", d, "--m", str(m), "--efc", "500", "--graph", g]
    return PY + ["search", "--impl", impl, "--dataset", ds, "--dir", d, "--graph", g, "--m", str(m), "--efc", "500",
                 "--ef", EFS, "--rep", "0", "--out", f"{OUT}/rec/{impl}-{ds}-m{m}.jsonl"]


# Small sets first, so every implementation's memory is measured before its large builds.
# coder/hnsw runs on nytimes only (PM, 2026-12-07): its nytimes M 16 build passed 1.76 h unfinished,
# so on glove and yandex duration() puts it over the 3 h cap.
JOBS = [(kind, impl, ds, m) for ds in SETS for m in (16, 32) for impl in ("vecindex", "hnswlib", "faiss", "coder-hnsw")
        for kind in ("build", "search") if impl != "coder-hnsw" or ds == "nytimes-256-angular"]


def log(*a):
    print(time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), *a, flush=True)


def rss(pid):
    try:
        with open(f"/proc/{pid}/status") as f:
            return next(int(l.split()[1]) * 1024 for l in f if l.startswith("VmRSS:"))
    except (FileNotFoundError, StopIteration):
        return 0


def main(dry):
    os.makedirs(f"{OUT}/rec", exist_ok=True)
    for ds in SETS:
        os.makedirs(f"{OUT}/graphs/{ds}", exist_ok=True)
    done_path = f"{OUT}/done.jsonl"
    done = {}
    if os.path.exists(done_path):
        for l in open(done_path):
            r = json.loads(l)
            done[tuple(r["job"])] = r
    scale, tscale = {}, {}  # implementation: measured peak over estimate (largest), seconds over estimate (last)
    for r in done.values():
        if r["status"] == "ok" and r["job"][0] == "build":
            scale[r["job"][1]] = max(scale.get(r["job"][1], 0), r["peak"] / estimate(*r["job"][1:]))
            tscale[r["job"][1]] = r["seconds"] / duration(*r["job"][1:])

    def est(j):
        if j[0] == "search":  # coder/hnsw's Import copies the rows beside the mapped ones
            n, d = SETS[j[2]]
            extra = n * d * 4 if j[1] == "coder-hnsw" else 0
            return done.get(("build",) + j[1:], {}).get("peak", estimate(*j[1:])) + extra
        e = estimate(*j[1:]) * max(1.0, scale.get(j[1], 1.0))
        return min(e, CODER_MEM) if j[1] == "coder-hnsw" else e

    held = [j for j in JOBS if j not in done and j[0] == "build" and est(j) > BUDGET]
    for j in held:
        log("held for the PM's word, estimate over budget:", *j, f"{est(j) / GiB:.2f} GiB")
    todo = [j for j in JOBS if j not in done and j not in held and ("build",) + j[1:] not in held and not (j[0] == "search" and done.get(("build",) + j[1:], {}).get("status", "ok") != "ok")]
    if dry:
        for j in todo:
            print(*j, f"{est(j) / GiB:.2f} GiB", f"{duration(*j[1:]) / 3600:.2f} h" if j[0] == "build" else "")
        print(f"builds {sum(duration(*j[1:]) for j in todo if j[0] == 'build') / 3600:.1f} h on one thread")
        return
    running = {}  # pid: (job, Popen, start, estimate, log file)
    stopping = set()
    while todo or running:
        for pid, (j, p, t0, e, lf) in list(running.items()):
            mem = rss(pid)
            if j[:2] == ("build", "coder-hnsw") and pid not in stopping and (time.time() - t0 > CODER_TIME or mem > CODER_MEM):
                log("stop", *j, f"after {time.time() - t0:.0f} s at {mem / GiB:.2f} GiB")
                stopping.add(pid)
                os.kill(pid, 9)  # not p.kill(): Popen.kill polls first and can reap the child before wait4
            got, status, ru = os.wait4(pid, os.WNOHANG)
            if got == 0:
                continue
            lf.close()
            peak = ru.ru_maxrss * 1024
            ok = os.waitstatus_to_exitcode(status) == 0
            r = {"job": list(j), "status": "ok" if ok else f"exit {os.waitstatus_to_exitcode(status)}", "seconds": round(time.time() - t0, 1),
                 "peak": peak, "estimate": round(e), "end": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())}
            with open(done_path, "a") as f:
                f.write(json.dumps(r) + "\n")
            log("end", *j, r["status"], f"{r['seconds']} s, peak {peak / GiB:.2f} GiB")
            done[j] = r
            if ok and j[0] == "build":
                scale[j[1]] = max(scale.get(j[1], 0), peak / estimate(*j[1:]))
                tscale[j[1]] = r["seconds"] / duration(*j[1:])
            del running[pid]
            if not ok and j[0] == "build":
                todo = [t for t in todo if t != ("search",) + j[1:]]
        used = sum(max(e, rss(pid)) for pid, (_, _, _, e, _) in running.items())
        hold = os.path.exists(HOLD_CODER)
        ready = [j for j in todo if (j[0] == "build" and not (hold and j[1] == "coder-hnsw"))
                 or done.get(("build",) + j[1:], {}).get("status") == "ok"]
        if ready and len(running) < 2 and not os.path.exists(QUIET) and not os.path.exists(PAUSE):
            j = next((j for j in ready if used + est(j) <= BUDGET), None)
            if j is not None:
                lf = open(f"{OUT}/{'-'.join(map(str, j))}.log", "w")
                p = subprocess.Popen(command(*j), stdout=lf, stderr=subprocess.STDOUT, env=ENV)
                running[p.pid] = (j, p, time.time(), est(j), lf)
                todo.remove(j)
                eta = f", about {duration(*j[1:]) * tscale.get(j[1], 1) / 3600:.1f} h" if j[0] == "build" else ""
                log("start", *j, f"estimate {est(j) / GiB:.2f} GiB{eta}, running {used / GiB:.2f} GiB")
                continue
            if not running:  # nothing fits even alone: hold it and its pass for the PM
                for h in [j for j in ready if est(j) > BUDGET]:
                    log("held for the PM's word, estimate over budget:", *h, f"{est(h) / GiB:.2f} GiB")
                    held.append(h)
                    todo = [t for t in todo if t[1:] != h[1:]]
        time.sleep(10)
    log("all done; held:", held)


if __name__ == "__main__":
    main("--dry" in sys.argv)
