package store

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/sHyanorn/vecindex/hnsw"
)

const clients = 4

// The test binary writes to a store itself when STORE_DIR is set, so that a
// test can kill a process that does.
func TestMain(m *testing.M) {
	if dir := os.Getenv("STORE_DIR"); dir != "" {
		if err := child(dir, os.Getenv("STORE_ROUND"), os.Getenv("STORE_KILL")); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	os.Exit(m.Run())
}

// child makes the writes of a round, each client one after the other, and
// prints the client after each write that is confirmed. It kills itself at the
// step kill of a save.
func child(dir, round, kill string) error {
	saveEvery = 50
	step = func(at string) {
		if kill != "" && strings.HasPrefix(at, kill) {
			p, _ := os.FindProcess(os.Getpid())
			p.Kill()
			time.Sleep(time.Minute) // select {} would be a deadlock to the runtime if it is first
		}
	}
	s, err := Open(dir, dim, hnsw.Cosine)
	if err != nil {
		return err
	}
	errs := make(chan error)
	for c := range clients {
		w := newWriter(round, c)
		go func() {
			for range 1000 {
				put, deleted := w.next()
				if err := errors.Join(s.Put(put...), s.Delete(deleted...)); err != nil {
					errs <- err
				}
				fmt.Println(c)
			}
			errs <- nil
		}()
	}
	for range clients {
		if err := <-errs; err != nil {
			return err
		}
	}
	return nil
}

// writer gives the writes of a client in a round, the same in each process.
type writer struct {
	r      *rand.Rand
	client string
}

func newWriter(round string, c int) *writer {
	return &writer{rand.New(rand.NewPCG(uint64(len(round)), uint64(c))), fmt.Sprint(c)}
}

// next returns up to four documents of the client to put, or two to delete.
func (w *writer) next() (put []Doc, deleted []string) {
	from := w.r.IntN(60)
	for i := range 1 + w.r.IntN(4) {
		d := randomDoc(w.r, 1)
		d.ID = fmt.Sprint(w.client, "/", from+i)
		if d.Fields == nil {
			d.Fields = map[string]string{}
		}
		d.Fields["client"] = w.client
		put = append(put, d)
	}
	if w.r.IntN(4) == 0 {
		return nil, []string{put[0].ID, "none"}
	}
	return put, nil
}

// Four clients put, replace and delete documents, several in one Put, in a
// process that is killed amid the writes and at each step of a save. After
// each kill a client's documents are those after its last confirmed write or
// after the one that was under way, and the next process goes on from there.
func TestKill(t *testing.T) {
	dir := t.TempDir()
	want := make([]map[string]Doc, clients)
	for c := range want {
		want[c] = map[string]Doc{}
	}
	round := ""
	for _, kill := range []string{"", "renames log", "has two logs", "writes save", "", "renames save", "removes", "", "has two logs", "has two logs", ""} {
		round += "+"
		cmd := exec.Command(os.Args[0])
		cmd.Env = append(os.Environ(), "STORE_DIR="+dir, "STORE_ROUND="+round, "STORE_KILL="+kill)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		stdout, err := cmd.StdoutPipe()
		must(t, err)
		must(t, cmd.Start())
		confirmed := make([]int, clients)
		lines := bufio.NewScanner(stdout)
		for n := 1; lines.Scan(); n++ {
			var c int
			fmt.Sscan(lines.Text(), &c)
			confirmed[c]++
			if kill == "" && n == 170+13*len(round) {
				must(t, cmd.Process.Kill())
			}
		}
		if err := cmd.Wait(); err == nil || cmd.ProcessState.ExitCode() == 0 || stderr.Len() > 0 {
			t.Fatalf("kill %q: the process was not killed: %v, %s", kill, err, stderr.Bytes())
		}
		// The next process has to open what this one left, not what Close leaves.
		copied := t.TempDir()
		must(t, os.CopyFS(copied, os.DirFS(dir)))
		s := open(t, copied, hnsw.Cosine)
		all, underWay := map[string]Doc{}, 0
		for c := range want {
			got := map[string]Doc{}
			for d := range s.All(map[string]string{"client": fmt.Sprint(c)}) {
				got[d.ID] = d
			}
			w := newWriter(round, c)
			for i := 0; i < confirmed[c] || i == confirmed[c] && !reflect.DeepEqual(got, want[c]); i++ {
				if i == confirmed[c] {
					underWay++
				}
				put, deleted := w.next()
				for _, d := range put {
					want[c][d.ID] = d
				}
				for _, id := range deleted {
					delete(want[c], id)
				}
			}
			if !reflect.DeepEqual(got, want[c]) {
				t.Fatalf("round %d, kill %q: after %d confirmed writes client %d has %d documents that differ from the %d it wrote", len(round), kill, confirmed[c], c, len(got), len(want[c]))
			}
			maps.Copy(all, got)
		}
		compare(t, s, all, randomVector(rand.New(rand.NewPCG(8, 8))), 1000, map[string]string{"client": "0"})
		must(t, s.index.Check())
		must(t, s.Close())
		t.Logf("round %d, kill %q: %v writes confirmed, %d more there", len(round), kill, confirmed, underWay)
	}
}

// Another process on the directory gets an error and changes nothing.
func TestSecondProcess(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir, hnsw.Cosine)
	d := randomDoc(rand.New(rand.NewPCG(9, 9)), 1)
	must(t, s.Put(d))
	must(t, os.WriteFile(s.path("save.tmp"), nil, 0o600)) // as a save under way has
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "STORE_DIR="+dir)
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "open already") {
		t.Errorf("the second process: %v, %s", err, out)
	}
	if _, err := os.Stat(s.path("save.tmp")); err != nil {
		t.Error(err)
	}
	must(t, s.Close())
	compare(t, open(t, dir, hnsw.Cosine), map[string]Doc{d.ID: d}, d.Vector, 1, nil)
}

