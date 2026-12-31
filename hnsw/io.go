package hnsw

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"io/fs"
	"iter"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"unsafe"
)

// fileMagic starts a saved index; the layout follows it in little-endian:
// n, dim, M, Mmax0, efConstruction, entry, top and len(upper) as int64,
// then the levels as bytes and links0, upperOff and upper as int32. The
// format is pinned since v0.1.0 and holds inner-product graphs only.
const fileMagic = "recserve-hnsw-1\n"

// alignedMagic starts an inner-product graph written by WriteAligned. The
// same eight int64 follow it and a ninth, the CRC-32 of the rows the graph
// was built over, then links0, upperOff and upper as int32 and the levels as
// bytes, all little-endian. The magic and the header take 88 bytes, so every
// int32 lies at an offset that is a multiple of 4.
const alignedMagic = "vecindex-hnsw-3\n"

// alignedMagic4 starts an L2 or Cosine graph written by WriteAligned:
// alignedMagic's layout with a tenth int64 after the CRC-32, the metric. The
// magic and the header take 96 bytes. Versions before it refuse the magic,
// so they never read such a graph as an inner-product one.
const alignedMagic4 = "vecindex-hnsw-4\n"

// alignedMagic5 starts an index of any metric over rows of one byte a value:
// alignedMagic4's layout with 0 for the CRC-32, the coded rows between the header
// and links0, as uint32 (bytes.go), and behind the levels the CRC-32 of every byte
// before it. Versions before it refuse the magic.
const alignedMagic5 = "vecindex-hnsw-5\n"

// alignedMagic2 starts a graph written by WriteAligned before v0.7.0: the
// same layout without the ninth int64. View reads it without checking the
// rows.
const alignedMagic2 = "vecindex-hnsw-2\n"

// mutableMagic starts a Mutable written by Mutable.WriteTo. The eight int64
// of fileMagic's header follow it, n the capacity, then the number of slots
// used and the repair share as float64 bits, all little-endian; then
// links0, upperOff and upper as int32, the levels as bytes, the rows as
// float32, the labels as int32 and a byte per slot: 0 live or unused, 1
// deleted, 2 freed; then the CRC-32 (IEEE) of every byte before it.
const mutableMagic = "vecindex-mutable-1\n"

// mutableMagic2 starts an L2 or Cosine Mutable: mutableMagic's layout with an
// int64 after the repair share, the metric.
const mutableMagic2 = "vecindex-mutable-2\n"

// mutableMagic3 starts a Mutable of any metric over rows of one byte a value:
// mutableMagic2's layout with the coded rows as uint32 (bytes.go) in place of the
// float32.
const mutableMagic3 = "vecindex-mutable-3\n"

const headerLen = 8 * 8

// rowsCRC returns the CRC-32 of data as little-endian float32 values.
func rowsCRC(data []float32) uint32 {
	if binary.NativeEndian.Uint16([]byte{1, 0}) == 1 {
		return crc32.ChecksumIEEE(unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(data))), 4*len(data)))
	}
	var c uint32
	b := make([]byte, 0, 1<<12)
	for _, v := range data {
		if b = binary.LittleEndian.AppendUint32(b, math.Float32bits(v)); len(b) == cap(b) {
			c, b = crc32.Update(c, crc32.IEEETable, b), b[:0]
		}
	}
	return crc32.Update(c, crc32.IEEETable, b)
}

// WriteTo writes the graph, without the vectors. Its format, pinned since
// v0.1.0, has no room for the metric: for an L2 or Cosine index it writes
// nothing and returns an error; WriteAligned saves one. So it does for an index
// with Config.Bytes, whose rows no one else has.
func (x *Index) WriteTo(w io.Writer) (int64, error) {
	if x.bytes {
		return 0, errors.New("hnsw: WriteTo has no room for rows of one byte a value; save the index with WriteAligned")
	}
	if x.metric != InnerProduct {
		return 0, errors.New("hnsw: WriteTo saves inner-product graphs only; save an L2 or Cosine graph with WriteAligned")
	}
	return x.write(w, fileMagic, nil, []any{x.levels, x.links0, x.upperOff, x.upper})
}

