cd S/zero
o="-way all -out ../z3.tsv"
./r3 $o -sit none,first,middle,last,short,mean,healed -data clusters,even,cohere,centered -seeds 3
for v in 1 2 3; do ./r3 $o -v $v -sit none,first,middle,short,mean -data clusters,centered,cohere -seeds 3; ./r3 $o -v $v -sit none,first,middle,short,mean -data even -dims 192 -seeds 3; done
./r3 $o -m 32 -sit none,first -data clusters,centered -seeds 3
./r3 $o -efc 400 -sit none,first -data clusters,centered -seeds 3
./r3 $o -metric ip -sit none,first,middle,short,mean -data clusters,even,centered -seeds 1
./r3 -way one -out ../z3.tsv -sit none,first,middle,last,short,mean -data clusters,even,cohere,centered -seeds 3
echo ZERO3DONE