// files makes a store of 30 documents with save and a log of 10 of them, and
// returns the documents and the last one put.
func files(t *testing.T) (dir string, want map[string]Doc, last Doc) {
	fewer(t, 20)
	dir, want = t.TempDir(), map[string]Doc{}
	s := open(t, dir, hnsw.Cosine)
	r := rand.New(rand.NewPCG(10, 10))
	for i := range 30 {
		last = randomDoc(r, 1)
		last.ID = fmt.Sprint(i)
		must(t, s.Put(last))
		want[last.ID] = last
	}
	s.wmu.Lock()
	for s.saving {
		s.saved.Wait()
	}
	s.wmu.Unlock()
	copied := t.TempDir()
	must(t, os.CopyFS(copied, os.DirFS(dir)))
	return copied, want, last
}

// abandon leaves the files of a store as a kill would.
func abandon(s *Store) error {
	s.err = errClosed
	return errors.Join(s.log.Close(), s.lock.Close())
}

// A changed byte anywhere in save or a log, and a file that is cut, missing or
// of a later version, is an error that names the file and says what to do. Only
// a last record that ends early is a write that a kill cut short.
func TestDamage(t *testing.T) {
	dir, want, last := files(t)
	refused := func(name, what string, says ...string) {
		t.Helper()
		s, err := Open(dir, dim, hnsw.Cosine)
		if err == nil {
			s.Close()
			t.Errorf("%s with %s was opened", name, what)
			return
		}
		for _, say := range append(says, name) {
			if !strings.Contains(err.Error(), say) {
				t.Errorf("%s with %s: %v, want an error with %q", name, what, err, say)
			}
		}
	}
	for _, name := range []string{"save", "log.2"} {
		path := filepath.Join(dir, name)
		whole, err := os.ReadFile(path)
		must(t, err)
		for i := 0; i < len(whole); i += 1 + len(whole)/200 {
			b := bytes.Clone(whole)
			b[i] ^= 1 << (i % 8)
			must(t, os.WriteFile(path, b, 0o600))
			refused(name, fmt.Sprint("byte ", i, " changed"), "restore the directory from a backup")
		}
		for _, n := range []int{0, 10, 60} {
			must(t, os.WriteFile(path, whole[:n], 0o600))
			refused(name, fmt.Sprint(n, " bytes"), "restore the directory from a backup")
		}
		must(t, os.WriteFile(path, whole[:len(whole)-1], 0o600))
		if name == "save" {
			refused(name, "one byte less", "restore the directory from a backup")
		}
		later, err := encode(head{version + 1, dim, hnsw.Cosine, 2})
		must(t, err)
		must(t, os.WriteFile(path, append(later, whole...), 0o600))
		refused(name, "a later version", "update vecindex")
		if name == "log.2" {
			must(t, os.Remove(path))
			refused(name, "no file", "missing")
			must(t, os.WriteFile(filepath.Join(dir, "log.3"), whole, 0o600))
			refused(name, "log.3 alone", "missing")
			must(t, os.WriteFile(path, whole[:len(whole)-1], 0o600))
			refused(name, "one byte less and a log after it", "restore the directory from a backup")
			must(t, os.Remove(filepath.Join(dir, "log.3")))
		}
		must(t, os.WriteFile(path, whole, 0o600))
	}
	path := filepath.Join(dir, "log.2")
	whole, err := os.ReadFile(path)
	must(t, err)
	b, err := encode(record{Docs: []Doc{last}})
	must(t, err)
	before := maps.Clone(want)
	delete(before, last.ID)
	for n := 0; n < len(b); n += 1 + n/16 {
		must(t, os.WriteFile(path, whole[:len(whole)-len(b)+n], 0o600))
		s := open(t, dir, hnsw.Cosine)
		if s.Len() != len(before) {
			t.Fatalf("with %d of %d bytes of the last record: %d documents, want %d", n, len(b), s.Len(), len(before))
		}
		// The log goes on where the write was cut off. This is a kill, too.
		must(t, s.Put(last))
		must(t, abandon(s))
		s = open(t, dir, hnsw.Cosine)
		compare(t, s, want, last.Vector, 5, nil)
		must(t, abandon(s))
	}
}

