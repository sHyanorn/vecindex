# full.py: writes full.txt and points.txt from what full.sh measured and the
# records of S4.
import glob
import json

names = {}
for f in ("avx512", "avx2"):
    for line in open(f"../s4/{f}/graphs.sha256", encoding="utf-8"):
        sha, name = line.split()
        names[sha] = name
with open("full.txt", "w", encoding="utf-8") as out:
    for s in "sift", "glove", "nytimes", "yandex":
        for m in 16, 32:
            sha = json.loads(open(f"parts/full-{s}-m{m}.json", encoding="utf-8").read())["graph_sha256"]
            print(s, f"M {m}", sha, f"the graph {names[sha]} of S4" if sha in names else "no graph of S4", sep="\t", file=out)
published = {}
for f in glob.glob("../s4/*/slot-*/rec/*.jsonl"):
    for line in open(f, encoding="utf-8"):
        d = json.loads(line)
        if d["impl"] == "vecindex" and d["m"] == 16 and names.get(d["graph_sha256"], "").endswith("BL-m16"):
            published[d["dataset"], d["ef"]] = d
with open("points.txt", "w", encoding="utf-8") as out:
    for s in "glove", "nytimes":
        for line in open(f"parts/points-{s}.jsonl", encoding="utf-8"):
            d = json.loads(line)
            p = published[d["dataset"], d["ef"]]
            print(d["dataset"], f"ef {d['ef']}", f"recall {d['recall']:.5f}", f"in S4 {p['recall']:.5f}", "the same hits" if d["results_sha256"] == p["results_sha256"] else "other hits", sep="\t", file=out)
