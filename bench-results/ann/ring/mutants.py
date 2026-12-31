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
TESTS = "TestEveryNode|TestReachWhile|TestSearchOver|TestWalk|TestRowsOn|TestRing|TestListsAlone|TestRepairKeeps|TestRepairFinds|TestFilesFind|TestNoRowIsLost|TestCheckFindsRing|TestInsertsFind|TestLoadsSearch|TestNewMutableFrom|TestFewLost|TestLoadsMark|TestLongRows|TestTies|TestLostRowsStay|TestLongChains|TestL2Hashes|TestStronglyConnected|TestReachableIs|TestMutableInsertsEqualBuild|TestFirstVersionHashes"
MUTANTS = [  # name, file, text, what takes its place
    ("Search does not go along the ring", "filter.go", "		x.searchLayer(s, q, append(s.eps[:0], cur), ef, 0, skip)\n", "		ring := s.ring\n		s.ring = false\n		x.searchLayer(s, q, append(s.eps[:0], cur), ef, 0, skip)\n		s.ring = ring\n"),
    ("a search does not begin again if an insert cuts a row off meanwhile", "filter.go", "if s.ring || !x.cut.Load() {", "if true {"),
    ("SearchFunc does not go along the ring", "func.go", "	s.ring = x.cut.Load()\n", "	s.ring = false\n"),
    ("steps without a mark are taken only if it is clear before", "ring.go", "v >= 0 && full || s.visited[last] == s.epoch {", "v >= 0 || s.visited[last] == s.epoch {"),
    ("steps without a mark are always taken", "ring.go", "v >= 0 && full || s.visited[last] == s.epoch {", "s.visited[last] == s.epoch {"),
    ("a search does not go on along ties", "ring.go", "|| !full || d != s.res[0].d || last == s.res[0].id {", "|| !full || d != s.res[0].d || last >= 0 {"),
    ("it goes on without end", "ring.go", "if s.steps == ef || s.ties == 0", "if s.ties == 0"),
    ("Reachable does not follow the ring", "hnsw.go", "if layer == 0 && x.cut.Load() {\n				nb", "if false {\n				nb"),
    ("every row is wanted", "ring.go", "x.metric != InnerProduct || len(nb) == 0 {", "true {"),
    ("none is by InnerProduct", "ring.go", "	if k < 0 {\n		return true, len(nb) + 1\n	}\n	return false, k + 2", "	return false, max(k, 0) + 2"),
    ("a place does not count the node after", "ring.go", "way += x.far(i, ^n)", "way += 0 * x.far(i, ^n)"),
    ("places are not spread over ties", "ring.go", "s.res[(int(i)+h)%len(s.res)]", "s.res[h]"),
    ("the ring's distances by InnerProduct are not Euclidean", "ring.go", "		return vec.L2Sq32(x.vec(i), x.vec(j))\n	case Cosine:", "		_ = vec.L2Sq32\n		return x.between(i, j)\n	case Cosine:"),
    ("a place is searched with ef 8", "ring.go", "const placeEf = 64", "const placeEf = 8"),
    ("a place is searched with ef 400", "ring.go", "const placeEf = 64", "const placeEf = 400"),
    ("a place is searched along the lists alone", "ring.go", "	if s.ring = true; s.scored == nil {", "	if s.scored == nil {"),
    ("and so go the searches of inserts, along the ring", "ring.go", "	s.ring, s.ties = false, -1\n", "	s.ties = -1\n"),
    ("a node can come behind one that is not on the ring", "ring.go", "		if !x.onRing(p) {\n			continue\n		}\n", ""),
    ("a build marks no step to rows that the lists lead to", "ring.go", "		x.markBeside(s, low, left)\n", "		_ = left\n"),
    ("it marks them only beside rows that the lists lose", "ring.go", "			if in[i] < 2 {", "			if low[i] < 0 {"),
    ("it marks them everywhere", "ring.go", "few[nb[0]] > max(1, all[nb[0]]/16) && !", "few[nb[0]] >= 0 && !"),
    ("a load searches a place for each row that the lists lose", "ring.go", "each < took {", "false {"),
    ("also for those that are not wanted", "ring.go", "		if !ok {\n			x.enter(i, x.beside(s, i), false)\n		}\n		return !ok\n", "		_ = ok\n		return false\n"),
    ("it searches also when it has spent its effort", "ring.go", "at >= 0 && !long || left < 0 || left+all < took {", "at >= 0 && !long || left+all < took {"),
    ("any place is near enough", "ring.go", "				limit := near\n				if first > 0 {", "				limit := float32(math.Inf(1))\n				if false {"),
    ("so is one that is only near for the last search", "ring.go", "limit = min(near, 4*near*x.far(i, e)/first)", "_ = first"),
    ("nodes come in the order of their numbers", "ring.go", "cmp.Or(cmp.Compare(pos[a], pos[b]), cmp.Compare(a, b))", "cmp.Compare(a, b)"),
    ("the nodes before in a chain do not count", "ring.go", "low[p] >= 0 || chain == 5 {", "low[p] >= 0 || chain == 1 {"),
    ("a chain can be of any length", "ring.go", "low[p] >= 0 || chain == 5 {", "low[p] >= 0 || chain == 1e9 {"),
    ("a long chain is taken before a search", "ring.go", "at >= 0 && !long || left < 0 || left+all < took {", "at >= 0 && (long || at >= 0) || left < 0 || left+all < took {"),
    ("a search is not bounded by all that is left", "ring.go", " || left+all < took {", " {"),
    ("what is left goes if no lost row is wanted", "ring.go", "	if len(lost) == 0 {\n		return all\n	}\n", ""),
    ("the first search is free", "ring.go", "searchEffort+1024*row, float32(0)", "0., float32(0)"),
    ("looks at places are not bounded", "ring.go", "looks += each; looks >= 0 {", "looks += each; true {"),
    ("asking whether rows are wanted does not count", "ring.go", "left, all = left-float64(n)*row, all-float64(n)*row", "_ = n"),
    ("nor does it for marks", "ring.go", "if left -= float64(n * (x.dim + 24)); ok {", "if _ = n; ok {"),
    ("nor has it a bound", "ring.go", "min(len(nb), 8, most-1)", "min(len(nb), 8)"),
    ("it asks by all links", "ring.go", "min(len(nb), 8, most-1)", "min(len(nb), most-1)"),
    ("it asks by the first link alone", "ring.go", "min(len(nb), 8, most-1)", "min(len(nb), 1, most-1)"),
    ("an insert takes all steps along ties", "ring.go", "		s.ties = placeEf\n", "		s.ties = -1\n"),
    ("a load takes as few", "ring.go", "; s.scored == nil {", "; true {"),
    ("a place that is taken stays among the free ones", "ring.go", "e, free[at] = free[at], i", "e = free[at]"),
    ("NewMutableFrom does not take the ring", "mutable.go", "		copy(y.next, x.next)\n		return m, nil\n", "		y.thread(m.s, nil, m.inGraph)\n		return m, nil\n"),
    ("nor cut", "mutable.go", "	if y.cut.Store(x.cut.Load()); x.next != nil {", "	if x.next != nil {"),
    ("without a ring it makes none", "mutable.go", "			y.enter(i, last, false)\n", "			_ = last\n"),
    ("a repair marks them too", "ring.go", "	if old == nil && !whole {\n		x.mark", "	if !whole {\n		x.mark"),
    ("a repair makes the ring anew", "mutable.go", "g.thread(m.s, x.next, func", "g.thread(m.s, nil, func"),
    ("a repair does not keep the places that searches chose", "ring.go", "if v < 0 && low[i] < 0 && in(i) && x.onRing(e) {", "if v < 0 && v >= 0 && low[i] < 0 && in(i) && x.onRing(e) {"),
    ("it keeps the marks of rows that the lists lead to again", "ring.go", "if v < 0 && low[i] < 0 && in(i)", "if v < 0 && in(i)"),
    ("it keeps all places", "ring.go", "if v < 0 && low[i] < 0 && in(i)", "if low[i] < 0 && in(i)"),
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
