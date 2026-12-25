#!/bin/bash
# placing.sh: the first ways to place a node on the ring, on draws 1 of the groups
# and seeds 11 to 13 of uneven, which the tables do not use. placing-1.diff to
# placing-3.diff are the library of the time against 711660e. The lines after them
# compare 2111796 and an insert that looks for a place from the nearest node
# (placing-4.diff), or a repair that marks steps as a build does (placing-6.diff), with
# the ring as it is, and the last two a load whose searches for places start at the
# entry point and not beside the row (placing-5.diff). Writes placing.txt.
cd "$(dirname "$0")/../near-copies"
for n in 1 2 3; do ./prepare.sh placing-$n 711660e ../ring/placing-$n.diff; done
./prepare.sh second 2111796
./prepare.sh placing-4 b1694db ../ring/placing-4.diff
./prepare.sh placing-5 17e1aba ../ring/placing-5.diff
./prepare.sh placing-6 17e1aba ../ring/placing-6.diff
one() { # one WAY BINARY "VARIABLES" ARGUMENT...
	env $3 "./near-$2.bin" -name "$1" "${@:4}" 2> /dev/null
}
groups="-draw 1 -only 300-0.001 -ef 20"
{
	one "behind the nearest" placing-1 "FREE=0 SPREAD=0" $groups groups
	one "behind the nearest that is free" placing-1 "FREE=1 SPREAD=0" $groups groups
	one "and the others spread among the nearest 32" placing-1 "FREE=1 SPREAD=1" $groups groups
	one "found by a search along lists and ring" placing-2 "WALK=1" $groups groups
	one base base "" $groups groups
	one base base "" -only lengths-64 -seeds 11,12,13 uneven
	one each-step-taken placing-3 "" -only lengths-64 -seeds 11,12,13 uneven
	one 2111796 second "" -draw 1 churn
	one from-the-nearest placing-4 "" -draw 1 churn
	one repair-marks placing-6 "" -draw 1 churn
	one ring ring "" -draw 1 churn
	one from-the-entry placing-5 "" -draw 1 -only 1000-0.001 -ef 20 groups
	one ring ring "" -draw 1 -only 1000-0.001 -ef 20 groups
} | grep -E 'ef 100	|lengths' > ../ring/placing.txt