// WriteAligned writes the graph, without the vectors, in the layout that
// View reads in place, with a checksum of the rows it was built over: as
// vecindex-hnsw-3 for an inner-product graph, as vecindex-hnsw-4 with the
// metric for an L2 or Cosine graph. With Config.Bytes it writes the rows too, in
// one byte a value, and a checksum of the whole file, as vecindex-hnsw-5.
func (x *Index) WriteAligned(w io.Writer) (int64, error) {
	body := []any{x.links0, x.upperOff, x.upper, x.levels}
	if x.bytes {
		return x.writeSummed(w, alignedMagic5, []int64{0, int64(x.metric)}, append([]any{x.data}, body...))
	}
	if x.metric == InnerProduct {
		return x.write(w, alignedMagic, []int64{int64(rowsCRC(x.data))}, body)
	}
	return x.write(w, alignedMagic4, []int64{int64(rowsCRC(x.data)), int64(x.metric)}, body)
}

func (x *Index) write(w io.Writer, magic string, more []int64, body []any) (int64, error) {
	bw := bufio.NewWriter(w)
	cw := &countWriter{w: bw}
	head := append([]int64{int64(x.n), int64(x.dim), int64(x.m), int64(x.m0), int64(x.efc), int64(x.entry), int64(x.top), int64(len(x.upper))}, more...)
	if _, err := io.WriteString(cw, magic); err != nil {
		return cw.n, err
	}
	buf := make([]byte, 0, 8*chunk)
	for _, v := range append([]any{head}, body...) {
		var err error
		switch v := v.(type) {
		case []int64:
			err = writeLE(cw, buf, v)
		case []int32:
			err = writeLE(cw, buf, v)
		case []float32:
			err = writeLE(cw, buf, v)
		case []uint8:
			_, err = cw.Write(v)
		case iter.Seq[[]float32]:
			for part := range v {
				if err = writeLE(cw, buf, part); err != nil {
					break
				}
			}
		}
		if err != nil {
			return cw.n, err
		}
	}
	return cw.n, bw.Flush()
}

// writeSummed is write with the CRC-32 of all that it writes behind it.
func (x *Index) writeSummed(w io.Writer, magic string, more []int64, body []any) (int64, error) {
	h := crc32.NewIEEE()
	n, err := x.write(io.MultiWriter(w, h), magic, more, body)
	if err != nil {
		return n, err
	}
	k, err := w.Write(binary.LittleEndian.AppendUint32(nil, h.Sum32()))
	return n + int64(k), err
}

// chunk is the number of values writeLE encodes at a time.
const chunk = 1 << 12

// writeLE writes s in little-endian order, chunk values at a time through
// buf, where binary.Write would encode all of s into a new buffer first.
func writeLE[T int64 | int32 | float32](w io.Writer, buf []byte, s []T) error {
	for len(s) > 0 {
		k := min(len(s), chunk)
		b, err := binary.Append(buf[:0], binary.LittleEndian, s[:k])
		if err != nil {
			return err
		}
		if _, err := w.Write(b); err != nil {
			return err
		}
		s = s[k:]
	}
	return nil
}

// newIndex checks the header that follows a magic against data and dim and
// returns an index without its arrays.
func newIndex(head []int64, data []float32, dim int, bytes bool) (*Index, error) {
	n, d, m, m0, efc, entry, top := head[0], head[1], head[2], head[3], head[4], head[5], head[6]
	x := &Index{dim: dim, data: data, bytes: bytes}
	// The row count is compared with the data's, not multiplied by dim: a
	// product could wrap around to the data's length.
	switch w := x.width(); {
	case int64(dim) != d || dim <= 0 || len(data)%w != 0 || n != int64(len(data)/w):
		return nil, fmt.Errorf("hnsw: index of %d rows of %d values, data has %d values of rows of %d", n, d, len(data), dim)
	case !headerInRange(head):
		return nil, errors.New("hnsw: header values out of range")
	}
	x.n, x.m, x.m0, x.efc, x.entry, x.top = int(n), int(m), int(m0), int(efc), int32(entry), int(top)
	return x, nil
}

