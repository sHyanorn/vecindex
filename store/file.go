package store

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"io/fs"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/sHyanorn/vecindex/hnsw"
)

// The files of a directory, each written under another name first:
//
//	lock   empty, locked by the process that has the store open
//	save   the documents and the index as they were when log.N began
//	log.N  the writes since then, a record each
//
// While a save is made there are two logs, and after one that failed both stay.
// A new store has log.1 and a save of no documents, so a store without
// save or the log after it has lost it. The newest of several logs is named
// nowhere: Open does not notice if that is lost.
//
// save and log.N begin with the same head and go on with records. The head has
// the length and the CRC-32 of the whole log.N-1, and that began with those of
// the log before it. So files of different moments do not pass for a store. In
// save an empty record ends the others, and the index follows in the format of
// hnsw.Mutable.WriteTo.
//
// A head or a record is a gob and a byte 0xFF, and before them their length in
// 8 bytes, their CRC-32, and that of these 12 bytes. A power cut can leave
// zeros for the end of a write, and no whole one ends with a zero.

// The versions of the files. In a store of OpenBytes the index is in another form,
// which earlier versions of vecindex cannot read. The head has no field for that,
// since a new one would change the bytes of every head.
const (
	version      = 1
	versionBytes = 2
)

func (s *Store) version() int {
	if s.bytes {
		return versionBytes
	}
	return version
}

type head struct {
	Version, Dim int
	Metric       hnsw.Metric
	Log          int  // N
	After        span // of log.N-1
}

// span is the length of a log up to some record, and the CRC-32 of that part.
type span struct {
	Len int64
	CRC uint32
}

func (s span) add(b []byte) span {
	return span{s.Len + int64(len(b)), crc32.Update(s.CRC, crc32.IEEETable, b)}
}

// record holds the documents of a Put with their vectors, or the IDs of a
// Delete. In save it holds documents without vectors, and their labels.
type record struct {
	Docs    []Doc
	Labels  []int32
	Deleted []string
}

var errDamaged = errors.New("the file is damaged or cut short: restore the directory from a backup")

func errMissing(path string) error {
	return fmt.Errorf("%s is missing: restore the backup into an empty directory", path)
}

func encode(v any) ([]byte, error) {
	buf := bytes.NewBuffer(make([]byte, 16))
	err := gob.NewEncoder(buf).Encode(v)
	buf.WriteByte(0xFF) // no single changed bit makes it a zero
	b := buf.Bytes()
	binary.LittleEndian.PutUint64(b, uint64(len(b)-16))
	binary.LittleEndian.PutUint32(b[8:], crc32.ChecksumIEEE(b[16:]))
	binary.LittleEndian.PutUint32(b[12:], crc32.ChecksumIEEE(b[:12]))
	return b, err
}

// size returns the length of the head or record that b begins with, or 0 if
// the first 16 bytes are damaged or not all there.
func size(b []byte) int {
	if len(b) < 16 || crc32.ChecksumIEEE(b[:12]) != binary.LittleEndian.Uint32(b[12:]) {
		return 0
	}
	return 16 + int(binary.LittleEndian.Uint64(b))
}

// decode reads what encode wrote into v and returns the bytes. The error is
// io.EOF at the end of the file.
func decode(r io.Reader, v any) ([]byte, error) {
	b := make([]byte, 16)
	_, err := io.ReadFull(r, b)
	if err == io.EOF {
		return nil, err
	}
	n := size(b)
	if err != nil || n == 0 {
		return nil, errDamaged
	}
	b = append(b, make([]byte, n-16)...)
	if _, err := io.ReadFull(r, b[16:]); err != nil || crc32.ChecksumIEEE(b[16:]) != binary.LittleEndian.Uint32(b[8:]) {
		return nil, errDamaged
	}
	return b, gob.NewDecoder(bytes.NewReader(b[16:])).Decode(v)
}

