#!/bin/bash
# mend/run.sh OUT: v0.11.1 against itself, da75633 and 4433537, over the cases
# that the two changes of 4433537 touch and over whole searches. About 15
# minutes, with the graphs.
set -euo pipefail
export CASES='^(search-(ip|l2) (5|320)|mutable-5000-rows-slots-of (4|100|320)|mutable-20000-rows-slots-of (16|320)|rows-in-order-ip-(200|768) (5|100|320)|rows-random-(l2-128|ip-200|ip-768) (100|320))$'
exec "$(dirname "$0")/../run.sh" "$1" v0111=1553de0 control=1553de0 before=da75633 mend=4433537
