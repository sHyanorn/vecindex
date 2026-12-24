"""The parts of bench/p99-numa.sh that a shell does badly (D043).

usage:
  python p99numa.py local COMMAND...        run COMMAND under a memory policy that NUMA balancing skips
  python p99numa.py idle RUNNER.py ARGS...  run a Python program beside a thread that sleeps
  python p99numa.py watch --cpu N --limit SECONDS --rec FILE.jsonl --log FILE --out passes.tsv
                          --point NAME --program NAME -- COMMAND...
  python p99numa.py judge --passes passes.tsv --nodes N --balancing N
"""

import argparse
import collections
import ctypes
import datetime
import json
import os
import re
import runpy
import statistics
import subprocess
import sys
import threading
import time

SET_MEMPOLICY, MPOL_LOCAL = 238, 4  # amd64
EVERY = 0.5  # seconds between two looks at a process: one look costs it a few microseconds
STEADY = 4  # looks with the same memory before the pages of each node are counted

COLUMNS = ("end point program rep CPU node threads QPS p50_us p99_us p99/p50 faults seconds faults/s "
           "NUMA_scans MB_per_node sentinel_us recall process_s").split()
VECINDEX, HNSWLIB, IDLE, LOCAL, MAPPED = "vecindex", "hnswlib", "hnswlib+thread", "vecindex+local", "vecindex+mapped"
PROGRAMS = (VECINDEX, HNSWLIB, IDLE, LOCAL, MAPPED)
GAP = 1.2  # vecindex's p99/p50 over hnswlib's from which on there is something to explain


def local(cmd):
    """MPOL_LOCAL places pages as without a policy, and balancing skips what a policy covers. It survives exec."""
    libc = ctypes.CDLL(None, use_errno=True)
    if libc.syscall(SET_MEMPOLICY, MPOL_LOCAL, None, 0) != 0:
        sys.exit(f"set_mempolicy: {os.strerror(ctypes.get_errno())}")
    os.execvp(cmd[0], cmd)


def idle(argv):
    threading.Thread(target=threading.Event().wait, daemon=True).start()
    sys.argv = argv
    sys.path.insert(0, os.path.dirname(argv[0]))
    runpy.run_path(argv[0], run_name="__main__")


Look = collections.namedtuple("Look", "time faults threads rss scans")


def parse_stat(text):
    """Minor faults, threads and resident pages from /proc/PID/stat. The name in it can hold spaces and brackets."""
    f = text.rpartition(")")[2].split()
    return int(f[7]), int(f[17]), int(f[21])


def look(pid):
    with open(f"/proc/{pid}/stat") as f:
        faults, threads, rss = parse_stat(f.read())
    try:
        with open(f"/proc/{pid}/sched") as f:
            m = re.search(r"mm->numa_scan_seq\s*:\s*(\d+)", f.read())
    except OSError:
        m = None
    return Look(time.time(), faults, threads, rss, int(m[1]) if m else None)


def node_megabytes(text):
    """The megabytes on each node from /proc/PID/numa_maps."""
    kb = collections.Counter()
    for line in text.splitlines():
        size = re.search(r"kernelpagesize_kB=(\d+)", line)
        for node, pages in re.findall(r"\bN(\d+)=(\d+)", line):
            kb[int(node)] += int(pages) * int(size[1] if size else 4)
    return " ".join(f"N{n}={kb[n] // 1024}" for n in sorted(kb))


def window(looks, start, seconds):
    """The first and the last look that surely lie in the timed part. start is in whole seconds and
    precedes the untimed 1,000 queries, which take under a second."""
    inside = [k for k in looks if start + 2 <= k.time <= start + seconds]
    return (inside[0], inside[-1]) if len(inside) > 1 and inside[-1].time - inside[0].time >= 1 else None


def node_of(cpu):
    try:
        return next(n[4:] for n in os.listdir(f"/sys/devices/system/cpu/cpu{cpu}") if re.fullmatch(r"node\d+", n))
    except (OSError, StopIteration):
        return "-"