// headerInRange checks M, Mmax0, efConstruction, the top level and
// len(upper) in a header whose node count n is in range.
func headerInRange(head []int64) bool {
	n, m, m0, efc, top, nUpper := head[0], head[2], head[3], head[4], head[6], head[7]
	return m >= 2 && m <= 1<<10 && (m0 == m || m0 == 2*m) && efc >= 1 && top >= 0 && top <= maxLevel && nUpper >= 0 && nUpper <= n*maxLevel*(1+m)
}

// ready checks the graph and makes it searchable.
func (x *Index) ready() (*Index, error) {
	if err := x.check(); err != nil {
		return nil, err
	}
	x.seeCopies()
	x.pool.New = func() any { return x.newSearcher() }
	x.threadAll()
	return x, nil
}

// Read reads a graph written by WriteTo and attaches it to data, the rows
// it was built over, dim values each. The graph is checked before use.
func Read(r io.Reader, data []float32, dim int) (*Index, error) {
	br := bufio.NewReader(r)
	magic := make([]byte, len(fileMagic))
	if _, err := io.ReadFull(br, magic); err != nil {
		return nil, fmt.Errorf("hnsw: magic: %w", err)
	}
	if string(magic) != fileMagic {
		return nil, fmt.Errorf("hnsw: not a saved index: magic %q, want %q", magic, fileMagic)
	}
	head := make([]int64, 8)
	if err := binary.Read(br, binary.LittleEndian, head); err != nil {
		return nil, fmt.Errorf("hnsw: header: %w", err)
	}
	x, err := newIndex(head, data, dim, false)
	if err != nil {
		return nil, err
	}
	n, m0, nUpper := head[0], head[3], head[7]
	x.levels = make([]uint8, n)
	x.links0 = make([]int32, n*(1+m0))
	x.upperOff = make([]int32, n)
	x.upper = make([]int32, nUpper)
	for _, v := range []any{x.levels, x.links0, x.upperOff, x.upper} {
		if err := binary.Read(br, binary.LittleEndian, v); err != nil {
			return nil, fmt.Errorf("hnsw: body: %w", err)
		}
	}
	switch _, err := br.ReadByte(); {
	case err == nil:
		return nil, errors.New("hnsw: trailing data")
	case !errors.Is(err, io.EOF):
		return nil, fmt.Errorf("hnsw: after the graph: %w", err)
	}
	return x.ready()
}