// Saves that fail, when the log is made or at the rename, lose no write. They
// are logged, tried again after as many writes as between two saves, and Close
// returns the error of the last if it failed.
func TestFailedSave(t *testing.T) {
	fewer(t, 20)
	var out bytes.Buffer
	old := slog.Default()
	defer slog.SetDefault(old)
	slog.SetDefault(slog.New(slog.NewTextHandler(&out, nil)))
	r := rand.New(rand.NewPCG(11, 11))
	for _, name := range []string{"log.2.tmp", "save"} {
		for _, mended := range []bool{false, true} {
			dir, want := t.TempDir(), map[string]Doc{}
			s := open(t, dir, hnsw.Cosine)
			put := func(n int) {
				for range n {
					d := randomDoc(r, 1000)
					must(t, s.Put(d))
					want[d.ID] = d
				}
				s.wmu.Lock()
				for s.saving {
					s.saved.Wait()
				}
				s.wmu.Unlock()
			}
			out.Reset()
			must(t, os.Mkdir(s.path(name), 0o700)) // no file can take its place
			must(t, os.WriteFile(s.path(name+"/x"), nil, 0o600))
			put(39)
			if n := strings.Count(out.String(), "a save failed"); n != 1 {
				t.Errorf("%s: %d failed saves in the log after 39 writes, want 1: %s", name, n, out.Bytes())
			}
			if mended {
				must(t, os.RemoveAll(s.path(name)))
			}
			put(1)
			if n := strings.Count(out.String(), "a save failed"); mended != (n == 1) {
				t.Errorf("%s, mended %v: %d failed saves in the log after 40 writes", name, mended, n)
			}
			if err := s.Close(); mended != (err == nil) {
				t.Errorf("%s, mended %v: Close returns %v", name, mended, err)
			}
			if !mended {
				must(t, os.RemoveAll(s.path(name)))
			}
			compare(t, open(t, dir, hnsw.Cosine), want, randomVector(r), 5, nil)
		}
	}
}

// A Put that the log does not take, as on a full disk, is an error and so is
// every write after it. Searches go on, and after opening the directory again
// all confirmed writes are there.
func TestFullDisk(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir, hnsw.Cosine)
	r := rand.New(rand.NewPCG(12, 12))
	want := map[string]Doc{}
	for range 5 {
		d := randomDoc(r, 1000)
		must(t, s.Put(d))
		want[d.ID] = d
	}
	log := s.log
	full, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)
	if runtime.GOOS != "linux" {
		full, err = os.Open(log.Name()) // which takes no writes either
	}
	must(t, err)
	defer full.Close()
	s.log = full
	d := randomDoc(r, 1)
	for range 2 {
		if err := s.Put(d); err == nil || !strings.Contains(err.Error(), "opened again") {
			t.Errorf("Put returns %v", err)
		}
		s.log = log // once a write has failed the store takes none
	}
	if err := s.Delete(d.ID); err == nil {
		t.Error("a Delete was taken")
	}
	compare(t, s, want, d.Vector, 5, nil)
	b, err := encode(record{Docs: []Doc{d}})
	must(t, err)
	_, err = log.Write(b[:len(b)/2]) // what fitted
	must(t, err)
	must(t, s.Close())
	compare(t, open(t, dir, hnsw.Cosine), want, d.Vector, 5, nil)
}

// A write needs one sync however many documents it has, and its bytes in the
// log and in save are in proportion to what it holds.
func TestSizes(t *testing.T) {
	var buf bytes.Buffer
	d := Doc{ID: "faq-000123", Text: strings.Repeat("a", 500), Fields: map[string]string{"customer": "c123", "lang": "en"}, Vector: make([]float32, 384)}
	r := rand.New(rand.NewPCG(13, 13))
	for i := range d.Vector {
		d.Vector[i] = float32(r.NormFloat64())
	}
	for _, n := range []int{1, 1000} {
		docs := make([]Doc, n)
		for i := range docs {
			docs[i] = d
		}
		b, err := encode(record{Docs: docs})
		must(t, err)
		t.Logf("%d documents: %d bytes each", n, len(b)/n)
		buf.Reset()
		buf.Write(b)
		var got record
		if _, err := decode(&buf, &got); err != nil || !reflect.DeepEqual(got.Docs, docs) {
			t.Errorf("%d documents do not come back: %v", n, err)
		}
	}
	if _, err := decode(&buf, &record{}); err != io.EOF {
		t.Errorf("%v, want io.EOF", err)
	}
}