def watch(a):
    size = os.path.getsize(a.rec) if os.path.exists(a.rec) else 0
    others = os.sched_getaffinity(0) - {a.cpu}
    if others:
        os.sched_setaffinity(0, others)
    looks, memory, t0 = [], "", time.monotonic()
    with open(a.log, "a") as log:
        p = subprocess.Popen(["taskset", "-c", str(a.cpu), *a.command], stdout=log, stderr=log)
        while p.poll() is None:
            if time.monotonic() - t0 > a.limit:
                p.kill()
                p.wait()
                sys.exit(f"stopped after {a.limit} s")
            try:
                looks.append(look(p.pid))
                last = [k.rss for k in looks[-STEADY:]]
                if not memory and len(last) == STEADY and last[0] > 0 and max(last) - min(last) < last[0] / 1000:
                    with open(f"/proc/{p.pid}/numa_maps") as f:
                        memory = node_megabytes(f.read()) or "-"
            except (OSError, ValueError, IndexError):  # it has just ended, or the file is not for us
                pass
            try:
                p.wait(EVERY)
            except subprocess.TimeoutExpired:
                pass
    if p.returncode != 0:
        sys.exit(p.returncode if p.returncode > 0 else 1)
    with open(a.rec) as f:
        f.seek(size)
        r = json.loads(f.readlines()[-1])
    start = datetime.datetime.strptime(r["start"], "%Y-%m-%dT%H:%M:%SZ").replace(tzinfo=datetime.timezone.utc).timestamp()
    w = window(looks, start, r["total_ns"] / 1e9)
    faults, seconds, rate, scans = "-", "-", "-", "-"
    if w:
        d = w[1].time - w[0].time
        faults, seconds, rate = w[1].faults - w[0].faults, f"{d:.1f}", f"{(w[1].faults - w[0].faults) / d:.0f}"
        if None not in (w[0].scans, w[1].scans):
            scans = w[1].scans - w[0].scans
    row = (r["end"], a.point, a.program, r["rep"], a.cpu, node_of(a.cpu), max((k.threads for k in looks), default="-"),
           f"{r['qps']:.0f}", f"{r['p50_ns'] / 1e3:.1f}", f"{r['p99_ns'] / 1e3:.1f}", f"{r['p99_ns'] / r['p50_ns']:.3f}",
           faults, seconds, rate, scans, memory or "-", f"{statistics.mean(r['sentinel_ns']) / 1e3:.0f}", f"{r['recall']:.4f}",
           f"{time.monotonic() - t0:.0f}")
    new = not os.path.exists(a.out)
    with open(a.out, "a") as f:
        if new:
            print(*COLUMNS, sep="\t", file=f)
        print(*row, sep="\t", file=f)


def median(rows, column):
    v = [float(r[column]) for r in rows if r[column] != "-"]
    return statistics.median(v) if v else None


def judge_point(tail, faults, on):
    """D043's rule at one point, over the medians of p99/p50 and of the faults per second of each program:
    shown, refuted, open, level (no gap to explain) or missing."""
    if VECINDEX not in tail or HNSWLIB not in tail:
        return "missing", "vecindex or hnswlib has no pass"
    gap = tail[VECINDEX] / tail[HNSWLIB]
    if gap < GAP:
        return "level", f"vecindex's p99/p50 is {gap:.2f} of hnswlib's, below {GAP}"
    says = f"vecindex's p99/p50 is {gap:.2f} of hnswlib's"
    if not on:
        return "refuted", says + " without the balancing"
    f = {p: faults.get(p) for p in PROGRAMS}
    if None in (f[VECINDEX], f[HNSWLIB]):
        return "open", says + ", the faults are not known"
    if f[VECINDEX] < 10 * max(f[HNSWLIB], 1):
        return "refuted", says + f", but it has {f[VECINDEX]:.0f} faults per second and hnswlib {f[HNSWLIB]:.0f}"
    votes = []
    if IDLE in tail and f[IDLE] is not None:
        up = tail[IDLE] / tail[HNSWLIB]
        says += f"; a sleeping thread multiplies hnswlib's by {up:.2f} at {f[IDLE]:.0f} faults per second"
        if f[IDLE] >= f[VECINDEX] / 4:
            votes.append(up)
    if LOCAL in tail and f[LOCAL] is not None:
        down = tail[VECINDEX] / tail[LOCAL]
        says += f"; the policy divides vecindex's by {down:.2f} at {f[LOCAL]:.0f} faults per second"
        if f[LOCAL] <= f[VECINDEX] / 10:
            votes.append(down)
    if IDLE in tail and votes and min(votes) >= gap ** 0.5 and len(votes) == 1 + (LOCAL in tail):
        return "shown", says
    if votes and max(votes) < gap ** 0.25:
        return "refuted", says
    return "open", says


