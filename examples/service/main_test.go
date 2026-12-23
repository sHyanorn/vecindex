package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"math"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sHyanorn/vecindex/vec"
)

const dim, customers = 8, 4

// The test binary runs the service itself when this variable is set, so the
// test kills a process that runs main.
func TestMain(m *testing.M) {
	if os.Getenv("RUN_SERVICE") != "" {
		main()
		return
	}
	os.Exit(m.Run())
}

// document is what a client sent; the zero value stands for no document.
type document struct {
	Customer string
	Vector   []float32
}

// Clients put, replace, move to another customer and delete documents while
// others search, and the process is killed amid the writes, with saves
// among them. After each restart every confirmed write is there, a write
// that was not confirmed is there whole or not at all, and each customer's
// search returns what scoring all of its documents returns. Many documents
// have the same vector, so writes move rows between the index's slots.
func TestKill(t *testing.T) {
	const rounds, clients, idsPerClient = 4, 4, 60
	dir := t.TempDir()
	want := map[string]document{}
	unconfirmed := map[string]document{}
	for round := range rounds + 1 {
		base, kill := start(t, dir)
		q := randomVector(rand.New(rand.NewPCG(8, uint64(round))))
		type place struct {
			customer string
			score    float64
		}
		found := map[string]place{}
		for c := range customers {
			customer := fmt.Sprint("customer ", c)
			hits, err := query(base, customer, q)
			if err != nil {
				t.Fatal(err)
			}
			for _, h := range hits {
				found[h.ID] = place{customer, h.Cosine}
			}
		}
		for id, d := range unconfirmed {
			if f, ok := found[id]; !ok && d.Vector == nil || ok && d.Vector != nil && f == (place{d.Customer, score(q, d.Vector)}) {
				want[id] = d
			}
		}
		compare(t, base, want, q)
		if round == rounds {
			return
		}

		clear(unconfirmed)
		target := 130 + 17*round // confirmed writes until the kill
		confirmed := 0
		var mu sync.Mutex
		var writers, searcher sync.WaitGroup
		for c := range clients {
			r := rand.New(rand.NewPCG(uint64(round), uint64(c)))
			writers.Go(func() {
				for {
					id := fmt.Sprintf("client %d/%d", c, r.IntN(idsPerClient)) // of this client alone
					d := randomDocument(r)
					err := put(base, id, d)
					mu.Lock()
					if err != nil {
						unconfirmed[id] = d
						mu.Unlock()
						return
					}
					want[id] = d
					confirmed++
					last := confirmed == target
					mu.Unlock()
					if last {
						kill()
					}
				}
			})
		}
		searcher.Go(func() {
			for r := rand.New(rand.NewPCG(9, 9)); ; {
				hits, err := query(base, "customer 0", randomVector(r))
				if err != nil {
					return
				}
				slices.SortFunc(hits, func(a, b hit) int { return strings.Compare(a.ID, b.ID) })
				for i := range len(hits) - 1 {
					if hits[i].ID == hits[i+1].ID {
						t.Errorf("a search returned %q twice", hits[i].ID)
					}
				}
			}
		})
		writers.Wait()
		kill() // already dead, unless it refused writes
		searcher.Wait()
		if confirmed < target {
			t.Fatalf("round %d: the service confirmed %d writes, want %d", round, confirmed, target)
		}
		t.Logf("round %d: killed after %d confirmed writes, %d under way", round, confirmed, len(unconfirmed))
	}
}

// A second process started by mistake on the first one's directory, at its
// address or at another, amid its writes and saves, ends and leaves the
// files as they are.
func TestStartedTwice(t *testing.T) {
	dir := t.TempDir()
	base, kill := start(t, dir)
	want := map[string]document{}
	var stop atomic.Bool
	var writer sync.WaitGroup
	writer.Go(func() {
		for r := rand.New(rand.NewPCG(3, 3)); !stop.Load(); {
			id, d := fmt.Sprint(r.IntN(100)), randomDocument(r)
			if err := put(base, id, d); err != nil {
				t.Error(err)
				return
			}
			want[id] = d
		}
	})
	startSecond := func() {
		for addr, want := range map[string]string{strings.TrimPrefix(base, "http://"): "listen tcp", "127.0.0.1:0": "in use by another process"} {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			out, err := command(ctx, dir, addr).CombinedOutput()
			cancel()
			if err == nil || !strings.Contains(string(out), want) {
				t.Errorf("the second process at %s: %v, %s; want an error with %q", addr, err, out, want)
			}
		}
	}
	for i := 0; i < 15 && !t.Failed(); i++ {
		startSecond()
	}
	stop.Store(true)
	writer.Wait()
	if runtime.GOOS != "windows" { // where the test cannot write to the log either
		path := filepath.Join(dir, "log")
		log, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
		if err != nil {
			t.Fatal(err)
		}
		log.WriteString("half") // of a line, as a write under way leaves the log
		log.Close()
		startSecond()
		if b, err := os.ReadFile(path); !bytes.HasSuffix(b, []byte("half")) {
			t.Errorf("the second process cut the log, %v", err)
		}
	}
	kill()
	base, _ = start(t, dir)
	compare(t, base, want, randomVector(rand.New(rand.NewPCG(4, 4))))
}

