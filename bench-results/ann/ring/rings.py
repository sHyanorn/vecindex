# rings.py FILE SETS DIR: see rings.sh.
import collections
import sys

kinds = collections.OrderedDict()
for line in sorted(open(sys.argv[1], encoding="utf-8")):
    args, what, same = line.rstrip("\n").replace(sys.argv[2], "SETS").replace(sys.argv[3], "DIR").split("\t")
    kinds.setdefault((args, what), []).append(same)
other = {k: [s for s in v if s != "0 entries of next differ, cut differs false"] for k, v in kinds.items()}
print(f"{sum(map(len, kinds.values()))} rings made twice over the same graph, by e4bd885 and by the version after it, and {sum(map(len, other.values()))} differ.")
for (args, what), v in kinds.items():
    print(args, what, f"{len(v)} rings, {len(other[args, what])} differ", *other[args, what][:3], sep="\t")