def judge(rows, nodes, balancing):
    """The table of medians and the outcome, as text."""
    on = nodes.isdigit() and int(nodes) > 1 and balancing.isdigit() and int(balancing) & 1 == 1
    unknown = not (nodes.isdigit() and int(nodes) > 0 and balancing.isdigit())
    head = f"NUMA nodes {nodes}, kernel.numa_balancing {balancing}: the balancing is {'unknown' if unknown else 'on' if on else 'off'}"
    if not rows:
        return f"{head}\n\nOutcome: none, there is no pass"
    out, verdicts = [], []
    points = list(dict.fromkeys(r["point"] for r in rows))
    out.append("| Point | Program | Passes | Threads | QPS | p50, µs | p99, µs | p99/p50 (range) | Minor faults per second |")
    out.append("|---|---|---|---|---|---|---|---|---|")
    for point in points:
        tail, faults = {}, {}
        for prog in PROGRAMS:
            v = [r for r in rows if r["point"] == point and r["program"] == prog]
            if not v:
                continue
            tail[prog], faults[prog] = median(v, "p99/p50"), median(v, "faults/s")
            t = [float(r["p99/p50"]) for r in v]
            n = "-" if faults[prog] is None else f"{faults[prog]:.0f}"
            out.append(f"| {point} | {prog} | {len(v)} | {median(v, 'threads'):.0f} | {median(v, 'QPS'):.0f} | {median(v, 'p50_us'):.0f} | "
                       f"{median(v, 'p99_us'):.0f} | {tail[prog]:.2f} ({min(t):.2f} to {max(t):.2f}) | {n} |")
        verdicts.append((point, *judge_point(tail, faults, on or unknown)))
    out.append("")
    out += [f"{point}: {v}. {says}." for point, v, says in verdicts]
    asked = {v for _, v, _ in verdicts} - {"level", "missing"}
    if unknown:
        end = "the state of the balancing is unknown, so nothing is judged"
    elif all(v == "missing" for _, v, _ in verdicts):
        end = "none, no point has a pass of both programs"
    elif not asked:
        end = "p99 is level here, so this run says nothing on the cause"
        if not on:
            end += ". The balancing is off here, which a level p99 fits without showing the cause"
    elif len(asked) > 1 or asked == {"open"}:
        end = "open"
    elif asked == {"shown"}:
        end = "shown: NUMA balancing makes vecindex's p99 high"
    else:
        end = "refuted: NUMA balancing does not explain vecindex's p99"
    return "\n".join([head, "", *out, "", "Outcome: " + end])


def main(argv):
    if argv[:1] == ["local"]:
        local(argv[1:])
    if argv[:1] == ["idle"]:
        return idle(argv[1:])
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = ap.add_subparsers(dest="cmd", required=True)
    w = sub.add_parser("watch")
    w.add_argument("--cpu", type=int, required=True)
    w.add_argument("--limit", type=float, required=True)
    for name in ("--rec", "--log", "--out", "--point", "--program"):
        w.add_argument(name, required=True)
    w.add_argument("command", nargs="+")
    j = sub.add_parser("judge")
    for name in ("--passes", "--nodes", "--balancing"):
        j.add_argument(name, required=True)
    a = ap.parse_args(argv)
    if a.cmd == "watch":
        return watch(a)
    rows = []
    if os.path.exists(a.passes):
        with open(a.passes) as f:
            head, *lines = [line.rstrip("\n").split("\t") for line in f]
        rows = [dict(zip(head, line)) for line in lines if len(line) == len(head)]
    print(judge(rows, a.nodes, a.balancing))


if __name__ == "__main__":
    main(sys.argv[1:])
