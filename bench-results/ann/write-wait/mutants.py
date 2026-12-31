"""Plant one fault at a time in a copy of the repository and tell which tests fail and
what one of them says: python3 mutants.py > mutants.txt, or with parts of the names of
some faults, divided by commas, only those."""

import re
import shutil
import subprocess
import sys
import tempfile
from concurrent.futures import ThreadPoolExecutor

repo = subprocess.run(["git", "rev-parse", "--show-toplevel"], capture_output=True, text=True, check=True).stdout.strip()
part = sys.argv[1] if len(sys.argv) > 1 else "all"
H, M, R, G, IO, ST = "hnsw/hnsw.go", "hnsw/mutable.go", "hnsw/repair.go", "hnsw/ring.go", "hnsw/io.go", "store/store.go"
HN, SN = "./hnsw", "./store"
new = "TestAmid|TestSaveAmid|TestInsertAmid|TestMovesWait|TestSearchWaitsForANew|TestLinksDropped|TestRoundsBegin|TestRepairW|TestRepairRemoves|TestRepairStream|TestRepairEntry|TestRepairComputes|TestSearchAsks|TestSearchesBeside|TestEveryNode|TestReachWhile|TestRowsOnTheRing|TestMutableGrow"
sto = "TestPutAgain|TestModel|TestReplaceBeside|TestKill|TestRecall|TestWithout"
faults = [
 ("an insert links to nodes that the repair takes out", H, "x.searchLayer(s, q, s.eps, x.efc, layer, x.out)", "x.searchLayer(s, q, s.eps, x.efc, layer, nil)", HN, new),
 ("no second search if only such nodes were near", H, "if len(s.res) == 0 { // only", "if false { // only", HN, new),
 ("a row goes behind such a node on the ring", G, "e = x.spot(s, i, q, ep, x.out)", "e = x.spot(s, i, q, ep, nil)", HN, new),
 ("a row takes such a node's place for an equal row", "hnsw/copies.go", "if x.out != nil && x.out(j) || !x.equal(i, j) {", "if !x.equal(i, j) {", HN, new + "|TestCopies"),
 ("the entry point stays", R, "	if !m.doomed(x.entry) {\n		return", "	if true {\n		return", HN, new),
 ("any node becomes the entry point", R, "if int(x.levels[i]) > top && m.inGraph(i)", "if top < 0 && m.inGraph(i)", HN, new),
 ("a save keeps what a repair takes out as deleted rows", IO, "			marks[i] = 3\n", "			marks[i] = 1\n", HN, new),
 ("a save keeps nodes to which only such nodes link", IO, "marks[i] != 3 && layer", "layer", HN, new),
 ("a save keeps such nodes above the entry point", IO, "(!linked[i] || int(x.levels[i]) > x.top)", "!linked[i]", HN, new),
 ("a save keeps links to what it leaves out", IO, "return out(i) || out(j)", "return out(i)", HN, new),
 ("searches go by the lists alone during a round", R, "	x.cut.Store(true)\n	if !m.doomed", "	if !m.doomed", HN, new),
 ("the ring keeps the nodes taken out", R, "					m.skipDoomed(r.at)\n", "", HN, new),
 ("the ring keeps them behind a new row", M, "				m.skipDoomed(r.slot)\n", "", HN, new),
 ("a repair waits for no search before it empties lists", R, "				m.mu.Lock() // a search under way may have a doomed node at hand\n				m.mu.Unlock()\n", "", HN, new),
 ("deletes during a round go with it", R, "func (m *Mutable) doomed(i int32) bool { return m.deleted[i] == 3-m.turn }", "func (m *Mutable) doomed(i int32) bool { return m.round.phase != resting && m.deleted[i] != 0 }", HN, new),
 ("slots are free before the lists let go of them", R, "				r.phase, r.at = clearing, 0", "				r.phase, r.at = clearing, used/2", HN, new),
 ("the free list is not in order", R, "return int(b) - int(a)", "return int(a) - int(b)", HN, new),
 ("a round begins one delete late", R, "n < m.share*(float64(len(m.slot))+n)", "n <= m.share*(float64(len(m.slot))+n)", HN, new),
 ("a share of 0 does not stop a repair", R, "	if m.share <= 0 {\n", "	if m.share <= 0 && m.round.phase == resting {\n", HN, new),
 ("parts are as large at a small share", R, "m.part(max(partWork, int(min(0.1*float64(partWork)/m.share, math.MaxInt32))))", "m.part(partWork)", HN, new),
 ("parts by the goroutines", R, "		m.part(max(partWork,", "		m.part(100*m.workers + max(partWork,", HN, new),
 ("an insert's neighbors get their new lists later", M, "			m.relinkAhead(round)\n", "", HN, new),
 ("a row amid a round links as one in a new slot", M, "if k > 0 || x.out != nil {", "if k > 0 {", HN, new),
 ("searches do not see that a part changes a list", R, "	x.vers[i].Add(1)\n	defer x.vers[i].Add(1)\n", "", HN, new),
 ("the walk is trusted whatever was cut off since", R, "m.rest(!r.lost && r.walk.back && x.proving)", "m.rest(!r.lost && r.walk.back)", HN, new),
 ("lost rows are not told", R, "			r.lost = true\n", "", HN, new),
 ("new rows count as lost", M, "				w.low[i] = newNode\n", "				w.low[i] = -1\n", HN, "TestListsAlone"),
 ("lost rows get no place", R, "			if v < 0 && p == r.at && !r.stray[i] {", "			if true {", HN, new),
 ("rows keep the place behind a node taken out", R, "		m.round.stray[^v] = true\n", "", HN, new),
 ("rows move while a search could miss them", R, "	m.mu.Lock()\n	defer m.mu.Unlock()\n	for _, v := range moves {", "	for _, v := range moves {", HN, new),
 ("Grow forgets the walk", M, "		w.low = append(w.low, make([]int32, capacity-x.n)...)\n", "		_ = w\n", HN, new),
 ("Grow forgets the nodes taken out", M, "	y.out, y.spare, y.proving = x.out, x.spare, x.proving\n", "", HN, new),
 ("a search asks for deleted rows first", M, "return skip(m.label[i]) || m.gone(i)", "return m.gone(i) || skip(m.label[i])", HN, new),
 ("labels taken out are not hidden", ST, "	s.hide(gone)\n", "	s.hide(nil)\n", SN, sto),
 ("labels put in are not hidden", ST, "		s.hide(labels)\n", "		s.hide(nil)\n", SN, sto),
 ("searches do not wait for a replacement", ST, ("too.\n		s.gate.Lock()\n", "		s.gate.Unlock()\n	}\n	for"), ("too.\n", "	}\n	for"), SN, sto),
 ("Grow leaves the last row out of the table", M, "		copy(y.rows.hash, x.rows.hash)\n		for i := range int32(m.used()) {", "		copy(y.rows.hash, x.rows.hash)\n		for i := range int32(m.used() - 1) {", HN, "TestGrow|TestMutableGrow"),
 ("Grow forgets the hashes", M, "		copy(y.rows.hash, x.rows.hash)\n", "", HN, "TestGrow|TestMutableGrow"),
 ("a round that leaves no node goes on in parts", R, "	if top < 0 {\n		for", "	if false {\n		for", HN, new),
 ("Repair leaves the rows deleted during a round", R, "	if m.ndel.Load() > 0 {\n		m.lmu.Lock()", "	if false {\n		m.lmu.Lock()", HN, new),
 ("Repair trusts the places behind nodes taken out", R, "if v < 0 && m.round.stray[^v] {", "if false {", HN, new),
 ("Repair forgets the copies", R, "	g.chained.Store(x.chained.Load())\n", "", HN, new + "|TestCopies"),
 ("each insert during a round searches a place on the ring", R, "m.doomed, !x.cut.Load(), false", "m.doomed, false, false", HN, new),
 ("of several lost rows in a line only the first gets a place", R, "			p = i\n", "			break\n", HN, new),
 ("the search for a place starts at the entry point", R, "x.beside(m.s, i)", "x.entry", HN, new),
 ("a row moves though another came between", R, "if x.follower(v.from) != v.i {", "if false {", HN, new),
 ("rows that do not lead back count as if they did", R, "m.rest(!r.lost && r.walk.back && x.proving)", "m.rest(!r.lost && x.proving)", HN, new),
 ("links dropped during the walk are not looked at", G, "x.vers != nil && (x.proving || !x.cut.Load())", "x.vers != nil && !x.cut.Load()", HN, new),
 ("a link dropped during the walk ends the search along the ring", G, "	if x.proving {\n", "	if false {\n", HN, new),
 ("a delete of a copy does not wait for searches", M, "	if k < 0 { // a copy, or a node with copies\n", "	if false {\n", HN, "TestCopies|TestSearchWaitsForAChain|TestMutableConcurrent|TestMutableWritesBeside|Race"),
 ("an opened store does not repair its index", "store/file.go", "s.index.SetRepairShare(0.1)", "s.index.SetRepairShare(0)", SN, sto),
 ("a document deleted twice in one call leaves twice", ST, "old != nil && !slices.Contains(olds, old)", "old != nil", SN, sto),
 ("a label too many leaves the lists", ST, "		from = to + 1\n", "		from = to + 2\n", SN, sto),
]
names = part.split(",")