// readHead reads the head of save or a log. It is an error if this store
// cannot read the file.
func (s *Store) readHead(r io.Reader) (h head, end span, err error) {
	b, err := decode(r, &h)
	if err == io.EOF {
		err = errDamaged
	} else if err == nil && h.Version > versionBytes {
		err = fmt.Errorf("the file has format %d, and this version of vecindex reads up to %d: update vecindex", h.Version, versionBytes)
	} else if err == nil && h.Version != s.version() {
		kind, by := "float32", "Open"
		if h.Version == versionBytes {
			kind, by = "one byte a value", "OpenBytes"
		}
		err = fmt.Errorf("the store has its vectors in %s: open it with %s", kind, by)
	} else if err == nil && (h.Dim != s.dim || h.Metric != s.metric) {
		names := []string{"InnerProduct", "L2", "Cosine"}
		err = fmt.Errorf("the store has vectors of %d values by %s, and was opened for %d by %s", h.Dim, names[h.Metric], s.dim, names[s.metric])
	}
	return h, span{}.add(b), err
}

// load reads save and replays the logs after it. The older logs go last: if
// the save is not theirs, they may be all that is left of some writes.
func (s *Store) load() error {
	s.root.Remove("save.tmp") // of a save that a kill cut short
	last := 0
	if err := s.logs(func(n int) { last = max(last, n) }); err != nil {
		return err
	}
	f, err := s.open("save", os.O_RDONLY)
	if errors.Is(err, os.ErrNotExist) {
		return s.begin(last)
	}
	if err != nil {
		return err
	}
	defer f.Close()
	if err := s.readSave(f); err != nil {
		return fmt.Errorf("%s: %w", f.Name(), err)
	}
	s.index.SetRepairShare(0.1) // earlier versions repaired the index themselves, and turned this off
	before, first := f.Name(), s.head.Log
	for s.head.Log < last {
		if err := s.replay(before, false); err != nil {
			return err
		}
		before, s.head = s.path(logName(s.head.Log)), s.nextHead()
	}
	if err := s.replay(before, true); err != nil {
		return err
	}
	s.removeLogs(first)
	return errors.Join(s.openLog(s.head.Log), s.log.Sync())
}

// begin makes the files of a new store: log.1, and then a save of no documents.
// A kill between the two leaves log.1 with nothing but its head.
func (s *Store) begin(last int) (err error) {
	if last > 0 {
		b, err := s.root.ReadFile(logName(1))
		if err != nil || last > 1 || size(b) == 0 || size(b) < len(b) {
			return errMissing(s.path("save"))
		}
	}
	s.index, err = hnsw.NewMutable(s.dim, 64, hnsw.Config{M: links, EfConstruction: 200, Workers: runtime.GOMAXPROCS(0), Metric: s.metric, Bytes: s.bytes})
	if err != nil {
		return err
	}
	s.wmu.Lock()
	defer s.wmu.Unlock()
	s.save()
	s.wait()
	return s.saveErr
}

func (s *Store) readSave(f *os.File) (err error) {
	r := bufio.NewReaderSize(f, 1<<16)
	var end span
	if s.head, end, err = s.readHead(r); err != nil {
		return err
	}
	for {
		var rec record
		b, err := decode(r, &rec)
		if err == io.EOF {
			err = errDamaged
		}
		if err != nil {
			return err
		}
		end = end.add(b)
		if len(rec.Docs) == 0 {
			break
		}
		for i, d := range rec.Docs {
			s.next = rec.Labels[i]
			s.link(&entry{d, s.next})
		}
	}
	if _, err := f.Seek(end.Len, io.SeekStart); err != nil {
		return err
	}
	if s.index, err = hnsw.ReadMutable(f, runtime.GOMAXPROCS(0)); err != nil {
		err = fmt.Errorf("%w: %w", errDamaged, err)
	}
	return err
}

