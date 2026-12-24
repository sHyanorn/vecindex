"""Runs passes of several programs in alternating order and prints their ratios.

usage: duel.py RAW TITLE CPUS LAUNCHES ROUNDS NAME='COMMAND: EF REPS'...

Each command stays loaded, on the CPUs given, and answers a line "EF REPS"
with one pass (main.go, hnswlib/main.cpp). Round by round the order turns
round, so that each pass has the same neighbors in time as the one it is
compared with. All programs are started LAUNCHES times, ROUNDS each, since
where a program's memory lies can change its speed by some percent. A ratio
is the time of a base over this one's in the same round: above 1 this one is
faster. The bases are the first program and each whose NAME ends in *.
Every pass is appended to RAW: title, launch, round, name, recall and
microseconds per query."""

import statistics
import subprocess
import sys


def main():
    raw, title, cpus, launches, rounds = sys.argv[1], sys.argv[2], sys.argv[3], int(sys.argv[4]), int(sys.argv[5])
    specs = []
    for spec in sys.argv[6:]:
        name, rest = spec.split("=", 1)
        specs.append((name, *rest.rsplit(": ", 1)))
    times, recall = {name: [] for name, _, _ in specs}, {}
    with open(raw, "a") as log:
        for launch in range(launches):
            programs = {}
            for _, command, _ in specs:
                if command not in programs:
                    p = subprocess.Popen(["taskset", "-c", cpus, *command.split()], stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, bufsize=1)
                    if p.stdout.readline() != "ready\n":
                        sys.exit(f"{command}: did not start")
                    programs[command] = p

            def run(command, point):
                p = programs[command]
                p.stdin.write(point + "\n")
                p.stdin.flush()
                return p.stdout.readline().split()

            for _, command, point in specs:  # untimed: the caches and the branches
                run(command, point)
            for r in range(rounds):
                for name, command, point in specs[:: -1 if r % 2 else 1]:
                    out = run(command, point)
                    recall[name] = out[1]
                    times[name].append(float(out[2]))
                    print(title, launch, r, name.rstrip("*"), out[1], out[2], sep="\t", file=log)
            for p in programs.values():
                p.stdin.close()
                p.wait()
    bases = [specs[0][0]] + [name for name, _, _ in specs[1:] if name.endswith("*")]
    print(f"\n{title}; {launches} x {rounds} rounds")
    print(f"{'':18} recall" + "".join(f"  {'over ' + b.rstrip('*'):>24}" for b in bases))
    for name, _, _ in specs:
        line = f"{name.rstrip('*'):18} {recall[name]}"
        for b in bases:
            q = [x / y for x, y in zip(times[b], times[name])]
            line += f"  {f'{statistics.median(q):.2f} ({min(q):.2f} to {max(q):.2f})':>24}"
        print(line, flush=True)


main()
