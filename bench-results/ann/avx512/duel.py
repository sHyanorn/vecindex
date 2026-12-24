"""Runs passes of several programs in alternating order and prints their ratios.

usage: duel.py CPU ROUNDS NAME='COMMAND: EF REPS'...

Each command stays loaded, on the one CPU, and answers a line "EF REPS" with
one pass (main.go, hnswlib/main.cpp). Round by round the order turns round, so
that each pass has the same neighbors in time as the one it is compared
with. A ratio is the time of a base over this one's in the same round: above
1 this one is faster. The bases are the first program and each whose NAME
ends in *."""

import statistics
import subprocess
import sys


def main():
    cpu, rounds = sys.argv[1], int(sys.argv[2])
    programs, order = {}, []
    for spec in sys.argv[3:]:
        name, rest = spec.split("=", 1)
        command, point = rest.rsplit(": ", 1)
        if command not in programs:
            p = subprocess.Popen(["taskset", "-c", cpu, *command.split()], stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, bufsize=1)
            if p.stdout.readline() != "ready\n":
                sys.exit(f"{command}: did not start")
            programs[command] = p
        order.append((name, programs[command], point))

    def run(p, point):
        p.stdin.write(point + "\n")
        p.stdin.flush()
        return p.stdout.readline().split()

    for _, p, point in order:  # untimed: the caches and the branches
        run(p, point)
    times, recall = {name: [] for name, _, _ in order}, {}
    for r in range(rounds):
        for name, p, point in order[:: -1 if r % 2 else 1]:
            out = run(p, point)
            recall[name] = out[1]
            times[name].append(float(out[2]))
    bases = [order[0][0]] + [name for name, _, _ in order[1:] if name.endswith("*")]
    print(f"{'':18} recall" + "".join(f"  {'over ' + b.rstrip('*'):>24}" for b in bases))
    for name, _, _ in order:
        line = f"{name.rstrip('*'):18} {recall[name]}"
        for b in bases:
            q = [x / y for x, y in zip(times[b], times[name])]
            line += f"  {f'{statistics.median(q):.2f} ({min(q):.2f} to {max(q):.2f})':>24}"
        print(line)


main()
