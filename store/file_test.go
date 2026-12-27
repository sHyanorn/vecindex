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
	"slices"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/sHyanorn/vecindex/hnsw"
)

const clients = 4

// The test binary writes to a store itself when STORE_DIR is set, so that a
// test can kill a process that does.
func TestMain(m *testing.M) {
	if dir := os.Getenv("STORE_DIR"); dir != "" {
		if err := child(dir, os.Getenv("STORE_ROUND"), os.Getenv("STORE_KILL"), os.Getenv("STORE_BYTES") != ""); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	os.Exit(m.Run())
}

// errFull is what a write gets from a full disk.
func errFull(f *os.File) error {
	code := syscall.ENOSPC
	if runtime.GOOS == "windows" {
		code = 112 // ERROR_DISK_FULL
	}
	return &os.PathError{Op: "write", Path: f.Name(), Err: code}
}

// child makes the writes of a round, each client one after the other, and
// prints the client after each write that is confirmed. Every 30th write finds
// the disk full once nothing, half or all of it is in the log, and is made
// again. The process kills itself at the step kill.
func child(dir, round, kill string, inBytes bool) error {
	saveEvery = 50
	slog.SetLogLoggerLevel(slog.LevelError) // a write that the last kill cut short is no error
	step = func(at string) {
		if kill != "" && strings.HasPrefix(at, kill) {
			p, _ := os.FindProcess(os.Getpid())
			p.Kill()
			time.Sleep(time.Minute) // select {} would be a deadlock to the runtime if it is first
		}
	}
	n, part, write := 0, len(round), writeLog
	writeLog = func(f *os.File, b []byte, at int64) error {
		if n++; n%30 > 0 {
			return write(f, b, at)
		}
		part++
		f.WriteAt(b[:part%3*len(b)/2], at)
		return errFull(f)
	}
	s, err := openStore(dir, dim, hnsw.Cosine, inBytes)
	if err != nil {
		return err
	}
	errs := make(chan error)
	for c := range clients {
		w := newWriter(round, c)
		go func() {
			for range 1000 {
				put, deleted := w.next()
				var err error
				for range 5 {
					if err = errors.Join(s.Put(put...), s.Delete(deleted...)); !errors.Is(err, syscall.ENOSPC) {
						break
					}
				}
				if err != nil {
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

// next returns up to four documents of the client to put, every 20th time 300, or
// two to delete.
func (w *writer) next() (put []Doc, deleted []string) {
	from, n := w.r.IntN(60), 1+w.r.IntN(4)
	if w.r.IntN(20) == 0 {
		n = 300
	}
	for i := range n {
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

// Four clients put, replace and delete documents, up to 300 in one Put, in a
// process that is killed amid the writes, at each step of a save, first of the
// one that makes the store, and before a write that found the disk full is cut
// from the log. After each kill a client's documents are those after its last
// confirmed write or after the one that was under way, and the next process
// goes on from there.
func TestKill(t *testing.T) {
	t.Run("float32", func(t *testing.T) { t.Parallel(); killed(t, false) })
	t.Run("bytes", func(t *testing.T) { t.Parallel(); killed(t, true) })
}

func killed(t *testing.T, inBytes bool) {
	dir := t.TempDir()
	want := make([]map[string]Doc, clients)
	for c := range want {
		want[c] = map[string]Doc{}
	}
	round := ""
	for _, kill := range []string{"renames log", "has two logs", "writes save", "renames save", "removes", "", "renames log", "has two logs", "writes save", "", "renames save", "removes", "", "has two logs", "has two logs", "cuts", "cuts", "cuts", ""} {
		round += "+"
		cmd := exec.Command(os.Args[0])
		cmd.Env = append(os.Environ(), "STORE_DIR="+dir, "STORE_ROUND="+round, "STORE_KILL="+kill)
		if inBytes {
			cmd.Env = append(cmd.Env, "STORE_BYTES=1")
		}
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
		s := openAs(t, copied, hnsw.Cosine, inBytes)
		all, underWay := map[string]Doc{}, 0
		same := func(got, want map[string]Doc) bool {
			return maps.EqualFunc(got, want, func(a, b Doc) bool { b.Vector = kept(s, b.Vector); return reflect.DeepEqual(a, b) })
		}
		for c := range want {
			got := map[string]Doc{}
			for d := range s.All(map[string]string{"client": fmt.Sprint(c)}) {
				got[d.ID] = d
			}
			w := newWriter(round, c)
			for i := 0; i < confirmed[c] || i == confirmed[c] && !same(got, want[c]); i++ {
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
			if !same(got, want[c]) {
				t.Fatalf("round %d, kill %q: after %d confirmed writes client %d has %d documents that differ from the %d it wrote", len(round), kill, confirmed[c], c, len(got), len(want[c]))
			}
			maps.Copy(all, want[c])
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
	return errors.Join(s.log.Close(), s.lock.Close(), s.root.Close())
}

// A changed byte anywhere in save or a log, and a file that is cut, missing or
// of a later version, is an error that names the file and says what to do. Only
// a last record that ends early or in zeros is taken for a write that was cut
// short.
func TestDamage(t *testing.T) {
	dir, want, last := files(t)
	refused := func(name, what string, says ...string) error {
		t.Helper()
		s, err := Open(dir, dim, hnsw.Cosine)
		if err == nil {
			s.Close()
			t.Fatalf("%s with %s was opened", name, what)
		}
		for _, say := range append(says, name) {
			if !strings.Contains(err.Error(), say) {
				t.Errorf("%s with %s: %v, want an error with %q", name, what, err, say)
			}
		}
		return err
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
		later, err := encode(head{Version: versionBytes + 1, Dim: dim, Metric: hnsw.Cosine, Log: 2})
		must(t, err)
		must(t, os.WriteFile(path, append(later, whole...), 0o600))
		refused(name, "a later version", "update vecindex")
		must(t, os.Remove(path))
		refused(name, "no file", "is missing: restore the backup into an empty directory")
		if name == "log.2" {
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
	starts := []int{0} // of the head, the records and the end
	for at := 0; at < len(whole); {
		at += size(whole[at:])
		starts = append(starts, at)
	}
	// A bit changed in any record, also in the last one, is an error, and
	// cutting the log where it says keeps the writes before that byte.
	before := starts[len(starts)-2]
	for bit := starts[1] * 8; bit < len(whole)*8; bit++ {
		if i := bit / 8; i < before && bit%97 > 0 || i >= before+16 && i < len(whole)-1 && bit%8 != i%8 {
			continue
		}
		b := bytes.Clone(whole)
		b[bit/8] ^= 1 << (bit % 8)
		must(t, os.WriteFile(path, b, 0o600))
		err := refused("log.2", fmt.Sprint("bit ", bit, " changed"), "restore the directory from a backup, or cut the file at this byte")
		_, says, _ := strings.Cut(err.Error(), ", byte ")
		var at int
		fmt.Sscan(strings.TrimSuffix(strings.Fields(says)[0], ":"), &at)
		n := slices.Index(starts, at)
		if n < 1 || at > bit/8 || starts[n+1] <= bit/8 {
			t.Fatalf("%v, where bit %d of byte %d was changed", err, bit%8, bit/8)
		}
		if bit%8 == 0 {
			must(t, os.Truncate(path, int64(at)))
			s := open(t, dir, hnsw.Cosine)
			if s.Len() != 20+n-1 {
				t.Fatalf("cut at byte %d: %d documents, want %d", at, s.Len(), 20+n-1)
			}
			must(t, abandon(s))
		}
	}
	// A last record that ends early, or in zeros up to the end of the file, is
	// removed, and the log says from where on, how much and how many writes stay.
	var out bytes.Buffer
	old := slog.Default()
	defer slog.SetDefault(old)
	slog.SetDefault(slog.New(slog.NewTextHandler(&out, nil)))
	length := len(whole) - before
	for n := range length {
		if n > 20 && n < length-20 && n%17 > 0 {
			continue
		}
		for _, zeros := range []int{0, (length - n) / 2, length - n} {
			out.Reset()
			must(t, os.WriteFile(path, append(bytes.Clone(whole[:before+n]), make([]byte, zeros)...), 0o600))
			s := open(t, dir, hnsw.Cosine)
			if _, ok := s.Get(last.ID); ok || s.Len() != len(want)-1 {
				t.Fatalf("with %d of %d bytes of the last record and %d zeros: %d documents, want %d", n, length, zeros, s.Len(), len(want)-1)
			}
			says := fmt.Sprintf("byte=%d removed_bytes=%d writes_kept=%d\n", before, n+zeros, len(starts)-3)
			if said := strings.Contains(out.String(), says); said != (n+zeros > 0) {
				t.Errorf("with %d bytes and %d zeros the log says %q", n, zeros, out.Bytes())
			}
			// The log goes on where the write was cut off. This is a kill, too.
			must(t, s.Put(last))
			must(t, abandon(s))
			s = open(t, dir, hnsw.Cosine)
			compare(t, s, want, last.Vector, 5, nil)
			must(t, abandon(s))
		}
	}
}

// Of a log that ends early, Open also counts the deletions that it keeps.
func TestWritesKept(t *testing.T) {
	dir, d := t.TempDir(), randomDoc(rand.New(rand.NewPCG(11, 11)), 1)
	s := open(t, dir, hnsw.Cosine)
	must(t, s.Put(d))
	must(t, s.Delete(d.ID))
	must(t, s.Put(d))
	log, end := s.log.Name(), s.end.Len
	must(t, abandon(s))
	must(t, os.Truncate(log, end-1))
	var out bytes.Buffer
	defer slog.SetDefault(slog.Default())
	slog.SetDefault(slog.New(slog.NewTextHandler(&out, nil)))
	must(t, abandon(open(t, dir, hnsw.Cosine)))
	if !strings.Contains(out.String(), "writes_kept=2\n") {
		t.Errorf("a Put and a Delete before a Put that was cut: %s", out.Bytes())
	}
}

// A store that was never saved has a save all the same, so a lost log or save
// is an error in it too. A directory with nothing but lock is a new store.
func TestLostFile(t *testing.T) {
	for _, name := range []string{"log.1", "save"} {
		s := open(t, t.TempDir(), hnsw.Cosine)
		must(t, s.Put(randomDoc(rand.New(rand.NewPCG(14, 14)), 1)))
		must(t, abandon(s))
		must(t, os.Remove(s.path(name)))
		if _, err := Open(s.dir, dim, hnsw.Cosine); err == nil || !strings.Contains(err.Error(), s.path(name)+" is missing") {
			t.Errorf("without %s: %v", name, err)
		}
		os.Remove(s.path("log.1"))
		os.Remove(s.path("save"))
		if s := open(t, s.dir, hnsw.Cosine); s.Len() != 0 {
			t.Errorf("a new store has %d documents", s.Len())
		}
	}
}

// Files of two moments of a store, or of stores that began as copies of one,
// are refused with an error that names two files and removes none, or
// they give the documents of one moment.
func TestMixedFiles(t *testing.T) {
	fewer(t, 4)
	type files map[string][]byte
	read := func(dir string) files {
		m := files{}
		entries, err := os.ReadDir(dir)
		must(t, err)
		for _, e := range entries {
			if name := e.Name(); name != "lock" {
				if m[name], err = os.ReadFile(filepath.Join(dir, name)); err != nil {
					t.Fatal(err)
				}
			}
		}
		return m
	}
	write := func(m files) string {
		dir := t.TempDir()
		for name, b := range m {
			must(t, os.WriteFile(filepath.Join(dir, name), b, 0o600))
		}
		return dir
	}
	// Every write puts a document with the next number, up to 9, and saves run
	// after 4 and 8. The second story goes on from the files that the first had
	// after 4 writes, in logs of the same lengths, and the third from those
	// that it had amid the save.
	var moments []files
	story := func(name, dir string, from int) (amid, after files) {
		defer func(old func(string)) { step = old }(step)
		s := open(t, dir, hnsw.Cosine)
		step = func(at string) {
			if at == "has two logs" || at == "removes the old log" {
				moments = append(moments, read(dir))
			}
			if at == "has two logs" && s.Len() == 4 {
				amid = read(dir)
			}
		}
		for i := from; i <= 9; i++ {
			must(t, s.Put(Doc{ID: fmt.Sprint(i), Text: name, Vector: randomVector(rand.New(rand.NewPCG(15, uint64(i))))}))
			s.wmu.Lock()
			for s.saving {
				s.saved.Wait()
			}
			s.wmu.Unlock()
			moments = append(moments, read(dir))
			if i == 4 {
				after = read(dir)
			}
		}
		must(t, abandon(s))
		return amid, after
	}
	amid, after := story("one", t.TempDir(), 1)
	story("two", write(after), 5)
	story("three", write(amid), 5)
	opened, refused := 0, 0
	mix := func(a, b files) {
		m := maps.Clone(b)
		maps.Copy(m, a)
		dir := write(m)
		s, err := Open(dir, dim, hnsw.Cosine)
		if err != nil {
			refused++
			if says := err.Error(); !strings.Contains(says, " is missing") && !(strings.Contains(says, " does not follow ") && strings.Count(says, dir) == 2) {
				t.Errorf("%v names no two files and none that is missing", err)
			}
			if left := read(dir); len(left) != len(m) {
				t.Errorf("%v, and of %d files %d are left", err, len(m), len(left))
			}
			return
		}
		opened++
		for i := 1; i <= s.Len(); i++ {
			d, ok := s.Get(fmt.Sprint(i))
			last, _ := s.Get(fmt.Sprint(s.Len()))
			if !ok || i > 4 && d.Text != last.Text {
				t.Fatalf("%v over %v: opened with %d documents, and number %d is %+v", slices.Sorted(maps.Keys(a)), slices.Sorted(maps.Keys(b)), s.Len(), i, d)
			}
		}
		must(t, abandon(s))
	}
	single := map[string]files{}
	for _, m := range moments {
		for name, b := range m {
			single[name+string(b)] = files{name: b}
		}
	}
	for _, b := range moments {
		for _, a := range moments {
			mix(a, b)
		}
		for _, a := range single {
			mix(a, b)
		}
	}
	t.Logf("%d moments: %d mixtures opened, %d refused", len(moments), opened, refused)
	if opened == 0 || refused == 0 {
		t.Error("precondition: both outcomes")
	}
}

// A copy of the directory made while the store writes and saves, a file after
// the other, has every write that was confirmed before it began, or Open
// refuses it, or a file was gone before its turn. Without that file a copy may
// open and lack writes.
func TestCopyWhileWriting(t *testing.T) {
	fewer(t, 10)
	defer func(old func(string)) { step = old }(step)
	step = func(at string) {
		if at == "renames save" { // or there would seldom be two logs
			time.Sleep(2 * time.Millisecond)
		}
	}
	const ids = 50
	s := open(t, t.TempDir(), hnsw.Cosine)
	defer s.Close() // before step changes back
	v := randomVector(rand.New(rand.NewPCG(17, 17)))
	text := func(n int) string { return fmt.Sprint(n, strings.Repeat(" long", 1000)) }
	var confirmed atomic.Int64
	writes, done := make(chan bool, 5), make(chan error, 1)
	go func() { // write n puts document n%ids with the text n
		var err error
		for range writes {
			n := int(confirmed.Load())
			if err = errors.Join(err, s.Put(Doc{ID: fmt.Sprint(n % ids), Text: text(n), Vector: v})); err == nil {
				confirmed.Add(1)
			}
		}
		done <- err
	}()
	r := rand.New(rand.NewPCG(18, 18))
	opened, refused, gone, lacking := 0, 0, 0, 0
	for range 60 {
		before := int(confirmed.Load())
		files, err := os.ReadDir(s.dir)
		must(t, err)
		r.Shuffle(len(files), func(i, j int) { files[i], files[j] = files[j], files[i] })
		dir, whole := t.TempDir(), true
		for _, f := range files {
			for range []int{0, 1, 2, 3, 4, 25}[r.IntN(6)] {
				writes <- true // up to 5 of them go on while the file is read
			}
			if r.IntN(2) == 0 {
				s.wmu.Lock()
				for s.saving {
					s.saved.Wait()
				}
				s.wmu.Unlock()
			}
			b, err := os.ReadFile(s.path(f.Name()))
			if err != nil {
				whole = false
				continue
			}
			must(t, os.WriteFile(filepath.Join(dir, f.Name()), b, 0o600))
		}
		c, err := Open(dir, dim, hnsw.Cosine)
		if err != nil {
			refused++
			continue
		}
		last := -1
		for d := range c.All(nil) {
			var n int
			fmt.Sscan(d.Text, &n)
			last = max(last, n)
		}
		if whole {
			opened++
			if last+1 < before || c.Len() != min(last+1, ids) {
				t.Errorf("a copy begun after %d writes has %d, and %d documents", before, last+1, c.Len())
			}
			for n := max(0, last+1-ids); n <= last; n++ {
				if d, _ := c.Get(fmt.Sprint(n % ids)); d.Text != text(n) {
					t.Errorf("a copy with write %d lacks write %d", last, n)
				}
			}
		} else {
			gone++
			if last+1 < before {
				lacking++
			}
		}
		must(t, c.Close())
	}
	close(writes)
	must(t, <-done)
	t.Logf("%d writes: %d copies opened, %d refused, %d opened without a file that was gone, %d of them without confirmed writes", confirmed.Load(), opened, refused, gone, lacking)
	if opened == 0 || refused == 0 {
		t.Error("precondition: both outcomes")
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
			os.Rename(s.path(name), s.path("aside")) // save, there is no log.2.tmp
			mend := func() {
				must(t, os.RemoveAll(s.path(name)))
				os.Rename(s.path("aside"), s.path(name))
			}
			must(t, os.Mkdir(s.path(name), 0o700)) // no file can take its place
			must(t, os.WriteFile(s.path(name+"/x"), nil, 0o600))
			put(39)
			if n := strings.Count(out.String(), "a save failed"); n != 1 {
				t.Errorf("%s: %d failed saves in the log after 39 writes, want 1: %s", name, n, out.Bytes())
			}
			if mended {
				mend()
			}
			put(1)
			if n := strings.Count(out.String(), "a save failed"); mended != (n == 1) {
				t.Errorf("%s, mended %v: %d failed saves in the log after 40 writes", name, mended, n)
			}
			if err := s.Close(); mended != (err == nil) {
				t.Errorf("%s, mended %v: Close returns %v", name, mended, err)
			}
			if !mended {
				mend()
			}
			compare(t, open(t, dir, hnsw.Cosine), want, randomVector(r), 5, nil)
		}
	}
}

// A new log that can be neither used nor removed ends the writes: Open would
// refuse it if they went on in the log before it.
func TestLogThatStays(t *testing.T) {
	fewer(t, 3)
	s := open(t, t.TempDir(), hnsw.Cosine)
	must(t, os.MkdirAll(s.path("log.2/x"), 0o700))
	r, want := rand.New(rand.NewPCG(16, 16)), map[string]Doc{}
	for i := range 3 {
		d := randomDoc(r, 1)
		d.ID = fmt.Sprint(i)
		must(t, s.Put(d))
		want[d.ID] = d
	}
	if err := s.Put(Doc{ID: "3", Vector: randomVector(r)}); err == nil || !strings.Contains(err.Error(), "opened again") {
		t.Errorf("Put returns %v", err)
	}
	s.Close()
	must(t, os.RemoveAll(s.path("log.2")))
	compare(t, open(t, s.dir, hnsw.Cosine), want, randomVector(r), 5, nil)
}

// failWrites makes each write to a log fail with what fail returns once n of
// its bytes are written, for the time of a test or until the function returned
// is called.
func failWrites(t *testing.T, n func(b []byte) int, fail func(f *os.File) error) (mend func()) {
	old := writeLog
	mend = func() { writeLog = old }
	t.Cleanup(mend)
	writeLog = func(f *os.File, b []byte, at int64) error {
		f.WriteAt(b[:n(b)], at)
		return fail(f)
	}
	return mend
}

// A Put that finds the disk full, once nothing, a part or all of it is in the
// log, is an error that is ENOSPC and leaves nothing behind, also after a kill.
// The store goes on taking writes.
func TestFullDisk(t *testing.T) {
	fullDisk(t, false)
	fullDisk(t, true)
}

func fullDisk(t *testing.T, inBytes bool) {
	s := openAs(t, t.TempDir(), hnsw.Cosine, inBytes)
	r := rand.New(rand.NewPCG(12, 12))
	want := map[string]Doc{}
	asAfterKill := func() {
		t.Helper()
		dir := t.TempDir()
		must(t, os.CopyFS(dir, os.DirFS(s.dir)))
		killed := openAs(t, dir, hnsw.Cosine, inBytes)
		compare(t, killed, want, randomVector(r), 5, nil)
		must(t, killed.Close())
	}
	for i, n := range []func(b []byte) int{
		func(b []byte) int { return 0 },
		func(b []byte) int { return len(b) / 2 },
		func(b []byte) int { return len(b) },
	} {
		d := randomDoc(r, 1000)
		must(t, s.Put(d))
		want[d.ID] = d
		mend := failWrites(t, n, errFull)
		for _, err := range []error{s.Put(Doc{ID: "refused", Vector: d.Vector}), s.Delete(d.ID)} {
			if !errors.Is(err, syscall.ENOSPC) || errors.Is(err, os.ErrClosed) {
				t.Errorf("part %d: %v, want ENOSPC", i, err)
			}
			asAfterKill()
		}
		mend()
	}
	d := randomDoc(r, 1000)
	must(t, s.Put(d))
	want[d.ID] = d
	compare(t, s, want, d.Vector, 5, nil)
	asAfterKill()
}

// After an I/O error, or if a write that found the disk full cannot be cut
// from the log, that Put and every write after it are errors that are not
// ENOSPC. Searches go on, and after opening the directory again all confirmed
// writes are there.
func TestLogFails(t *testing.T) {
	r := rand.New(rand.NewPCG(12, 13))
	for name, fail := range map[string]func(f *os.File) error{
		"I/O error":          func(f *os.File) error { return &os.PathError{Op: "sync", Path: f.Name(), Err: syscall.EIO} },
		"no sync of the cut": func(f *os.File) error { f.Close(); return errFull(f) },
	} {
		s, want := open(t, t.TempDir(), hnsw.Cosine), map[string]Doc{}
		for range 5 {
			d := randomDoc(r, 1000)
			must(t, s.Put(d))
			want[d.ID] = d
		}
		refused := Doc{ID: "refused", Vector: randomVector(r)}
		mend := failWrites(t, func(b []byte) int { return len(b) / 2 }, fail)
		for range 2 {
			for _, err := range []error{s.Put(refused), s.Delete(refused.ID)} {
				if err == nil || !strings.Contains(err.Error(), "opened again") || errors.Is(err, syscall.ENOSPC) || !errors.As(err, new(*os.PathError)) {
					t.Errorf("%s: a write returns %v", name, err)
				}
			}
			mend() // once a write has failed the store takes none
		}
		compare(t, s, want, refused.Vector, 5, nil)
		s.Close() // the log may be closed already
		compare(t, open(t, s.dir, hnsw.Cosine), want, refused.Vector, 5, nil)
	}
}

// A store keeps to the directory that it opened when its path comes to name
// another one, because the directory was moved and a store put in its place, or
// because the path is relative and the process changed its own directory. Then
// neither a write that finds the disk full nor a save changes the other store.
func TestAnotherDirectory(t *testing.T) {
	r := rand.New(rand.NewPCG(19, 19))
	put := func(s *Store, want map[string]Doc, n int) {
		for range n {
			d := randomDoc(r, 1<<30)
			must(t, s.Put(d))
			want[d.ID] = d
		}
	}
	for _, how := range []string{"moved", "chdir"} {
		for _, what := range []string{"full disk", "save"} {
			t.Run(how+", "+what, func(t *testing.T) {
				here, there := t.TempDir(), t.TempDir()
				want, other := map[string]Doc{}, map[string]Doc{}
				s := open(t, filepath.Join(there, "data"), hnsw.Cosine)
				put(s, other, 50)
				must(t, abandon(s))
				t.Chdir(here)
				s = open(t, "data", hnsw.Cosine)
				put(s, want, 5)
				mine := filepath.Join(here, "data")
				if how == "chdir" {
					t.Chdir(there)
				} else {
					mine = filepath.Join(here, "moved")
					err := os.Rename("data", mine)
					if (err == nil) == (runtime.GOOS == "windows") {
						t.Fatalf("the directory of an open store was moved: %v", err)
					}
					if err != nil {
						t.Skip("Windows moves no directory with open files")
					}
					must(t, os.CopyFS("data", os.DirFS(filepath.Join(there, "data"))))
				}
				if what == "save" {
					fewer(t, 20)
				} else {
					mend := failWrites(t, func(b []byte) int { return len(b) / 2 }, errFull)
					if err := s.Put(randomDoc(r, 1)); !errors.Is(err, syscall.ENOSPC) {
						t.Errorf("Put returns %v, want ENOSPC", err)
					}
					mend()
				}
				put(s, want, 30)
				must(t, s.Close())
				compare(t, open(t, "data", hnsw.Cosine), other, randomVector(r), 5, nil)
				compare(t, open(t, mine, hnsw.Cosine), want, randomVector(r), 5, nil)
			})
		}
	}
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

// Where a write gives the index more slots and a save is due, the save begins with the
// next write. A kill between the two loses nothing.
func TestSaveWaitsForMoreSlots(t *testing.T) {
	fewer(t, 27) // the third save is due with document 81, which slots 64 and a quarter more do not hold
	dir := t.TempDir()
	s := open(t, dir, hnsw.Cosine)
	r := rand.New(rand.NewPCG(1, 5))
	want, both, left := map[string]Doc{}, 0, false
	for i := range 400 {
		s.wmu.Lock()
		for s.saving {
			s.saved.Wait()
		}
		slots, log, due := s.index.Cap(), s.head.Log, s.logged+1 >= max(saveEvery, s.Len()/10)
		s.wmu.Unlock()
		d := randomDoc(r, 1)
		d.ID = fmt.Sprint(i)
		want[d.ID] = d
		must(t, s.Put(d))
		grew, saved := s.index.Cap() > slots, s.head.Log > log
		if saved != (due && !grew) || left && !saved {
			t.Fatalf("Put %d: more slots %v, a save due %v, and one began: %v", i, grew, due, saved)
		}
		if left = due && grew; left {
			both++
			copied := t.TempDir()
			must(t, os.CopyFS(copied, os.DirFS(dir)))
			c := open(t, copied, hnsw.Cosine)
			for id, d := range want {
				if got, ok := c.Get(id); !ok || !reflect.DeepEqual(got, d) {
					t.Errorf("after a kill behind Put %d document %s is %v, want %v", i, id, got, d)
				}
			}
		}
	}
	if both == 0 {
		t.Error("precondition: more slots and a save were never due at once")
	}
}
