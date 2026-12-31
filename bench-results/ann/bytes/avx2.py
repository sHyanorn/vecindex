"""Bytes by the prototype's kernel in AVX2 beside its kernel in VNNI, in turns
on one thread, each set at the ef that reaches recall 0.98 (duel.txt).

usage: python -I avx2.py DIR > avx2.txt    DIR as run.sh takes it
"""

import os
import random
import subprocess
import sys
from statistics import median

S = sys.argv[1]
for metric, name, ef in ("l2", "sift-128", 120), ("cosine", "ccnews-nomic-768", 107), ("cosine", "simplewiki-openai-1536", 88):
    run = {}
    for kernel, debug in ("VNNI", ""), ("AVX2", "cpu.avx512f=off"):
        args = [f"{S}/bytes", "serve", "-float32", f"{S}/graphs/{name}-float32", "-byte", f"{S}/graphs/{name}-byte", f"{metric}:{S}/data/{name}"]
        run[kernel] = subprocess.Popen(args, stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, env=os.environ | {"GODEBUG": debug})
        assert run[kernel].stdout.readline() == "ready\n"
    ms = {kernel: [] for kernel in run}
    for i in range(22):
        for kernel in random.sample(list(run), 2):
            run[kernel].stdin.write(f"byte 0 mmap {ef}\n")
            run[kernel].stdin.flush()
            took = int(run[kernel].stdout.readline().split()[0]) / 1e6
            if i > 1:  # the first two warm up
                ms[kernel].append(took)
    r = sorted(v / a for v, a in zip(ms["VNNI"], ms["AVX2"]))
    print(name, f"ef {ef}", *(f"{k} {median(t):.1f} ms" for k, t in ms.items()), f"queries by AVX2 over VNNI {median(r):.2f} ({r[0]:.2f} to {r[-1]:.2f})", sep="\t", flush=True)
    for p in run.values():
        p.stdin.close()
        p.wait()
