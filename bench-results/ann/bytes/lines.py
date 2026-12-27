"""Lines 1 to 3 of D073: the release beside the prototype.

usage: python3 -I lines.py DIR > lines.txt

DIR is that of run.sh, with the prototype's program as bytes and its graphs in
graphs, and with cmd/bytes over the release as product and the indexes that this
one built in product-graphs. The prototype runs without AVX-512, as the release has
no kernel in it. Both search on one thread, in turns.
"""

import os
import random
import subprocess
import sys
from statistics import median

S = sys.argv[1]
ROUNDS = 20
PROGRAMS = {"prototype": ("bytes", "graphs/{}-byte", "cpu.avx512f=off"), "release": ("product", "product-graphs/{}", "")}
# The ef at which the prototype reaches recall 0.98 (duel.txt), the metric and the set.
SETS = (120, "l2", "sift-128"), (107, "cosine", "ccnews-nomic-768"), (88, "cosine", "simplewiki-openai-1536")


def start(what, metric, name, *args):
    program, graph, debug = PROGRAMS[what]
    graph = f"{S}/{graph.format(name)}"
    args = [graph if a == "GRAPH" else a for a in args]
    return subprocess.Popen([f"{S}/{program}", *args, f"{metric}:{S}/data/{name}"], stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, env=os.environ | {"GODEBUG": debug})


opened = {}
for _ in range(2 if not os.path.exists(f"{S}/codes") else 1):  # the first writes the prototype's coded rows
    for what in PROGRAMS:
        out = start(what, "l2", "sift-128", "open", "-codes", f"{S}/codes", "-graph", "GRAPH").communicate()[0]
        opened[what] = out.split("\t")[2] if out else ""
os.remove(f"{S}/codes")
a, b = (float(opened[w].split()[0]) for w in PROGRAMS)
print(f"1. memory of an Index over sift-128: prototype {opened['prototype']}, release {opened['release']}, {b / a:.3f} times, at most 1.05 allowed", flush=True)

for least, metric, name in SETS:
    run = {what: start(what, metric, name, "serve", "-float32", f"{S}/graphs/{name}-float32", "-byte", "GRAPH") for what in PROGRAMS}
    for p in run.values():
        assert p.stdout.readline() == "ready\n"

    def ask(what, ef):
        run[what].stdin.write(f"byte 0 mmap {ef}\n")
        run[what].stdin.flush()
        took, recall = run[what].stdout.readline().split()
        return int(took) / 1e6, float(recall)

    for ef in 80, 200, 400:
        a, b = (ask(what, ef)[1] for what in PROGRAMS)
        print(f"2. recall on {name} at ef {ef}: prototype {a:.4f}, release {b:.4f}, {b - a:+.4f}, at most 0.002 apart allowed", flush=True)
    ef = {}
    for what in PROGRAMS:  # each at its least ef for recall 0.98
        ef[what] = least - 10
        while ask(what, ef[what])[1] < 0.98:
            ef[what] += 1
    ms = {what: [] for what in PROGRAMS}
    for _ in range(ROUNDS):
        for what in random.sample(list(PROGRAMS), 2):
            ms[what].append(ask(what, ef[what])[0])
    r = sorted(a / b for a, b in zip(ms["prototype"], ms["release"]))
    print(f"3. queries on {name} at recall 0.98: prototype ef {ef['prototype']} {median(ms['prototype']):.1f} ms, release ef {ef['release']} {median(ms['release']):.1f} ms, "
          f"release over prototype {median(r):.3f} ({r[0]:.3f} to {r[-1]:.3f}), at least 0.95 asked", flush=True)
    for p in run.values():
        p.stdin.close()
        p.wait()
