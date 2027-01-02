S=S; cd $S/zero4
while pgrep -f "^bash $S/zero3.sh" >/dev/null; do sleep 5; done
o="-out ../z4.tsv"
./r4 $o -sit at10,at100,at1000 -data even -dims 64 -seeds 3
./r4 $o -sit at10,at100,at1000 -data centered,clusters -dims 192 -seeds 3
./r4 $o -way all -metric cos -sit none,mean -data cohere,centered -seeds 2
./r4 $o -way all -metric ip -sit none,first,mean -data cohere,centered,even -dims 64 -seeds 2
for f in 4 8 2 16; do ./r4 $o -v 4 -floor $f -way all -sit none,first,middle,mean -data clusters,cohere,centered -seeds 2; ./r4 $o -v 4 -floor $f -way all -sit none,first,middle,mean -data even -dims 64,192 -seeds 2; ./r4 $o -v 4 -floor $f -way one -sit first,mean -data clusters -dims 192 -seeds 2; done
./r4 -cost -seeds 2 -data clusters,cohere,centered > ../cost.txt
./r4 -cost -seeds 2 -data even -dims 192 >> ../cost.txt
echo ZERO4DONE