// replay makes the writes of the log that s.head is the head of.
func (s *Store) replay(before string, last bool) error {
	f, err := s.open(logName(s.head.Log), os.O_RDWR) // cut may shorten it
	if errors.Is(err, os.ErrNotExist) {
		return errMissing(s.path(logName(s.head.Log)))
	}
	if err != nil {
		return err
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 1<<16)
	h, end, err := s.readHead(r)
	if err != nil {
		return fmt.Errorf("%s, byte 0: %w", f.Name(), err)
	}
	if h != s.head {
		return fmt.Errorf("%s does not follow %s: the files are of different moments: restore the backup into an empty directory", f.Name(), before)
	}
	kept := 0
	for s.end = end; ; {
		var rec record
		b, err := decode(r, &rec)
		if err == io.EOF {
			return nil
		}
		if err == errDamaged && last {
			return s.cut(f, kept)
		}
		if err == nil {
			err = s.apply(rec.Docs, rec.Deleted)
		}
		if err != nil {
			return fmt.Errorf("%s, byte %d: %w", f.Name(), s.end.Len, err)
		}
		s.end = s.end.add(b)
		kept += len(rec.Docs) + len(rec.Deleted)
	}
}

// cut removes what follows the last whole record of the last log if it ends
// early or in zeros, as a write does that a kill or a power cut stopped. For
// anything else it returns an error. Zeros that something else wrote over
// confirmed records up to the end of the file look the same.
func (s *Store) cut(f *os.File, kept int) error {
	at := s.end.Len
	b, err := io.ReadAll(io.NewSectionReader(f, at, math.MaxInt64-at))
	if err != nil {
		return err
	}
	switch n := size(b); {
	case len(b) < 16 || n > len(b): // it ends early
	case b[len(b)-1] == 0 && (n == len(b) || len(bytes.Trim(b[16:], "\x00")) == 0): // it ends in zeros
	default:
		return fmt.Errorf("%s, byte %d: %w, or cut the file at this byte, which keeps the writes before it and drops those after it", f.Name(), at, errDamaged)
	}
	if err := f.Truncate(at); err != nil {
		return err
	}
	slog.Warn("store: the log ended in an incomplete record or in zeros, and what followed this byte is removed", "log", f.Name(), "byte", at, "removed_bytes", len(b), "writes_kept", kept)
	return nil
}

// logs calls do with the number of each log.
func (s *Store) logs(do func(n int)) error {
	files, err := fs.ReadDir(s.root.FS(), ".")
	for _, f := range files {
		number, ok := strings.CutPrefix(f.Name(), "log.")
		if n, err := strconv.Atoi(number); ok && err == nil {
			do(n)
		}
	}
	return s.at(err)
}

// removeLogs removes the logs before first, whose writes are in save.
func (s *Store) removeLogs(first int) {
	s.logs(func(n int) {
		if n < first {
			s.root.Remove(logName(n))
		}
	})
}

func logName(n int) string { return "log." + strconv.Itoa(n) }

func (s *Store) path(name string) string { return filepath.Join(s.dir, name) }

// open opens a file of the directory.
func (s *Store) open(name string, flag int) (*os.File, error) {
	f, err := s.root.OpenFile(name, flag, 0o600)
	return f, s.at(err)
}

// at adds the directory to an error of root, which names only the file.
func (s *Store) at(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("in %s: %w", s.dir, err)
}

func (s *Store) nextHead() head {
	return head{s.version(), s.dim, s.metric, s.head.Log + 1, s.end}
}

// newLog makes the next log and sends the writes there.
func (s *Store) newLog() error {
	h := s.nextHead()
	b, err := encode(h)
	if err == nil {
		err = s.create(logName(h.Log), func(f *os.File) error { _, err := f.Write(b); return err })
	}
	if err == nil {
		err = s.openLog(h.Log)
	}
	if err == nil {
		s.head, s.end = h, span{}.add(b)
		return nil
	}
	// The writes go on in the log before, which a new one that stays would not follow.
	if left := errors.Join(s.at(s.root.Remove(logName(h.Log))), s.syncDir()); left != nil && !errors.Is(left, os.ErrNotExist) {
		s.fail(left)
	}
	return err
}

func (s *Store) openLog(n int) error {
	f, err := s.open(logName(n), os.O_WRONLY)
	if err == nil {
		s.log.Close()
		s.log = f
	}
	return err
}

