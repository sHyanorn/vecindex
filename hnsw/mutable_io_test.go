package hnsw

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/sHyanorn/vecindex/vec"
)

// stream draws inserts of new labels, inserts of deleted labels (a fifth of
// the inserts), deletes (a third of the steps, all of them at maxLive live
// labels) and a Repair every 500 steps from one PCG stream, and applies
// each to every index it is given.
type stream struct {
	r          *rand.Rand
	rows       []float32 // a row per label
	dim        int
	maxLive    int
	live, dead []int32
	fresh      int32
	op         int
}

// run applies ops steps to ms. With queries, after each step it searches
// every index with the next query, by Search with odd labels skipped and by
// SearchFiltered over every third live label, and fails unless all return
// the hits of ms[0] to the bit.
func (s *stream) run(t testing.TB, ops int, ms []*Mutable, queries []float32) {
	t.Helper()
	for range ops {
		var desc string
		var err error
		switch {
		case s.op%500 == 499:
			desc = "Repair"
			for _, m := range ms {
				m.Repair()
			}
		case len(s.live) > 0 && (len(s.live) == s.maxLive || s.r.IntN(3) == 0):
			j := s.r.IntN(len(s.live))
			l := s.live[j]
			s.live = slices.Delete(s.live, j, j+1)
			s.dead = append(s.dead, l)
			desc = fmt.Sprintf("Delete(%d)", l)
			for _, m := range ms {
				err = errors.Join(err, m.Delete(l))
			}
		default:
			var l int32
			if len(s.dead) > 0 && s.r.IntN(5) == 0 {
				j := s.r.IntN(len(s.dead))
				l = s.dead[j]
				s.dead = slices.Delete(s.dead, j, j+1)
			} else {
				l, s.fresh = s.fresh, s.fresh+1
			}
			s.live = append(s.live, l)
			desc = fmt.Sprintf("Insert(%d)", l)
			for _, m := range ms {
				err = errors.Join(err, m.Insert(l, s.rows[int(l)*s.dim:(int(l)+1)*s.dim]))
			}
		}
		if err != nil {
			t.Fatalf("op %d: %s: %v", s.op, desc, err)
		}
		if queries != nil {
			q := queries[s.op%(len(queries)/s.dim)*s.dim:][:s.dim]
			var allowed []int32
			for j, l := range slices.Sorted(slices.Values(s.live)) {
				if j%3 == 0 {
					allowed = append(allowed, l)
				}
			}
			var hits, filtered []vec.Hit
			for k, m := range ms {
				byLists(m.x, func() { // the rings of indexes with the same lists can differ (D056)
					got, gotFiltered := must(m.Search(q, 10, 40, oddIDs)), must(m.SearchFiltered(q, 10, 40, allowed))
					if k == 0 {
						hits, filtered = got, gotFiltered
					}
					if !sameBits(got, hits) {
						t.Fatalf("op %d: %s: Search of index %d: %v, index 0: %v", s.op, desc, k, got, hits)
					}
					if !sameBits(gotFiltered, filtered) {
						t.Fatalf("op %d: %s: SearchFiltered of index %d: %v, index 0: %v", s.op, desc, k, gotFiltered, filtered)
					}
				})
			}
		}
		s.op++
	}
}

func saveMutable(t testing.TB, m *Mutable) []byte {
	t.Helper()
	var file bytes.Buffer
	n, err := m.WriteTo(&file)
	if err != nil {
		t.Fatal(err)
	}
	if n != int64(file.Len()) {
		t.Fatalf("WriteTo returned %d bytes, wrote %d", n, file.Len())
	}
	return file.Bytes()
}

