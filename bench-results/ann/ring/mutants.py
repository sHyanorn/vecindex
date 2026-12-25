# mutants.py: takes each part of the ring out of a copy of the library, one at a
# time, runs the tests, and prints the first test that fails, or none.
#   python3 mutants.py [NAME...] > mutants.txt
import concurrent.futures
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile

ROOT = pathlib.Path(__file__).resolve().parents[3]
TESTS = "TestEveryNode|TestReachWhile|TestSearchOver|TestWalk|TestRowsOn|TestRing|TestListsAlone|TestRepairKeeps|TestRepairFinds|TestFilesFind|TestNoRowIsLost|TestCheckFindsRing|TestInsertsFind|TestLoadsSearch|TestNewMutableFrom|TestFewLost|TestLostRowsStay|TestLongChains|TestL2Hashes|TestStronglyConnected|TestReachableIs|TestMutableInsertsEqualBuild|TestFirstVersionHashes"
MUTANTS = [  # name, file, text, what takes its place
    ("Search does not go along the ring", "filter.go", "		x.searchLayer(s, q, append(s.eps[:0], cur), ef, 0, skip)\n", "		ring := s.ring\n		s.ring = false\n		x.searchLayer(s, q, append(s.eps[:0], cur), ef, 0, skip)\n		s.ring = ring\n"),
    ("a search does not begin again if an insert cuts a row off meanwhile", "filter.go", "if s.ring || !x.cut.Load() {", "if true {"),
    ("SearchFunc does not go along the ring", "func.go", "	s.ring = x.cut.Load()\n", "	s.ring = false\n"),
    ("SearchFunc takes no marked step", "func.go", "			if first && s.ring {", "			if first && s.ring && !s.ring {"),
    ("with a filter steps without a mark are not taken", "ring.go", "	case last < 0 && first && !full:", "	case last < 0 && first && !full && full:"),
    ("steps without a mark are always taken", "hnsw.go", "if v := atomic.LoadInt32(&x.next[c.id]); v < 0 && visited[^v] != epoch {", "if v := min(x.next[c.id], ^x.next[c.id]); visited[^v] != epoch {"),
    ("a search does not go on along ties", "ring.go", "	case last >= 0 && full && d ==", "	case last >= 0 && !full && d =="),
    ("it goes on without end", "ring.go", "last != s.res[0].id && s.steps < ef:", "last != s.res[0].id:"),
    ("a search ends when its candidates do", "ring.go", "	for !full && len(s.cand) == 0 {", "	for full && len(s.cand) == 0 {"),
    ("Reachable does not follow the ring", "hnsw.go", "if layer == 0 && x.cut.Load() {\n				nb", "if false {\n				nb"),
    ("every row is wanted", "ring.go", "	if x.metric != InnerProduct {\n		return true\n	}\n	own", "	if true {\n		return true\n	}\n	own"),
    ("none is by InnerProduct", "ring.go", "	own := x.between(i, i)\n	return !", "	own := x.between(i, i)\n	return false && !"),
    ("a place does not count the node after", "ring.go", "way += x.far(i, ^n)", "way += 0 * x.far(i, ^n)"),
    ("places are not spread over ties", "ring.go", "s.res[(int(i)+h)%len(s.res)]", "s.res[h]"),
    ("the ring's distances by InnerProduct are not Euclidean", "ring.go", "		return vec.L2Sq32(x.vec(i), x.vec(j))\n	case Cosine:", "		_ = vec.L2Sq32\n		return x.between(i, j)\n	case Cosine:"),
    ("a place is searched with ef 8", "ring.go", "const placeEf = 64", "const placeEf = 8"),
    ("a place is searched with ef 400", "ring.go", "const placeEf = 64", "const placeEf = 400"),
    ("a place is searched along the lists alone", "ring.go", "	s.ring = true\n", ""),
    ("and so go the searches of inserts, along the ring", "ring.go", "	s.ring = false\n", ""),
    ("a node can come behind one that is not on the ring", "ring.go", "		if !x.onRing(p) {\n			continue\n		}\n", ""),
    ("a build marks no step to rows that the lists lead to", "ring.go", "		x.markBeside(s, low)\n", ""),
    ("it marks them only beside rows that the lists lose", "ring.go", "			if in[i] < 2 {", "			if low[i] < 0 {"),
    ("it marks them everywhere", "ring.go", "few[nb[0]] > max(1, all[nb[0]]/16) && !", "few[nb[0]] >= 0 && !"),
    ("a load searches a place for each row that the lists lose", "ring.go", "each < took {", "false {"),
    ("also for those that are not wanted", "ring.go", "		if x.wanted(s, i) {\n			lost", "		if true {\n			lost"),
    ("it searches also when it has spent its effort", "ring.go", "at >= 0 && !long || left < 0 {", "at >= 0 && !long {"),
    ("any place is near enough", "ring.go", "			limit := near\n			if first > 0 {", "			limit := float32(math.Inf(1))\n			if false {"),
    ("so is one that is only near for the last search", "ring.go", "limit = min(near, 4*near*x.far(i, e)/first)", "_ = first"),
    ("nodes come in the order of their numbers", "ring.go", "cmp.Or(cmp.Compare(pos[a], pos[b]), cmp.Compare(a, b))", "cmp.Compare(a, b)"),
    ("the nodes before in a chain do not count", "ring.go", "low[p] >= 0 || chain == 5 {", "low[p] >= 0 || chain == 1 {"),
    ("a chain can be of any length", "ring.go", "low[p] >= 0 || chain == 5 {", "low[p] >= 0 || chain == 1e9 {"),
    ("a long chain is taken before a search", "ring.go", "at >= 0 && !long || left < 0 {", "at >= 0 && (long || at >= 0) || left < 0 {"),
    ("a place that is taken stays among the free ones", "ring.go", "e, free[at] = free[at], i", "e = free[at]"),
    ("NewMutableFrom does not take the ring", "mutable.go", "		copy(y.next, x.next)\n		return m, nil\n", "		y.thread(m.s, nil, m.inGraph)\n		return m, nil\n"),
    ("nor cut", "mutable.go", "	if y.cut.Store(x.cut.Load()); x.next != nil {", "	if x.next != nil {"),
    ("without a ring it makes none", "mutable.go", "			y.enter(i, last, false)\n", "			_ = last\n"),
    ("a repair marks them too", "ring.go", "	if old == nil && !whole {\n		x.mark", "	if !whole {\n		x.mark"),
    ("a repair makes the ring anew", "mutable.go", "g.thread(m.s, x.next, func", "g.thread(m.s, nil, func"),
    ("a repair does not keep the places that searches chose", "ring.go", "low[i] >= 0 || chosen ||", "low[i] >= 0 ||"),
    ("nor those of rows that are not wanted", "ring.go", "|| chosen || !x.wanted(s, i)", "|| chosen"),
    ("it keeps the marks of rows that the lists lead to again", "ring.go", "chosen && low[i] < 0", "chosen"),
    ("it keeps all places", "ring.go", "low[i] >= 0 || chosen || !x.wanted(s, i)", "true"),
    ("a search for a place starts at the entry point", "ring.go", "x.place(s, i, x.unit(s, x.vec(i)), e)", "x.place(s, i, x.unit(s, x.vec(i)), x.entry)"),
    ("an insert starts at the nearest node", "hnsw.go", "x.place(s, i, q, ep)", "_ = ep\n				x.place(s, i, q, s.w[0].id)"),
    ("walk puts nodes behind the one it came from", "ring.go", "					e = nb[k]\n", "					_ = k\n"),
    ("walk does not look for ways back", "ring.go", "back = back && (first < low[i] || i == x.entry)", "_ = first"),
    ("Check does not look at the lists", "ring.go", "	if !whole {\n		return errors", "	if false {\n		return errors"),
    ("Check does not look at the ring", "ring.go", "(i == x.entry) != (n == 1) {", "false {"),
    ("inserts do not look at the links they drop", "hnsw.go", "	if s.whole && layer == 0 {", "	if false {"),
    ("nor chain", "copies.go", "			s.whole, s.gone = x.vers != nil && !x.cut.Load(), s.gone[:0]\n", "			s.whole = false\n"),
    ("cut is set after the lists have changed", "ring.go", "			s.gone = append(s.gone, link{e, j})\n			x.cut.Store(true)\n", "			s.gone = append(s.gone, link{e, j})\n"),
    ("the short test does not see the links of kept neighbors", "ring.go", "		for _, j := range x.links(s, r.id) {\n			s.visited[j] = s.epoch\n		}\n", "		_ = r\n"),
    ("it does not step back", "ring.go", "	s.next = append(s.next[:0], j)\n	for h := 0;", "	s.next = append(s.next[:0], j)\n	for h := 16;"),
    ("it steps back through the node that drops the link", "ring.go", "if i == without || slices", "if slices"),
    ("a search for a way round goes on after it has found one", "ring.go", "		s.goal = ^g.to\n", ""),
    ("the next search ends at its goal too", "ring.go", "		s.goal = 0\n", ""),
    ("each alarm is taken for false", "ring.go", "linked = s.visited[g.to] == s.epoch", "linked = true"),
    ("each alarm is taken for true", "ring.go", "linked = s.visited[g.to] == s.epoch", "linked = false"),
    ("nobody asks for a link to a new node", "hnsw.go", "	x.settle(s, linked)", "	x.settle(s, true)"),
    ("a new node comes on the ring before it leads on", "ring.go", "	atomic.StoreInt32(&x.next[i], x.next[e]) // before a search can come to i\n	if mark {\n		i = ^i\n	}\n	atomic.StoreInt32(&x.next[e], i)\n", "	v, j := x.next[e], i\n	if mark {\n		j = ^i\n	}\n	atomic.StoreInt32(&x.next[e], j)\n	atomic.StoreInt32(&x.next[i], v)\n"),
    ("Grow forgets the ring", "mutable.go", "	y.used.Store(x.used.Load())\n	copy(y.next, x.next)\n", "	y.used.Store(x.used.Load())\n"),
    ("Grow forgets cut", "mutable.go", "	y.cut.Store(x.cut.Load())\n", ""),
    ("a repair forgets cut", "mutable.go", "	x.cut.Store(g.cut.Load())\n", ""),
    ("ReadMutable makes no ring", "io.go", "	x.thread(m.s, nil, m.inGraph)\n", "	x.next = make([]int32, x.n)\n"),
    ("Read and View make none", "io.go", "	x.threadAll()\n", ""),
    ("Build makes none", "hnsw.go", "	x.threadAll()\n", ""),
]