def plant(fault):
    name, file, a, b, pkg, run = fault
    s = open(f"{repo}/{file}").read()
    for a, b in zip(a, b) if isinstance(a, tuple) else [(a, b)]:
        assert s.count(a) == 1, (name, s.count(a))
        s = s.replace(a, b)
    copy = tempfile.mkdtemp()
    subprocess.run(f"git ls-files hnsw vec store go.mod go.sum docs README.md examples | tar c -T - | tar x -C {copy}", shell=True, cwd=repo, check=True)
    open(f"{copy}/{file}", "w").write(s)
    args = ["go", "test", "-count=1", "-timeout", "400s", "-run", run] + (["-race"] if "Race" in run else []) + [pkg]
    p = subprocess.run(args, cwd=copy, capture_output=True, text=True)
    shutil.rmtree(copy)
    out = p.stdout + p.stderr
    failed = sorted({m.split("/")[0] for m in re.findall(r"--- FAIL: (\S+)", out)})
    ends = re.findall(r"running tests:\n\s+(Test\w+)", out)
    if ends:
        return f"{name}\t{', '.join(failed + ends)}\tdoes not end"
    failed = failed or sorted(set(re.findall(r"/(?:hnsw|store)\.(Test\w+)", out)))[:1]
    how = "" if failed else next((l for l in out.splitlines() if re.match(r"panic|fatal|.*\.go:\d+:\d+:", l)), "")
    says = re.findall(r"\w+_test\.go:\d+: (.*)", out) if failed else []
    says = ([x for x in says if not x.startswith("sha256")] or says or [""])[0]
    return f"{name}\t{', '.join(failed) or how or 'NOT FOUND'}\t{says[:200]}"


with ThreadPoolExecutor(3) as pool:
    for line in pool.map(plant, [f for f in faults if part == "all" or any(n in f[0] for n in names)]):
        print(line, flush=True)