// TestMutableSaveLoad saves an index after a stream of 6,100 inserts,
// deletes and repairs, at a repair share other than the default, and loads
// it on another number of workers. The loaded index equals the saved one
// in every slot, saves the same bytes, and gives the same results as the
// original over the next 1,000 steps of the stream, with two searches
// after each, and the same state at the end.
func TestMutableSaveLoad(t *testing.T) {
	const maxLive, dim, ops, more, nq = 400, 8, 6100, 1000, 50
	all := hashVectors(ops+more+nq, dim)
	s := &stream{r: rand.New(rand.NewPCG(7, 7)), rows: all[:(ops+more)*dim], dim: dim, maxLive: maxLive}
	queries := all[(ops+more)*dim:]
	m, err := NewMutable(dim, maxLive+maxLive/4, Config{M: 6, EfConstruction: 32, Seed: 1, Workers: 2})
	if err != nil {
		t.Fatal(err)
	}
	m.SetRepairShare(0.15)
	s.run(t, ops, []*Mutable{m}, nil)
	if m.Deleted() == 0 || len(m.free) == 0 {
		t.Fatalf("%d deleted and %d freed slots: the saved state does not hold every kind of slot", m.Deleted(), len(m.free))
	}
	saved := saveMutable(t, m)
	loaded, err := ReadMutable(bytes.NewReader(saved), 3)
	if err != nil {
		t.Fatal(err)
	}
	if err := sameState(m, loaded); err != nil || loaded.share != m.share {
		t.Fatalf("loaded index differs: %v; repair share %v, saved %v", err, loaded.share, m.share)
	}
	if again := saveMutable(t, loaded); !bytes.Equal(again, saved) {
		t.Fatal("the loaded index saves other bytes than the saved one")
	}
	s.run(t, more, []*Mutable{m, loaded}, queries)
	if err := sameState(m, loaded); err != nil {
		t.Fatalf("after %d more steps: %v", more, err)
	}
	if err := loaded.Check(); err != nil {
		t.Fatal(err)
	}
}