def run(mutant):
    name, file, old, new = mutant
    with tempfile.TemporaryDirectory() as d:
        for p in "go.mod", "go.sum", "hnsw", "vec", "store":
            (shutil.copytree if (ROOT / p).is_dir() else shutil.copy)(ROOT / p, pathlib.Path(d) / p)
        p = pathlib.Path(d) / "hnsw" / file
        s = p.read_text()
        assert s.count(old) == 1, (name, s.count(old))
        p.write_text(s.replace(old, new))
        failed = []
        for pattern, package in (TESTS, "./hnsw"), ("TestOpenFinds", "./store"):
            r = subprocess.run(["go", "test", "-timeout", "300s", "-run", pattern, package], cwd=d, capture_output=True, text=True)
            out = r.stdout + r.stderr
            if r.returncode:
                failed += re.findall(r"^--- FAIL: (\w+)", out, re.M) or (["it does not build"] if "build failed" in out else ["a panic or the time limit"])
    return name, failed


if __name__ == "__main__":
    chosen = [m for m in MUTANTS if len(sys.argv) == 1 or any(a in m[0] for a in sys.argv[1:])]
    with concurrent.futures.ThreadPoolExecutor(3) as pool:
        for name, failed in pool.map(run, chosen):
            print(f"{name}\t{', '.join(sorted(set(failed))) or 'NONE'}", flush=True)
