"""Plant one fault at a time in a copy of the repository and tell which tests fail and
what one of them says: python3 mutants.py > mutants.txt, or with parts of the names of
some faults, divided by commas, only those."""

import re
import shutil
import subprocess
import sys
import tempfile

repo = subprocess.run(["git", "rev-parse", "--show-toplevel"], capture_output=True, text=True, check=True).stdout.strip()
copy = tempfile.mkdtemp()
subprocess.run(f"git ls-files hnsw vec store go.mod go.sum docs README.md examples | tar c -T - | tar x -C {copy}", shell=True, cwd=repo, check=True)
part = sys.argv[1] if len(sys.argv) > 1 else "all"
H, M, R, RE, ST, F = "hnsw/hnsw.go", "hnsw/mutable.go", "hnsw/ring.go", "hnsw/repair.go", "store/store.go", "store/file.go"
HN, SN = "./hnsw", "./store"
new = "TestSeek|TestInsertAll|TestNearCopiesInOneCall|TestEveryNode|TestReachWhile|TestRowsOnTheRing"
sto = "TestModel|TestReplaceBeside|TestKill|TestRecall"
ring = new + "|TestAmidARound|TestFirstVersion|TestRing|TestInsertsFind|TestMutable|TestPlaces|TestCallsAmid"
faults = [
 ("places: each row searches its own anew, one after the other", M, "places := len(round) > 1 &&", "places := false &&", HN, ring),
 ("places: a row alone finds its place as those of a round", M, "places := len(round) > 1 &&", "places :=", HN, ring),
 ("places: the search for spots begins anew", R, "	s.epoch-- // searchLayer", "	// searchLayer", HN, ring),
 ("places: the nodes that it goes on from stay marked", R, "s.visited[e.id] = 0 // which", "_ = e // which", HN, ring),
 ("places: a searcher goes along the ring after it", R, "	s.ring, s.ties = false, -1\n	if s.res[0].d", "	s.ties = -1\n	if s.res[0].d", HN, ring),
 ("places: rows at one distance do not count as such", R, "	if s.res[0].d == from[0].d {\n		return nil\n	}\n", "", HN, ring),
 ("places: a spot stays as it was when its round began", R, "		if x.next[p.id] == p.next {\n", "		if p.next != p.id {\n", HN, ring),
 ("places: no row of the round is a spot", R, "if k >= 0 && (!full || near[k].d < far) {", "if k >= 0 && k < 0 && (!full || near[k].d < far) {", HN, ring),
 ("places: only the last row behind a spot is one too", R, "next: near[k].id}) // no step, so its turn comes", "next: x.next[near[k].id], way: near[k].d})", HN, ring),
 ("places: a row of the round is a spot however far it is", R, "if k >= 0 && (!full || near[k].d < far) {", "if k >= 0 && (true || !full || near[k].d < far) {", HN, ring),
 ("places: spots behind nodes that a repair takes out", R, "x.searchLayer(s, x.unitRow(s, i), from, placeEf, 0, x.out)", "x.searchLayer(s, x.unitRow(s, i), from, placeEf, 0, nil)", HN, ring),
 ("places: the ring leads from a row of a round to a node that a repair takes out", M, "				m.skipDoomed(r.slot)\n", "", HN, ring),
 ("places: a repair leaves links to nodes that it takes out", RE, "	for _, j := range nb {\n		if !m.doomed(j) {\n", "	for _, j := range nb {\n		if true {\n", HN, ring),
 ("places: a row behind a step that is not marked is a spot too", R, "return it.id == ^spots[h].next })", "return it.id == max(spots[h].next, ^spots[h].next) })", HN, ring),
 ("places: fewer spots than 64 leave out the rows of the round that are far", R, "if k >= 0 && (!full || near[k].d < far) {", "if _ = full; k >= 0 && near[k].d < far {", HN, ring),
 ("places: whether a row is wanted is told by one of its links", R, "min(len(nb), 8, most-1)", "min(len(nb), 1, most-1)", HN, ring),
 ("places: each step to a row of a round is marked", H, "x.enter(i, x.amid(i, spots, near), ok)", "x.enter(i, x.amid(i, spots, near), ok || true)", HN, ring),
 ("places: no step to a row of a round is marked", H, "x.enter(i, x.amid(i, spots, near), ok)", "x.enter(i, x.amid(i, spots, near), ok && false)", HN, ring),
 ("places: a row enters the ring while others look", M, "r.spots, r.near = x.ahead(s, r.slot), slices.Clone(s.near)", "r.spots, r.near = x.ahead(s, r.slot), slices.Clone(s.near)\n					x.enter(r.slot, x.entry, false)", HN, ring),
 ("rows of a round do not see each other", M, "x.entry, x.top, r.before)", "x.entry, x.top, nil)", HN, new),
 ("a row links to nodes of its round above their level", H, "k < x.efc && int(x.levels[it.id]) >= layer {", "k < x.efc {", HN, new),
 ("a layer's search begins at rows of the round, which count twice", H, "				s.w = slices.Insert(s.w[:min(len(s.w), x.efc-1)], k, it)\n			}\n		}\n", "				s.w = slices.Insert(s.w[:min(len(s.w), x.efc-1)], k, it)\n			}\n		}\n		s.eps = append(s.eps[:0], s.w...)\n", HN, "TestSeekLeaves"),
 ("the results of a layer grow past efConstruction", H, "k < x.efc && int(x.levels[it.id]) >= layer {\n				s.w = slices.Insert(s.w[:min(len(s.w), x.efc-1)], k, it)", "int(x.levels[it.id]) >= layer {\n				s.w = slices.Insert(s.w, k, it)", HN, new),
 ("a row takes a deleted node without the lock", M, "			m.mu.Lock()\n			m.move(i, gone)\n			m.deleted[gone] = false\n			m.ndel--\n			m.mu.Unlock()\n", "			m.move(i, gone)\n			m.deleted[gone] = false\n			m.ndel--\n", HN, "TestInsertAllTakes|Race"),
 ("a searcher keeps the ring of a search", M, "s.writer, s.ring = true, false", "s.writer = true", HN, new),
 ("a searcher goes back as a writer's", M, "			s.writer = false\n", "", HN, "TestInsertAllBeside|Race"),
 ("rounds as long as there are goroutines", M, "labels[:min(roundRows, len(labels))]", "labels[:min(16*m.workers, len(labels))]", HN, new),
 ("a label twice in a call is taken", M, "; ok || seen[label] {", "; ok {", HN, new),
 ("no count of the slots", M, "if k == len(m.free)+m.x.n-m.used()+m.ndel {", "if k == len(m.free)+m.x.n-m.used()+m.ndel+1 {", HN, new),
 ("slots of deleted rows do not count", M, "m.x.n-m.used()+m.ndel {", "m.x.n-m.used() {", HN, new),
 ("the check stops before the last row", M, "for k, label := range labels {\n		v :=", "for k, label := range labels[:max(1, len(labels)-1)] {\n		v :=", HN, new),
 ("rounds go on after a new entry point", M, "n < len(labels) && !entry; n++", "n < len(labels); n++", HN, new),
 ("searches do not wait for a new entry point", M, "			m.mu.Lock()\n			defer m.mu.Unlock()\n		}\n		m.smu.Lock()", "		}\n		m.smu.Lock()", HN, "TestInsertLinksWhile|TestInsertAllBeside|Race"),
 ("only a round of one waits for a new entry point", M, "last := k == len(round)-1", "last := len(round) == 1 && k == 0", HN, "TestInsertLinksWhile|TestInsertAllBeside|Race"),
 ("a freed slot links as a new one", M, "			r.sel0 = x.m0\n", "", HN, new),
 ("the ring is not kept", H, "			x.enter(i, nearest, false)\n", "			_ = nearest\n", HN, new),
 ("cut is not kept", H, "	x.settle(s, linked)\n	if level", "	if level", HN, new),
 ("labels of a round are not hidden", ST, "s.hidden.Store(uint64(s.next)<<32 | uint64(len(labels)))", "s.hidden.Store(0)", SN, sto),
 ("only the first of them is hidden", ST, "| uint64(len(labels)))", "| 1)", SN, sto),
 ("labels stay hidden", ST, "s.hidden.Add(1<<32 - 1)", "s.hidden.Add(0)", SN, sto),
 ("a label in use ends no round", ST, "if label < 0 || s.labels[label] != nil {", "if label < 0 {", SN, sto),
 ("labels go past the last int32", ST, "if label < 0 || s.labels[label] != nil {", "if s.labels[label] != nil {", SN, sto),
 ("the index does not grow for all rows", ST, "used+len(labels) > n {", "used == n {", SN, sto),
 ("documents that replace others get slots of their own", ST, "used+added)", "used+len(docs))", SN, sto + "|TestPutAgain"),
 ("the log is written after the index", ST, "	if err := writeLog(s.log, b, s.end.Len); err != nil {\n		return s.cutBack(err)\n	}\n	s.end = s.end.add(b)\n	if s.err = s.apply(r.Docs, r.Deleted); s.err != nil {\n		return s.err\n	}\n",
  "	if s.err = s.apply(r.Docs, r.Deleted); s.err != nil {\n		return s.err\n	}\n	if err := writeLog(s.log, b, s.end.Len); err != nil {\n		return s.cutBack(err)\n	}\n	s.end = s.end.add(b)\n", SN, sto + "|Full"),
 ("a large Put is logged in part", F, "	if _, err := f.WriteAt(b, at); err != nil {", "	if len(b) > 1<<14 {\n		b = b[:1<<14]\n	}\n	if _, err := f.WriteAt(b, at); err != nil {", SN, sto),
]
names = part.split(",")
for name, file, a, b, pkg, run in faults:
    if part != "all" and not any(n in name for n in names):
        continue
    s = open(f"{repo}/{file}").read()
    assert s.count(a) == 1, (name, s.count(a))
    open(f"{copy}/{file}", "w").write(s.replace(a, b))
    args = ["go", "test", "-count=1", "-timeout", "60s", "-run", run] + (["-race"] if "Race" in run else []) + [pkg]
    try:
        p = subprocess.run(args, cwd=copy, capture_output=True, text=True, timeout=200)
        out = p.stdout + p.stderr
    except subprocess.TimeoutExpired:
        out = "panic: timed out"
    failed = sorted({m.split("/")[0] for m in re.findall(r"--- FAIL: (\S+)", out)})
    how = "" if failed else next((l for l in out.splitlines() if re.match(r"panic|fatal|.*\.go:\d+:\d+:", l)), "")
    says = re.findall(r"\w+_test\.go:\d+: (.*)", out) if failed else []
    says = ([x for x in says if not x.startswith("sha256")] or says or [""])[0]
    print(f"{name}\t{', '.join(failed) or how or 'NOT FOUND'}\t{says[:200]}", flush=True)
    shutil.copy(f"{repo}/{file}", f"{copy}/{file}")
shutil.rmtree(copy)