// A process that stops after a save's rename and before the log is emptied,
// and one that stops amid a line of the log, leave the documents whole, and
// the writes it replays count toward the next save.
func TestReplayOverSave(t *testing.T) {
	dir := t.TempDir()
	want := map[string]document{}
	r := rand.New(rand.NewPCG(1, 1))
	path := filepath.Join(dir, "log")
	for i := range 3 {
		s := open(dir, dim)
		if s.logged != 200*i {
			t.Fatalf("%d writes counted after a replay of %d", s.logged, 200*i)
		}
		s.next = math.MaxInt32 - 50 // the labels wrap around
		srv := httptest.NewServer(s)
		compare(t, srv.URL, want, randomVector(r))
		for range 200 {
			id := fmt.Sprint(r.IntN(100))
			d := randomDocument(r)
			if err := put(srv.URL, id, d); err != nil {
				t.Fatal(err)
			}
			want[id] = d
		}
		if s.index.Len() != len(s.docs) {
			t.Fatalf("the index holds %d rows for %d documents", s.index.Len(), len(s.docs))
		}
		log, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.save(); err != nil {
			t.Fatal(err)
		}
		if fi, err := s.log.Stat(); err != nil || fi.Size() != 0 {
			t.Fatalf("after a save the log holds %d bytes, %v", fi.Size(), err)
		}
		srv.Close()
		s.log.Close()
		if err := os.WriteFile(path, append(log, log[:20]...), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// A save that fails, at a write or at the rename, leaves the last save and
// the log as they were and no temporary file.
func TestFailedSave(t *testing.T) {
	dir := t.TempDir()
	index, tmp := filepath.Join(dir, "index"), filepath.Join(dir, "index.tmp")
	s := open(dir, dim)
	defer func() { s.log.Close() }()
	if err := s.write(entry{ID: "a", Customer: "customer 0", Vector: randomVector(rand.New(rand.NewPCG(5, 5)))}); err != nil {
		t.Fatal(err)
	}
	faults := map[string]func() error{"rename": func() error { return os.Mkdir(index, 0o700) }}
	if runtime.GOOS == "linux" {
		faults["write"] = func() error { return os.Symlink("/dev/full", tmp) }
	}
	for name, fault := range faults {
		if err := fault(); err != nil {
			t.Fatal(err)
		}
		if err := s.save(); err == nil {
			t.Errorf("%s: the save returned no error", name)
		}
		if _, err := os.Lstat(tmp); err == nil {
			t.Errorf("%s: the failed save left index.tmp", name)
		}
		os.Remove(index)
		s.log.Close()
		if s = open(dir, dim); len(s.docs) != 1 {
			t.Errorf("%s: a restart after the failed save has %d documents, want 1", name, len(s.docs))
		}
	}
}

// A write that the log does not take ends the process unconfirmed.
func TestFailedLog(t *testing.T) {
	if dir := os.Getenv("FAILED_LOG"); dir != "" {
		s := open(dir, dim)
		s.log, _ = os.Open(s.log.Name()) // for reading only
		fmt.Println("confirmed", s.write(entry{ID: "a", Customer: "customer 0", Vector: randomVector(rand.New(rand.NewPCG(6, 6)))}))
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestFailedLog$")
	cmd.Env = append(os.Environ(), "FAILED_LOG="+t.TempDir())
	if out, err := cmd.CombinedOutput(); err == nil || strings.Contains(string(out), "confirmed") {
		t.Errorf("a write that its log refused: %v, %s", err, out)
	}
}

// A changed byte in the documents, the index or a line of the log stops the
// service at start with an error.
func TestDamage(t *testing.T) {
	dir := t.TempDir()
	s := open(dir, dim)
	r := rand.New(rand.NewPCG(2, 2))
	for i := range 20 {
		if i == 10 {
			if err := s.save(); err != nil {
				t.Fatal(err)
			}
		}
		if err := s.write(entry{ID: fmt.Sprint(i), Customer: "customer 0", Vector: randomVector(r)}); err != nil {
			t.Fatal(err)
		}
	}
	s.log.Close()
	for _, c := range []struct {
		file string
		at   float64 // the byte, as a share of the file
	}{{"index", 0}, {"index", 0.02}, {"index", 0.5}, {"log", 0}, {"log", 0.5}, {"log", 1}} {
		path := filepath.Join(dir, c.file)
		whole, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		b := slices.Clone(whole)
		b[int(c.at*float64(len(b)-1))] ^= 1
		if err := os.WriteFile(path, b, 0o600); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		out, err := command(ctx, dir, "127.0.0.1:0").CombinedOutput()
		cancel()
		if err == nil || !strings.Contains(string(out), "CRC-32") {
			t.Errorf("%s changed at %v of its length: %v, %s; want an error with CRC-32", c.file, c.at, err, out)
		}
		if err := os.WriteFile(path, whole, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	_, kill := start(t, dir)
	kill()
}

// Requests the index cannot take are refused and change nothing.
func TestRefuses(t *testing.T) {
	s := open(t.TempDir(), dim)
	defer s.log.Close()
	srv := httptest.NewServer(s)
	defer srv.Close()
	r := rand.New(rand.NewPCG(1, 1))
	want := map[string]document{"a": {"customer 0", randomVector(r)}}
	if err := put(srv.URL, "a", want["a"]); err != nil {
		t.Fatal(err)
	}
	for name, v := range map[string][]float32{"short": {1}, "zero": make([]float32, dim), "two rows": make([]float32, 2*dim), "empty": {}} {
		if err := put(srv.URL, "a", document{"customer 1", v}); err == nil {
			t.Errorf("a put of a vector that is %s was taken", name)
		}
		if _, err := query(srv.URL, "customer 0", v); err == nil || !strings.HasPrefix(err.Error(), "400") {
			t.Errorf("a query with a vector that is %s: %v, want status 400", name, err)
		}
	}
	for _, k := range []any{nil, 0, -1, 101} {
		err := call(srv.URL+"/search", map[string]any{"customer": "customer 0", "vector": want["a"].Vector, "k": k}, nil)
		if err == nil || !strings.Contains(err.Error(), "1 to 100") {
			t.Errorf("a query with k %v: %v, want an error with 1 to 100", k, err)
		}
	}
	if err := put(srv.URL, "", document{"customer 0", randomVector(r)}); err == nil {
		t.Error("a put without an ID was taken")
	}
	for _, c := range []struct{ path, body, want string }{
		{"/write", `{"id": "a", "delet": true}`, "delet"},
		{"/write", `{"id": "b", "custmer": "customer 0", "vector": [1, 2, 3, 4, 5, 6, 7, 8]}`, "custmer"},
		{"/write", `{"id": "b", "vector": [1, 2, 3, 4, 5, 6, 7, 8]}`, "needs a customer"},
		{"/search", `{"vector": [1, 2, 3, 4, 5, 6, 7, 8], "k": 10}`, "needs a customer"},
		{"/search", `{"custmer": "customer 0", "vector": [1, 2, 3, 4, 5, 6, 7, 8], "k": 10}`, "custmer"},
		{"/read", `{"id": "b"}`, "404"},
	} {
		if err := call(srv.URL+c.path, json.RawMessage(c.body), nil); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s of %s: %v, want an error with %s", c.path, c.body, err, c.want)
		}
	}
	// A body is one JSON document, which spaces may follow.
	for path, body := range map[string]string{
		"/write":  `{"id": "a", "delete": true}`,
		"/search": `{"customer": "customer 0", "vector": [1, 2, 3, 4, 5, 6, 7, 8], "k": 10}`,
		"/read":   `{"id": "a"}`,
	} {
		for more, status := range map[string]int{body: 400, "x": 400, "}": 400, " \n": 200} {
			if path == "/write" && status == 200 {
				continue // deletes the document
			}
			resp, err := http.Post(srv.URL+path, "application/json", strings.NewReader(body+"\n"+more))
			if err != nil {
				t.Fatal(err)
			}
			msg, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode != status || status == 400 && !strings.Contains(string(msg), "after the first JSON document") {
				t.Errorf("%s of %s and then %q: %s: %s, want status %d", path, body, more, resp.Status, msg, status)
			}
		}
	}
	compare(t, srv.URL, want, randomVector(r))
}

// A document comes back as it was written, by its ID and with its text in a
// search, from the log and from a save, and a delete takes it away.
func TestRead(t *testing.T) {
	dir := t.TempDir()
	want := entry{ID: "a/1", Customer: "customer 0", Text: "red \"shoes\"\n", Vector: []float32{3, 1, 4, 1, 5, 9, 2, 6}}
	for i, step := range []string{"write", "log", "save"} {
		s := open(dir, dim)
		srv := httptest.NewServer(s)
		if i == 0 {
			if err := call(srv.URL+"/write", want, nil); err != nil {
				t.Fatal(err)
			}
		}
		var got entry
		if err := call(srv.URL+"/read", map[string]any{"id": want.ID}, &got); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("after the %s: read %+v, %v; want %+v", step, got, err, want)
		}
		if hits, err := query(srv.URL, want.Customer, want.Vector); err != nil || len(hits) != 1 || hits[0].Text != want.Text {
			t.Errorf("after the %s: hits %+v, %v; want the text %q", step, hits, err, want.Text)
		}
		if i == 1 {
			if err := s.save(); err != nil {
				t.Fatal(err)
			}
		}
		if i == 2 {
			if err := put(srv.URL, want.ID, document{}); err != nil {
				t.Fatal(err)
			}
			if err := call(srv.URL+"/read", map[string]any{"id": want.ID}, nil); err == nil || !strings.Contains(err.Error(), "404") {
				t.Errorf("a deleted document read: %v, want status 404", err)
			}
		}
		srv.Close()
		s.log.Close()
	}
}

// command returns the command that runs the service on dir and addr.
func command(ctx context.Context, dir, addr string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, os.Args[0], "-addr", addr, "-dir", dir, "-dim", fmt.Sprint(dim), "-save-every", "50")
	cmd.Env = append(os.Environ(), "RUN_SERVICE=1")
	return cmd
}

// start runs the service on dir in a process of its own and returns its
// URL and a function that kills it, SIGKILL on Unix, and waits.
func start(t *testing.T, dir string) (base string, kill func()) {
	t.Helper()
	cmd := command(context.Background(), dir, "127.0.0.1:0")
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	lines := bufio.NewReader(stderr)
	first, _ := lines.ReadString('\n')
	_, addr, ok := strings.Cut(strings.TrimSpace(first), "listening on ")
	kill = sync.OnceFunc(func() {
		cmd.Process.Kill()
		if rest, _ := io.ReadAll(lines); len(rest) > 0 {
			t.Errorf("the service wrote %s", rest)
		}
		cmd.Wait()
	})
	t.Cleanup(kill)
	if !ok {
		t.Fatalf("the service did not start: %s", first)
	}
	return "http://" + addr, kill
}

// put puts d under id, or deletes id where d is the zero document.
func put(base, id string, d document) error {
	return call(base+"/write", entry{ID: id, Customer: d.Customer, Vector: d.Vector, Delete: d.Vector == nil}, nil)
}

func query(base, customer string, q []float32) (hits []hit, err error) {
	err = call(base+"/search", map[string]any{"customer": customer, "vector": q, "k": 100}, &hits)
	return hits, err
}

func call(url string, in, out any) error {
	b, err := json.Marshal(in)
	if err != nil {
		return err
	}
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("%s: %s", resp.Status, msg)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// compare checks that each customer's search returns its documents in want,
// scored and ordered as computing every cosine does.
func compare(t *testing.T, base string, want map[string]document, q []float32) {
	t.Helper()
	for c := range customers {
		customer := fmt.Sprint("customer ", c)
		exact := []hit{}
		for _, id := range slices.Sorted(maps.Keys(want)) {
			if d := want[id]; d.Customer == customer {
				exact = append(exact, hit{ID: id, Cosine: score(q, d.Vector)})
			}
		}
		order := func(a, b hit) int { return cmp.Or(cmp.Compare(b.Cosine, a.Cosine), strings.Compare(a.ID, b.ID)) }
		slices.SortFunc(exact, order)
		if len(exact) > 100 {
			t.Fatalf("%s has %d documents, more than a search returns", customer, len(exact))
		}
		got, err := query(base, customer, q)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.IsSortedFunc(got, func(a, b hit) int { return cmp.Compare(b.Cosine, a.Cosine) }) {
			t.Fatalf("%s: the hits are not in order: %v", customer, got)
		}
		slices.SortFunc(got, order) // hits with one score come in any order
		if !slices.Equal(got, exact) {
			t.Fatalf("%s: the search returned %d documents, %v; want %d, %v", customer, len(got), got, len(exact), exact)
		}
	}
}

// score returns the cosine of q and v as hnsw.Cosine computes it.
func score(q, v []float32) float64 {
	q = slices.Clone(q)
	if vec.Normalize(q, dim) != nil {
		return 0
	}
	return float64(vec.Dot32(q, v) * vec.Matrix{Dim: dim, Data: v}.InvNorms()[0])
}

// randomDocument returns no document in one call of four, and in half of the
// others one with a vector of five.
func randomDocument(r *rand.Rand) document {
	if r.IntN(4) == 0 {
		return document{}
	}
	v := randomVector(r)
	if r.IntN(2) == 0 {
		v = randomVector(rand.New(rand.NewPCG(7, r.Uint64N(5))))
	}
	return document{fmt.Sprint("customer ", r.IntN(customers)), v}
}

// randomVector returns a vector that is not of unit length.
func randomVector(r *rand.Rand) []float32 {
	v := make([]float32, dim)
	for i := range v {
		v[i] = float32(r.NormFloat64()) * 3
	}
	return v
}