// View returns the graph in buf, as WriteAligned wrote it, attached to data,
// the rows it was built over, dim values each, searched by the metric the
// file records: inner product for vecindex-hnsw-2 and -3, L2 or Cosine for
// vecindex-hnsw-4, whose header says which. It returns an error if the
// CRC-32 of data differs from the one WriteAligned recorded; a graph written
// before v0.7.0 has none and is viewed without this check. A vecindex-hnsw-5, which
// an index with Config.Bytes writes, holds its rows, and data is nil then. Its CRC-32 is
// of the whole file, so any changed byte is an error. The index uses
// buf and data in place, without copying, and for Cosine computes 4 bytes a
// row beside them: buf must start at an address that is a
// multiple of 4, as a mapped file does, and stay mapped and unchanged while
// the index is in use. A mapped file that is truncated meanwhile can crash
// the process with SIGBUS; replace a file by writing a new one and renaming
// it. The graph is checked before use: Check reads the levels, the offsets
// and every list.
func View(buf []byte, data []float32, dim int) (*Index, error) {
	if binary.NativeEndian.Uint16([]byte{1, 0}) != 1 {
		return nil, errors.New("hnsw: View needs a little-endian CPU")
	}
	if len(buf) < len(alignedMagic) {
		return nil, fmt.Errorf("hnsw: %d bytes hold no header", len(buf))
	}
	off := len(alignedMagic) + headerLen
	switch magic := string(buf[:len(alignedMagic)]); magic {
	case alignedMagic4, alignedMagic5:
		off += 16
	case alignedMagic:
		off += 8
	case alignedMagic2:
	default:
		return nil, fmt.Errorf("hnsw: not an aligned graph: magic %q, want %q", magic, alignedMagic)
	}
	if len(buf) < off {
		return nil, fmt.Errorf("hnsw: %d bytes hold no header", len(buf))
	}
	if uintptr(unsafe.Pointer(&buf[0]))%4 != 0 {
		return nil, errors.New("hnsw: buffer does not start at a multiple of 4")
	}
	head := make([]int64, (off-len(alignedMagic))/8)
	for i := range head {
		head[i] = int64(binary.LittleEndian.Uint64(buf[len(alignedMagic)+8*i:]))
	}
	bytes := string(buf[:len(alignedMagic)]) == alignedMagic5
	if bytes {
		if len(data) > 0 {
			return nil, errors.New("hnsw: the file holds its rows in one byte a value: View it with no data")
		}
		end := len(buf) - 4
		if end < off {
			return nil, fmt.Errorf("hnsw: %d bytes hold no header and checksum", len(buf))
		}
		if got, want := crc32.ChecksumIEEE(buf[:end]), binary.LittleEndian.Uint32(buf[end:]); got != want {
			return nil, fmt.Errorf("hnsw: file has CRC-32 %08x, its contents %08x", want, got)
		}
		buf = buf[:end]
		// As many as it says and can hold, or none, and then newIndex returns the error.
		w := (&Index{dim: dim, bytes: true}).width()
		if n := head[0]; dim > 0 && dim <= maxBytesDim && n > 0 && n <= int64((len(buf)-off)/(4*w)) {
			data, off = inPlace[float32](buf, off, int(n)*w)
		}
	}
	x, err := newIndex(head, data, dim, bytes)
	if err != nil {
		return nil, err
	}
	// newIndex bounds n by the data, M and Mmax0 by 2^11 and len(upper) by
	// n·31·2^10, so the size cannot wrap around in int64; once it equals
	// len(buf), every count fits in an int.
	n, n0, nUp := head[0], head[0]*(1+head[3]), head[7]
	if want := int64(off) + 4*(n0+n+nUp) + n; int64(len(buf)) != want {
		return nil, fmt.Errorf("hnsw: aligned graph of %d bytes, want %d", len(buf), want)
	}
	if len(head) > 9 {
		if x.metric, err = readMetric(head[9], bytes); err != nil {
			return nil, err
		}
	}
	if len(head) > 8 && !bytes {
		if got := int64(rowsCRC(data)); got != head[8] {
			return nil, fmt.Errorf("hnsw: data has CRC-32 %08x, the graph was built over rows with %08x", got, head[8])
		}
	}
	if bytes {
		err = x.checkBytes(x.n)
	} else {
		err = x.invert(x.n)
	}
	if err != nil {
		return nil, err
	}
	x.links0, off = inPlace[int32](buf, off, int(n0))
	x.upperOff, off = inPlace[int32](buf, off, int(n))
	x.upper, off = inPlace[int32](buf, off, int(nUp))
	x.levels = buf[off:]
	return x.ready()
}