// manySlots returns an index of 100,000 slots of 16 values, 1,000 of them
// used.
func manySlots(t *testing.T) *Mutable {
	t.Helper()
	const capacity, dim = 100000, 16
	rows := hashVectors(1000, dim)
	m, err := NewMutable(dim, capacity, Config{M: 4, EfConstruction: 16, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	for i := range 1000 {
		if err := m.Insert(int32(i), rows[i*dim:(i+1)*dim]); err != nil {
			t.Fatal(err)
		}
	}
	return m
}

// WriteTo allocates its copy of the links and the slots' state and little
// else: at most the file less nine tenths of its rows for 100,000 slots.
func TestMutableWriteToMemory(t *testing.T) {
	m := manySlots(t)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	n, err := m.WriteTo(io.Discard)
	runtime.ReadMemStats(&after)
	if err != nil {
		t.Fatal(err)
	}
	if alloc, rows := after.TotalAlloc-before.TotalAlloc, 4*len(m.x.data); float64(alloc) > float64(n)-0.9*float64(rows) {
		t.Fatalf("WriteTo allocated %d bytes for a file of %d, of which %d are rows", alloc, n, rows)
	}
}

// writeFunc is a writer that is a function.
type writeFunc func([]byte) (int, error)

func (f writeFunc) Write(p []byte) (int, error) { return f(p) }

// Between the writes of a save the index takes inserts into new and freed
// slots, deletes, of copies too, which move rows, repairs, a Grow and a second
// save that is written amid more of them. Each file is that of a save made
// where its own began, to the byte.
func TestWriteToAmidWrites(t *testing.T) {
	for kind, metric := range []Metric{InnerProduct, Cosine, Cosine} {
		const most = 500
		dim := 128
		if kind == 2 {
			dim = 512 // in bytes, so that the rows take as many writes
		}
		r := rand.New(rand.NewPCG(3, uint64(metric)))
		rows := hashVectors(1000, dim)
		m, err := NewMutable(dim, most, Config{M: 4, EfConstruction: 16, Seed: 1, Metric: metric, Bytes: kind == 2})
		if err != nil {
			t.Fatal(err)
		}
		next, live := int32(0), []int32{}
		write := func(n int) {
			for range n {
				if r.IntN(most) < len(live) {
					k := r.IntN(len(live))
					if err := m.Delete(live[k]); err != nil {
						t.Fatal(err)
					}
					live[k] = live[len(live)-1]
					live = live[:len(live)-1]
					continue
				}
				row := slices.Clone(rows[r.IntN(1000)*dim:][:dim])
				if r.IntN(2) == 0 { // one of five rows, of any length by Cosine
					copy(row, rows[r.IntN(5)*dim:][:dim])
					if metric == Cosine {
						for i := range row {
							row[i] *= float32(1 + next%7)
						}
					}
				}
				if m.Len()+m.Deleted() == m.Cap() {
					if err := m.Grow(m.Cap() + 100); err != nil {
						t.Fatal(err)
					}
				}
				if err := m.Insert(next, row); err != nil {
					t.Fatal(err)
				}
				live = append(live, next)
				next++
			}
		}
		write(3 * most)
		kept := 0
		var save func(inner bool)
		save = func(inner bool) {
			want := saveMutable(t, m)
			var file bytes.Buffer
			parts := 0
			if _, err := m.WriteTo(writeFunc(func(p []byte) (int, error) {
				parts++
				write(30)
				for _, s := range m.saves {
					kept = max(kept, len(s.old))
				}
				switch {
				case parts == 6 && !inner:
					save(true)
				case parts == 10:
					m.Repair()
				case parts == 14:
					if err := m.Grow(m.Cap() + 100); err != nil {
						t.Fatal(err)
					}
				}
				return file.Write(p)
			})); err != nil {
				t.Fatal(err)
			}
			if parts < 18 {
				t.Fatalf("the save made %d writes, too few for the steps between them", parts)
			}
			if !bytes.Equal(file.Bytes(), want) {
				t.Errorf("metric %d, inner %v: the file differs from the one saved where the save began", metric, inner)
			}
		}
		for range 3 {
			save(false)
		}
		if kept < 20 || len(m.saves) != 0 {
			t.Errorf("a save had at most %d rows kept for it, and %d saves are left", kept, len(m.saves))
		}
		if err := m.Check(); err != nil {
			t.Fatal(err)
		}
	}
}

// tempFile returns a file that holds b after 16 MiB of zeros, at b.
func tempFile(t *testing.T, b []byte) *os.File {
	t.Helper()
	const before = 1 << 24
	f, err := os.Create(filepath.Join(t.TempDir(), "index"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	_, err = f.WriteAt(b, before)
	if _, serr := f.Seek(before, io.SeekStart); err != nil || serr != nil {
		t.Fatal(err, serr)
	}
	return f
}

// readAlloc returns ReadMutable's result on r and the bytes it allocated.
func readAlloc(r io.Reader) (*Mutable, uint64, error) {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	m, err := ReadMutable(r, 1)
	runtime.ReadMemStats(&after)
	return m, after.TotalAlloc - before.TotalAlloc, err
}

// ReadMutable allocates each array once when it reads a regular file: at
// most 1.3 times the index in all, but for the table that finds equal rows,
// where growing the arrays and a buffer per chunk took 4 times it. A pipe, whose length is not known, loads the same
// index.
func TestReadMutableMemory(t *testing.T) {
	saved := saveMutable(t, manySlots(t))
	m, alloc, err := readAlloc(tempFile(t, saved))
	if err != nil {
		t.Fatal(err)
	}
	alloc -= uint64(4 * (len(m.x.rows.first) + len(m.x.rows.next) + len(m.x.rows.hash)))
	if float64(alloc) > 1.3*float64(len(saved)) {
		t.Errorf("ReadMutable allocated %d bytes for an index of %d, %.2f times", alloc, len(saved), float64(alloc)/float64(len(saved)))
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	go func() {
		w.Write(saved)
		w.Close()
	}()
	piped, err := ReadMutable(r, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := sameState(m, piped); err != nil {
		t.Errorf("the index read from a pipe differs from the one read from the file: %v", err)
	}
}

// A file whose header claims more than it holds is an error that allocates
// in proportion to what follows the file's offset, also where the first
// arrays claimed fit in it: an array that does not fit in the rest of the
// file, the arrays before it taken off, grows as it is read.
func TestReadMutableLyingCounts(t *testing.T) {
	saved := saveMutable(t, manySlots(t))
	const arrays = len(mutableMagic) + 80   // where they start
	const lists = arrays + 4*100000*(1+8+1) // where links0 and upperOff end
	for _, c := range []struct {
		name  string
		size  int   // bytes of the file kept
		field int   // of the header
		v     int64 // its value
		limit float64
	}{
		{"2^26 slots in 1 KB", 1 << 10, 0, 1 << 26, 1 << 20},
		{"rows of 2^14 values in 1 KB", 1 << 10, 1, 1 << 14, 1 << 20},
		{"2^18 slots, whose links are fewer than the bytes before the index, in 1 KB", 1 << 10, 0, 1 << 18, 1 << 20},
		{"116,000 slots, whose links are fewer than the file's bytes, in 1 MiB", arrays + 1<<20 - 1, 0, 116000, 3 << 20},
		{"900,000 links above layer 0, fewer than layer 0 has, with none left", lists, 7, 900000, 1.5 * float64(lists)},
		{"2^26 slots", len(saved), 0, 1 << 26, 4 * float64(len(saved))},
		{"rows of 2^14 values", len(saved), 1, 1 << 14, 4 * float64(len(saved))},
	} {
		b := slices.Clone(saved[:c.size])
		binary.LittleEndian.PutUint64(b[len(mutableMagic)+8*c.field:], uint64(c.v))
		for name, r := range map[string]io.Reader{"file": tempFile(t, b), "reader": bytes.NewReader(b)} {
			_, alloc, err := readAlloc(r)
			if err == nil || !strings.Contains(err.Error(), "EOF") {
				t.Errorf("%s, %s: got %v, want an error with EOF", c.name, name, err)
			}
			if float64(alloc) > c.limit {
				t.Errorf("%s, %s: allocated %d bytes for a file of %d, want at most %.0f", c.name, name, alloc, len(b), c.limit)
			}
		}
	}
}

// A file cut anywhere in its arrays gives io.ErrUnexpectedEOF, also at the
// end of one of ReadMutable's 64 KiB reads, where io.ReadFull gives the
// io.EOF that a caller may take for a normal end.
func TestReadMutableCut(t *testing.T) {
	m, err := NewMutable(16, 4000, Config{M: 4, EfConstruction: 16})
	if err != nil {
		t.Fatal(err)
	}
	saved := saveMutable(t, m)
	for n := len(mutableMagic) + 80; n < len(saved)-4; n += 1 << 16 {
		if _, err := ReadMutable(bytes.NewReader(saved[:n]), 1); !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatalf("cut to %d bytes: got %v, want %v", n, err, io.ErrUnexpectedEOF)
		}
	}
}

// An empty index, saved and loaded, takes inserts as a new one does.
func TestMutableSaveLoadEmpty(t *testing.T) {
	rows := hashVectors(10, 4)
	var ms []*Mutable
	m, err := NewMutable(4, 10, Config{M: 4, EfConstruction: 16, Seed: 3})
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := ReadMutable(bytes.NewReader(saveMutable(t, m)), 1)
	if err != nil {
		t.Fatal(err)
	}
	ms = append(ms, m, loaded)
	for _, m := range ms {
		for i := range 10 {
			if err := m.Insert(int32(i), rows[i*4:(i+1)*4]); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := sameState(ms[0], ms[1]); err != nil {
		t.Fatal(err)
	}
}

const smallCap = 80

// smallSaved returns the file of an index of smallCap slots with live,
// deleted, freed and unused slots.
func smallSaved(t testing.TB) []byte {
	t.Helper()
	const dim = 4
	s := &stream{r: rand.New(rand.NewPCG(9, 9)), rows: hashVectors(600, dim), dim: dim, maxLive: 50}
	m, err := NewMutable(dim, smallCap, Config{M: 4, EfConstruction: 16, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	m.SetRepairShare(0.2)
	s.run(t, 520, []*Mutable{m}, nil)
	if m.Deleted() == 0 || len(m.free) == 0 || m.used() == m.Cap() {
		t.Fatalf("%d deleted, %d freed, %d of %d slots used", m.Deleted(), len(m.free), m.used(), m.Cap())
	}
	return saveMutable(t, m)
}

// withCRC returns b with its last four bytes set to the CRC-32 of the rest.
func withCRC(b []byte) []byte {
	b = slices.Clone(b)
	binary.LittleEndian.PutUint32(b[len(b)-4:], crc32.ChecksumIEEE(b[:len(b)-4]))
	return b
}

// TestReadMutableRejects loads the file cut at every length, extended, with
// each byte flipped in turn, with another magic or version, and with
// headers whose counts do not fit the file under a CRC-32 that does: each
// is an error, not a panic.
func TestReadMutableRejects(t *testing.T) {
	saved := smallSaved(t)
	if _, err := ReadMutable(bytes.NewReader(saved), 1); err != nil {
		t.Fatalf("the saved index: %v", err)
	}
	load := func(name string, b []byte, want string) {
		t.Helper()
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("%s: ReadMutable panicked: %v", name, r)
			}
		}()
		if _, err := ReadMutable(bytes.NewReader(b), 1); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: got %v, want an error with %q", name, err, want)
		}
	}
	for n := range len(saved) {
		load(fmt.Sprintf("cut to %d bytes", n), saved[:n], "hnsw: ")
	}
	load("trailing", append(slices.Clone(saved), 0), "trailing")
	for i := range saved {
		b := slices.Clone(saved)
		b[i] ^= 0xff
		load(fmt.Sprintf("byte %d flipped", i), b, "hnsw: ")
	}
	for _, magic := range []string{alignedMagic, "vecindex-mutable-4\n"} {
		load(magic, slices.Concat([]byte(magic), saved[len(mutableMagic):]), "magic")
	}
	// The header: n, dim, M, Mmax0, efConstruction, entry, top, len(upper),
	// used and the repair share.
	field := func(k int, v int64) []byte {
		b := slices.Clone(saved)
		binary.LittleEndian.PutUint64(b[len(mutableMagic)+8*k:], uint64(v))
		return withCRC(b)
	}
	// Slots whose rows hold more values than a 32-bit int counts are refused
	// before the file is read on; with a 64-bit int the file ends first.
	beyondInt := "EOF"
	if strconv.IntSize == 32 {
		beyondInt = "slots"
	}
	for name, c := range map[string]struct {
		b    []byte
		want string
	}{
		"one more slot":           {field(0, smallCap+1), "EOF"},
		"2^31-1 slots":            {field(0, 1<<31-1), beyondInt},
		"2^31 slots":              {field(0, 1<<31), "slots"},
		"rows of 2^40 values":     {field(1, 1<<40), beyondInt},
		"wrapping rows":           {field(1, 1<<62), "slots"},
		"len(upper) of 2^40":      {field(7, 1<<40), "out of range"},
		"len(upper) one more":     {field(7, int64(binary.LittleEndian.Uint64(saved[len(mutableMagic)+8*7:]))+1), "EOF"},
		"a slot more used":        {field(8, smallCap+1), "out of range"},
		"entry point outside":     {field(5, smallCap), "out of range"},
		"negative repair share":   {field(9, -1), "out of range"},
		"a mark that is no state": {withCRC(slices.Concat(saved[:len(saved)-5], []byte{3}, saved[len(saved)-4:])), "mark"},
	} {
		load(name, c.b, c.want)
	}
	// A reader's error is returned as the cause.
	errRead := errors.New("disk failure")
	if _, err := ReadMutable(io.MultiReader(bytes.NewReader(saved[:100]), iotest.ErrReader(errRead)), 1); !errors.Is(err, errRead) {
		t.Errorf("failing reader: got %v, want %v", err, errRead)
	}
}
