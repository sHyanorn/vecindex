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
H, M, R, G, IO, ST = "hnsw/hnsw.go", "hnsw/mutable.go", "hnsw/repair.go", "hnsw/ring.go", "hnsw/io.go", "store/store.go"
HN, SN = "./hnsw", "./store"
new = "TestAmid|TestInsertAmid|TestRoundsBegin|TestRepairW|TestRepairRemoves|TestRepairStream|TestRepairEntry|TestRepairComputes|TestSearchAsks|TestSearchesBeside|TestEveryNode|TestReachWhile|TestRowsOnTheRing|TestMutableGrow"
sto = "TestModel|TestReplaceBeside|TestKill|TestRecall|TestWithout"
faults = [
 ("an insert links to nodes that the repair takes out", H, "x.searchLayer(s, q, s.eps, x.efc, layer, x.out)", "x.searchLayer(s, q, s.eps, x.efc, layer, nil)", HN, new),
 ("no second search if only such nodes were near", H, "if len(s.res) == 0 { // only", "if false { // only", HN, new),
 ("a row goes behind such a node on the ring", G, "e = x.spot(s, i, q, ep, x.out, nil)", "e = x.spot(s, i, q, ep, nil, nil)", HN, new),
 ("a row takes such a node's place for an equal row", "hnsw/copies.go", "if x.out != nil && x.out(j) || !x.equal(i, j) {", "if !x.equal(i, j) {", HN, new + "|TestCopies"),
 ("the entry point stays", R, "	if !m.doomed(x.entry) {\n		return", "	if true {\n		return", HN, new),
 ("any node becomes the entry point", R, "if int(x.levels[i]) > top && m.inGraph(i)", "if top < 0 && m.inGraph(i)", HN, new),
 ("a file has the new entry point at once", IO, "if l := int(x.levels[i]); l > c.top && i < m.used() {", "if l := int(x.levels[i]); false && l > c.top {", HN, new),
 ("the highest nodes are cleared with the others", R, "case int(x.levels[i]) > x.top:", "case false:", HN, new),
 ("searches go by the lists alone during a round", R, "	x.cut.Store(true)\n	x.out,", "	x.out,", HN, new),
 ("the ring keeps the nodes taken out", R, "					m.skipDoomed(r.at)\n", "", HN, new),
 ("the ring keeps them behind a new row", M, "				m.skipDoomed(r.slot)\n", "", HN, new),
 ("a repair waits for no search before it empties lists", R, "				m.mu.Lock() // a search under way may have a doomed node at hand\n				m.mu.Unlock()\n", "", HN, new),
 ("deletes during a round go with it", R, "func (m *Mutable) doomed(i int32) bool { return m.deleted[i] == 3-m.turn }", "func (m *Mutable) doomed(i int32) bool { return m.round.phase != resting && m.deleted[i] != 0 }", HN, new),
 ("slots are free before the lists let go of them", R, "				r.phase, r.at = clearing, 0", "				r.phase, r.at = clearing, used/2", HN, new),
 ("the free list is not in order", R, "ids[0] > lower[0]", "ids[0] < lower[0]", HN, new),
 ("a round begins one delete late", R, "n < m.share*(float64(len(m.slot))+n)", "n <= m.share*(float64(len(m.slot))+n)", HN, new),
 ("parts are as large at a small share", R, "m.part(max(partWork, int(min(0.1*float64(partWork)/m.share, math.MaxInt32))))", "m.part(partWork)", HN, new),
 ("parts by the goroutines", R, "		m.part(max(partWork,", "		m.part(100*m.workers + max(partWork,", HN, new),
 ("an insert's neighbors get their new lists later", M, "			m.relinkAhead(round)\n", "", HN, new),
 ("a row amid a round links as one in a new slot", M, "if k > 0 || x.out != nil {", "if k > 0 {", HN, new),
 ("searches do not see that a part changes a list", R, "	x.vers[i].Add(1)\n	defer x.vers[i].Add(1)\n", "", HN, "TestSearchesBesideRounds|TestInsertVersions|Race"),
 ("the walk is trusted whatever was cut off since", R, "m.rest(!r.lost && r.walk.back && x.proving)", "m.rest(!r.lost && r.walk.back)", HN, new + "|TestInsertAllHashes|TestMutable"),
 ("lost rows are not told", R, "			r.lost = true\n", "", HN, new),
 ("new rows count as lost", M, "				w.low[i] = newNode\n", "				w.low[i] = -1\n", HN, "TestListsAlone"),
 ("lost rows get no place", R, "			if v < 0 && p == r.at && !r.stray[i] {", "			if true {", HN, new),
 ("rows keep the place behind a node taken out", R, "		m.round.stray[^v] = true\n", "", HN, new),
 ("rows move while a search could miss them", R, "	m.mu.Lock()\n	defer m.mu.Unlock()\n	for _, v := range moves {", "	for _, v := range moves {", HN, "TestSearchesBesideRounds|TestAmid|TestRowsOnTheRing|Race"),
 ("Grow forgets the walk", M, "		w.low = append(w.low, make([]int32, capacity-x.n)...)\n", "		_ = w\n", HN, new),
 ("Grow forgets the nodes taken out", M, "	y.out, y.proving = x.out, x.proving\n", "", HN, new),
 ("a search asks for deleted rows first", M, "return skip(m.label[i]) || m.gone(i)", "return m.gone(i) || skip(m.label[i])", HN, new),
 ("labels taken out are not hidden", ST, "	s.hide(gone)\n", "	s.hide(nil)\n", SN, sto),
 ("labels put in are not hidden", ST, "		s.hide(labels)\n", "		s.hide(nil)\n", SN, sto),
 ("searches do not wait for a replacement", ST, "	if len(olds) > 0 {\n		// A search under way", "	if false {\n		// A search under way", SN, sto),
 ("Grow leaves the last row out of the table", M, "		copy(y.rows.hash, x.rows.hash)\n		for i := range int32(m.used()) {", "		copy(y.rows.hash, x.rows.hash)\n		for i := range int32(m.used() - 1) {", HN, "TestGrow|TestMutableGrow"),
 ("Grow forgets the hashes", M, "		copy(y.rows.hash, x.rows.hash)\n", "", HN, "TestGrow|TestMutableGrow"),
 ("a label too many leaves the lists", ST, "		from = to + 1\n", "		from = to + 2\n", SN, sto),
]
names = part.split(",")
for name, file, a, b, pkg, run in faults:
    if part != "all" and not any(n in name for n in names):
        continue
    s = open(f"{repo}/{file}").read()
    assert s.count(a) == 1, (name, s.count(a))
    open(f"{copy}/{file}", "w").write(s.replace(a, b))
    args = ["go", "test", "-count=1", "-timeout", "150s", "-run", run] + (["-race"] if "Race" in run else []) + [pkg]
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