// readMetric returns the metric of a vecindex-hnsw-4 or vecindex-mutable-2
// header, which only an L2 or Cosine index writes: an inner-product index
// writes the versions before them, so any other value is an error. A file of rows
// of one byte a value has each metric.
func readMetric(v int64, bytes bool) (Metric, error) {
	if v != int64(L2) && v != int64(Cosine) && !(bytes && v == int64(InnerProduct)) {
		return 0, fmt.Errorf("hnsw: metric %d in a file written for L2 (%d) and Cosine (%d) only", v, L2, Cosine)
	}
	return Metric(v), nil
}

// inPlace returns the n values at byte offset off of buf, in place, and the
// offset after them; the caller has checked that buf holds them. With n 0,
// off may be len(buf), where &buf[off] would panic.
func inPlace[T int32 | float32](buf []byte, off, n int) ([]T, int) {
	if n == 0 {
		return nil, off
	}
	return unsafe.Slice((*T)(unsafe.Pointer(&buf[off])), n), off + 4*n
}

type countWriter struct {
	w io.Writer
	n int64
}

func (c *countWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

// WriteTo writes the index, its rows and the state of every slot, with a
// CRC-32 of all of it, as vecindex-mutable-1 for an inner-product index,
// vecindex-mutable-2 with the metric for an L2 or Cosine index, and
// vecindex-mutable-3 with Config.Bytes; ReadMutable reads them back. It writes the index as it is when WriteTo is called, or
// after an insert it waits for. It holds the read lock, as Search does, while
// it copies the links and the slots' state, and writes them after releasing
// it, and the rows from the index itself, so searches run meanwhile, and
// inserts, deletes, the parts of a repair and a Grow wait only for that copy.
// A row overwritten before it is written is kept for the save. Of the nodes
// that a repair under way takes out it writes only those that others link to.
func (m *Mutable) WriteTo(w io.Writer) (int64, error) {
	m.lmu.RLock()
	m.mu.RLock()
	x := m.x
	// The levels and upper offsets never change in place: Grow replaces them.
	c := &Index{dim: x.dim, n: x.n, m: x.m, m0: x.m0, efc: x.efc,
		levels: x.levels, links0: slices.Clone(x.links0), upperOff: x.upperOff, upper: slices.Clone(x.upper), entry: x.entry, top: x.top}
	magic, more := mutableMagic, []int64{int64(m.used()), int64(math.Float64bits(m.share))}
	if x.bytes {
		magic, more = mutableMagic3, append(more, int64(x.metric))
	} else if x.metric != InnerProduct {
		magic, more = mutableMagic2, append(more, int64(x.metric))
	}
	label := slices.Clone(m.label)
	marks := make([]uint8, x.n)
	for i := range marks {
		switch {
		case m.freed[i]:
			marks[i] = 2
		case m.doomed(int32(i)):
			marks[i] = 3
		case m.deleted[i] != 0:
			marks[i] = 1
		}
	}
	s := &rowSave{x: x, old: map[int32][]float32{}}
	m.rmu.Lock()
	m.saves = append(m.saves, s)
	m.rmu.Unlock()
	m.mu.RUnlock()
	m.lmu.RUnlock()
	defer func() {
		m.rmu.Lock()
		m.saves = slices.DeleteFunc(m.saves, func(t *rowSave) bool { return t == s })
		m.rmu.Unlock()
	}()
	if slices.Contains(marks, 3) {
		c.leaveOut(marks)
	}
	return c.writeSummed(w, magic, more, []any{c.links0, c.upperOff, c.upper, c.levels, m.savedRows(s), label, marks})
}

// leaveOut makes free slots of the nodes marked 3, which a repair is taking out, and
// deleted nodes of those that another node still links to. A row that is inserted again
// can take the place of a deleted node (find). In one to which only such nodes link a
// search hardly finds it, and once the repair has emptied the lists it leads nowhere.
// Those above the top level are left out in any case, since the entry point of a file is
// on the highest level, and x's stays. No deleted node is a copy or has any (D036), so the
// first link of a node with copies stays the one to its copy.
func (x *Index) leaveOut(marks []uint8) {
	linked := make([]bool, x.n)
	for i := range int32(x.n) {
		for layer := 0; marks[i] != 3 && layer <= int(x.levels[i]); layer++ {
			l := x.list(i, layer)
			for _, j := range l[1 : 1+l[0]] {
				linked[j] = true
			}
		}
	}
	out := func(i int32) bool { return marks[i] == 3 && (!linked[i] || int(x.levels[i]) > x.top) }
	for i := range int32(x.n) {
		for layer := 0; layer <= int(x.levels[i]); layer++ {
			l := x.list(i, layer)
			l[0] = int32(len(slices.DeleteFunc(l[1:1+l[0]], func(j int32) bool { return out(i) || out(j) })))
		}
	}
	for i := range int32(x.n) {
		if out(i) {
			marks[i] = 2
		} else if marks[i] == 3 {
			marks[i] = 1
		}
	}
}

// rowSave is a WriteTo that has released the locks and not yet written all
// rows.
type rowSave struct {
	x    *Index              // whose rows it writes
	next int32               // the first row not yet written
	old  map[int32][]float32 // rows from next on as they were, where overwritten since
}

// savedRows yields the rows as they were when s began, a few at a time.
func (m *Mutable) savedRows(s *rowSave) iter.Seq[[]float32] {
	return func(yield func([]float32) bool) {
		x, w := s.x, s.x.width()
		step := 1 + chunk/w
		part := make([]float32, 0, step*w)
		for int(s.next) < x.n {
			end := int32(min(int(s.next)+step, x.n))
			m.rmu.Lock()
			part = append(part[:0], x.data[int(s.next)*w:int(end)*w]...)
			for i := s.next; i < end; i++ {
				if v, ok := s.old[i]; ok {
					copy(part[int(i-s.next)*w:], v)
					delete(s.old, i)
				}
			}
			s.next = end
			m.rmu.Unlock()
			if !yield(part) {
				return
			}
		}
	}
}

// setRow writes v into slot i, and first keeps the slot's old row for the
// saves that have yet to write it. The caller holds wmu.
func (m *Mutable) setRow(i int32, v []float32) {
	m.rmu.Lock()
	defer m.rmu.Unlock()
	for _, s := range m.saves {
		if _, kept := s.old[i]; !kept && s.x == m.x && i >= s.next {
			s.old[i] = slices.Clone(m.x.vec(i))
		}
	}
	copy(m.x.vec(i), v)
}

// ReadMutable reads an index written by Mutable.WriteTo, with the metric the
// file records: inner product for vecindex-mutable-1, L2 or Cosine for
// vecindex-mutable-2, whose header says which, and any for vecindex-mutable-3,
// which an index with Config.Bytes writes. InsertAll and
// repairs run on workers goroutines, as NewMutable's on cfg.Workers. It returns an error if
// the file is cut, extended or changed, by its CRC-32, or holds a NaN or
// infinite value in a row, and checks the index (Check) before it returns
// it. From an *os.File of a regular file or a *bytes.Reader, whose length is
// known, each array is allocated once; from any other reader, such as a
// bufio.Reader around the file, the arrays grow as they are read, which
// takes longer and more memory. Either way a header that claims more slots
// than the file holds fails at the file's end, having allocated in
// proportion to the file.
func ReadMutable(r io.Reader, workers int) (*Mutable, error) {
	left := bytesLeft(r)
	br := bufio.NewReader(r)
	h := crc32.NewIEEE()
	tr := io.TeeReader(br, h)
	magic := make([]byte, len(mutableMagic))
	if _, err := io.ReadFull(tr, magic); err != nil {
		return nil, fmt.Errorf("hnsw: magic: %w", err)
	}
	head := make([]int64, 10)
	switch string(magic) {
	case mutableMagic:
	case mutableMagic2, mutableMagic3:
		head = append(head, 0)
	default:
		return nil, fmt.Errorf("hnsw: not a saved mutable index: magic %q, want %q", magic, mutableMagic)
	}
	if err := binary.Read(tr, binary.LittleEndian, head); err != nil {
		return nil, fmt.Errorf("hnsw: header: %w", err)
	}
	var metric Metric
	bytes := string(magic) == mutableMagic3
	if len(head) > 10 {
		var err error
		if metric, err = readMetric(head[10], bytes); err != nil {
			return nil, err
		}
	}
	n, dim, mm, m0, efc, entry, top, nUpper, used := head[0], head[1], head[2], head[3], head[4], head[5], head[6], head[7], head[8]
	share := math.Float64frombits(uint64(head[9]))
	if err := checkSlots(dim, n); err != nil {
		return nil, err
	}
	if bytes && dim > maxBytesDim || !headerInRange(head) || m0 != 2*mm || efc < mm || entry < 0 || entry >= n || used < 0 || used > n || !(share >= 0) {
		return nil, errors.New("hnsw: header values out of range")
	}
	x := &Index{dim: int(dim), n: int(n), m: int(mm), m0: int(m0), efc: int(efc), entry: int32(entry), top: int(top), metric: metric, bytes: bytes}
	var label []int32
	var marks []uint8
	a := &arrayReader{r: tr, left: left, buf: make([]byte, 1<<16)}
	err := readN(a, n*(1+m0), &x.links0)
	for _, f := range []func() error{
		func() error { return readN(a, n, &x.upperOff) },
		func() error { return readN(a, nUpper, &x.upper) },
		func() error { return readN(a, n, &x.levels) },
		func() error { return readN(a, n*int64(x.width()), &x.data) },
		func() error { return readN(a, n, &label) },
		func() error { return readN(a, n, &marks) },
	} {
		if err == nil {
			err = f()
		}
	}
	if err == io.EOF { // where the file ends between two reads
		err = io.ErrUnexpectedEOF
	}
	if err != nil {
		return nil, fmt.Errorf("hnsw: body: %w", err)
	}
	sum := make([]byte, 4)
	if _, err := io.ReadFull(br, sum); err != nil {
		return nil, fmt.Errorf("hnsw: checksum: %w", err)
	}
	if got, want := h.Sum32(), binary.LittleEndian.Uint32(sum); got != want {
		return nil, fmt.Errorf("hnsw: file has CRC-32 %08x, its contents %08x", want, got)
	}
	switch _, err := br.ReadByte(); {
	case err == nil:
		return nil, errors.New("hnsw: trailing data")
	case !errors.Is(err, io.EOF):
		return nil, fmt.Errorf("hnsw: after the index: %w", err)
	}
	m := &Mutable{
		x:       x,
		label:   label,
		slot:    make(map[int32]int32),
		deleted: make([]int32, n),
		turn:    1,
		freed:   make([]bool, n),
		share:   share,
		workers: max(1, workers),
		s:       x.newSearcher(),
	}
	m.s.writer = true
	x.used.Store(used)
	for i, k := range marks {
		switch {
		case k == 1:
			m.deleted[i] = 1
			m.ndel.Add(1)
		case k == 2:
			m.freed[i] = true
			m.free = append(m.free, int32(i))
		case k != 0:
			return nil, fmt.Errorf("hnsw: slot %d has mark %d", i, k)
		case i < m.used():
			m.slot[label[i]] = int32(i)
		}
	}
	slices.Reverse(m.free)
	x.pool.New = func() any { return x.newSearcher() }
	x.vers = make([]atomic.Uint32, n)
	if x.bytes {
		err = x.checkBytes(m.used())
	} else if err = checkRows(x.data, x.dim); err == nil {
		err = x.invert(m.used())
	}
	if err != nil {
		return nil, err
	}
	err = m.check()
	if err != nil {
		// v0.9.0 may have changed a graph with chains of copies, or made a copy
		// its entry point: without the marks the graph is one of its own (D036).
		// What is wrong with it then is an error. A full list has a link in the
		// last slot: neither a node with copies nor a copy has one.
		for i := range int32(x.n) {
			if l := x.list(i, 0); int(l[0]) < x.m0 {
				l[x.m0] = max(0, l[x.m0])
			}
		}
		err = m.check()
	}
	if err != nil {
		return nil, err
	}
	x.seeCopies()
	var wg sync.WaitGroup
	wg.Go(m.makeTable) // which the first insert would have to wait for
	x.thread(m.s, nil, m.inGraph)
	wg.Wait()
	return m, nil
}

// arrayReader reads the arrays of a file whose header states their lengths.
type arrayReader struct {
	r    io.Reader
	left int64  // bytes known to be in the file from here on, 0 where not known
	buf  []byte // readN decodes through it
}

// readN reads n little-endian values into *s. An array that fits in a.left is
// allocated once; any other grows as the values arrive. So a count larger
// than the file holds costs memory in proportion to the file, not to the
// count.
func readN[T int32 | float32 | uint8](a *arrayReader, n int64, s *[]T) error {
	if n > math.MaxInt {
		return fmt.Errorf("%d values exceed int", n)
	}
	size := int(unsafe.Sizeof(T(0)))
	chunk := len(a.buf) / size
	v := make([]T, 0, min(int(n), chunk))
	if n <= a.left/int64(size) {
		v = make([]T, 0, n)
		a.left -= n * int64(size)
	}
	for len(v) < int(n) {
		if len(v) == cap(v) {
			v = append(make([]T, 0, min(int(n), 2*cap(v))), v...)
		}
		k := len(v)
		v = v[:min(int(n), k+chunk, cap(v))]
		b := a.buf[:size*(len(v)-k)]
		if _, err := io.ReadFull(a.r, b); err != nil {
			return err
		}
		if _, err := binary.Decode(b, binary.LittleEndian, v[k:]); err != nil {
			return err
		}
	}
	*s = v
	return nil
}

// bytesLeft returns the bytes r holds from its offset on, where r is a
// regular file or a bytes.Reader, and 0 for any other reader.
func bytesLeft(r io.Reader) int64 {
	switch r := r.(type) {
	case *os.File:
		fi, err := r.Stat()
		if err != nil || !fi.Mode().IsRegular() {
			return 0
		}
		off, err := r.Seek(0, io.SeekCurrent)
		if err != nil {
			return 0
		}
		return max(0, fi.Size()-off)
	case *bytes.Reader:
		return int64(r.Len())
	}
	return 0
}

// WriteFile replaces the file at path with what write writes, or makes it:
//
//	err := hnsw.WriteFile("index", m.WriteTo)
//
// At any moment, also after a kill or a power cut, path has the old file or the new
// one, and each is whole. write is given a new file beside the old one. Once that is
// on the disk it is renamed to path, and the directory is synced, but on Windows.
//
// The file has the permissions of the old one, from its first byte on, and without an
// old one those that os.Create gives. It belongs to who runs the program and not to the
// owner of the old one: what root saves with the permissions 0600 only root can read. A
// link at path is replaced, not the file that it leads to.
// After an error path is as it was, or has the new file if only the sync of the
// directory failed. A kill can leave the unfinished file, named path, ".tmp" and a
// number.
func WriteFile(path string, write func(io.Writer) (int64, error)) error {
	old, err := os.Stat(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	perm := fs.FileMode(0o666)
	if old != nil {
		perm = old.Mode().Perm()
	}
	f, err := os.OpenFile(fmt.Sprintf("%s.tmp%d", path, rand.Uint64()), os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) // of a failure
	_, err = write(f)
	if err == nil && old != nil {
		err = f.Chmod(perm) // the umask may have taken some away
	}
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if err := os.Rename(f.Name(), path); err != nil || runtime.GOOS == "windows" {
		return err
	}
	d, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