// writeLog writes b to a log at the byte at, its end, and syncs it. Tests make
// it fail.
var writeLog = func(f *os.File, b []byte, at int64) error {
	if _, err := f.WriteAt(b, at); err != nil {
		return err
	}
	return f.Sync()
}

// full tells whether err says that the disk or a quota is full.
func full(err error) bool {
	codes := []syscall.Errno{syscall.ENOSPC, syscall.EDQUOT}
	if runtime.GOOS == "windows" { // ERROR_HANDLE_DISK_FULL, ERROR_DISK_FULL, ERROR_DISK_QUOTA_EXCEEDED
		codes = []syscall.Errno{39, 112, 1295}
	}
	return slices.ContainsFunc(codes, func(code syscall.Errno) bool { return errors.Is(err, code) })
}

// create writes a file under another name and renames it once it is on the
// disk, so that a kill leaves all of it or what was there before. hnsw.WriteFile does
// so by a path, which may come to name another directory (D052).
func (s *Store) create(name string, write func(*os.File) error) error {
	f, err := s.open(name+".tmp", os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
	if err != nil {
		return err
	}
	defer s.root.Remove(name + ".tmp") // of a failure: it could fill the disk
	if err := errors.Join(write(f), f.Sync(), f.Close()); err != nil {
		return err
	}
	step("renames " + name)
	return errors.Join(s.at(s.root.Rename(name+".tmp", name)), s.syncDir())
}

// step is called at each step of a save and before a failed write is cut from
// the log, for the test that kills the process there.
var step = func(string) {}

// save starts a new log and, in the background, writes the documents and the
// index as they are now. The caller holds wmu and waits while WriteTo copies
// the links. If a save fails, the logs keep the writes, and the next save is
// made as many writes later as after one that did not.
func (s *Store) save() {
	s.logged = 0
	if err := s.newLog(); err != nil {
		s.endSave(err)
		return
	}
	step("has two logs")
	first := s.head.Log
	records := []any{s.head}
	for labels := range slices.Chunk(s.lists[field{}], 1000) {
		r := record{Labels: slices.Clone(labels)}
		for _, label := range labels {
			r.Docs = append(r.Docs, s.labels[label].Doc)
		}
		records = append(records, r)
	}
	records = append(records, record{})
	copied := make(chan struct{})
	begin := sync.OnceFunc(func() { close(copied) })
	s.saving = true
	go func() {
		err := s.create("save", func(f *os.File) error {
			_, err := s.index.WriteTo(writerFunc(func(b []byte) (int, error) {
				begin() // later writes do not change what WriteTo goes on to write
				for ; len(records) > 0; records = records[1:] {
					r, err := encode(records[0])
					if err == nil {
						err = writeSave(f, r)
					}
					if err != nil {
						return 0, err
					}
					step("writes save")
				}
				return f.Write(b)
			}))
			return err
		})
		begin()
		if err == nil {
			step("removes the old log")
			s.removeLogs(first)
		}
		s.wmu.Lock()
		s.endSave(err)
		s.wmu.Unlock()
	}()
	<-copied
}

// writeSave writes a record to save. Tests make it fail.
var writeSave = func(f *os.File, b []byte) error {
	_, err := f.Write(b)
	return err
}

// wait returns once no save is under way. The caller holds wmu.
func (s *Store) wait() {
	for s.saving {
		s.saved.Wait()
	}
}

func (s *Store) endSave(err error) {
	if err != nil {
		slog.Error("store: a save failed, and the log keeps the writes", "dir", s.dir, "err", err)
	}
	s.saving, s.saveErr = false, err
	s.saved.Broadcast()
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(b []byte) (int, error) { return f(b) }

// syncDir puts the names of the files on the disk. Windows has no such call.
func (s *Store) syncDir() error {
	d, err := s.open(".", os.O_RDONLY)
	if err == nil && runtime.GOOS != "windows" {
		err = d.Sync()
	}
	d.Close()
	return err
}
