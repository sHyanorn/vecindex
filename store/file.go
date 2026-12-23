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
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/sHyanorn/vecindex/hnsw"
)

// The files of a directory, each written under another name first:
//
//	lock   empty, locked by the process that has the store open
//	save   the documents and the index as they were when log.N began
//	log.N  the writes since then, a record each
//
// While a save is made there are two logs. save and log.N begin with a head
// and go on with records. In save an empty one ends them, and the index
// follows in the format of hnsw.Mutable.WriteTo. A head or a record is the
// length of a gob in 8 bytes, the CRC-32 of the gob, that of these 12 bytes,
// and the gob.

const version = 1

type head struct {
	Version, Dim int
	Metric       hnsw.Metric
	Log          int // N
}

// record holds the documents of a Put with their vectors, or the IDs of a
// Delete. In save it holds documents without vectors, and their labels.
type record struct {
	Docs    []Doc
	Labels  []int32
	Deleted []string
}

var errDamaged = errors.New("the file is damaged or cut short: restore the directory from a backup")

func encode(v any) ([]byte, error) {
	buf := bytes.NewBuffer(make([]byte, 16))
	err := gob.NewEncoder(buf).Encode(v)
	b := buf.Bytes()
	binary.LittleEndian.PutUint64(b, uint64(len(b)-16))
	binary.LittleEndian.PutUint32(b[8:], crc32.ChecksumIEEE(b[16:]))
	binary.LittleEndian.PutUint32(b[12:], crc32.ChecksumIEEE(b[:12]))
	return b, err
}

// decode reads what encode wrote and returns its length. The error is io.EOF
// at the end of the file and io.ErrUnexpectedEOF if the file ends before v does.
func decode(r io.Reader, v any) (int, error) {
	h := make([]byte, 16)
	if _, err := io.ReadFull(r, h); err != nil {
		return 0, err
	}
	if crc32.ChecksumIEEE(h[:12]) != binary.LittleEndian.Uint32(h[12:]) {
		return 0, errDamaged
	}
	b := make([]byte, binary.LittleEndian.Uint64(h))
	if _, err := io.ReadFull(r, b); err != nil {
		return 0, io.ErrUnexpectedEOF
	}
	if crc32.ChecksumIEEE(b) != binary.LittleEndian.Uint32(h[8:]) {
		return 0, errDamaged
	}
	return 16 + len(b), gob.NewDecoder(bytes.NewReader(b)).Decode(v)
}

// read checks the head of save or a log and calls do with each record, until
// do returns false. It returns N and the length of what it read.
func (s *Store) read(f *os.File, do func(record) (more bool, err error)) (log int, at int64, err error) {
	r := bufio.NewReaderSize(f, 1<<16)
	var h head
	n, err := decode(r, &h)
	if err == io.EOF || err == io.ErrUnexpectedEOF { // create leaves no such file
		err = errDamaged
	} else if err == nil && h.Version > version {
		err = fmt.Errorf("the file has format %d, and this version of vecindex reads up to %d: update vecindex", h.Version, version)
	} else if err == nil && (h.Dim != s.dim || h.Metric != s.metric) {
		names := []string{"InnerProduct", "L2", "Cosine"}
		err = fmt.Errorf("the store has vectors of %d values by %s, and was opened for %d by %s", h.Dim, names[h.Metric], s.dim, names[s.metric])
	}
	for more := true; err == nil && more; {
		at += int64(n)
		var rec record
		if n, err = decode(r, &rec); err == nil {
			more, err = do(rec)
		}
	}
	return h.Log, at + int64(n), err
}

// load reads save and replays the logs after it.
func (s *Store) load() error {
	os.Remove(s.path("save.tmp")) // of a save that a kill cut short
	first := 1
	f, err := os.Open(s.path("save"))
	if errors.Is(err, os.ErrNotExist) {
		s.index, err = hnsw.NewMutable(s.dim, 64, hnsw.Config{M: links, EfConstruction: 200, Workers: runtime.GOMAXPROCS(0), Metric: s.metric})
	} else if err == nil {
		defer f.Close()
		var at int64
		first, at, err = s.read(f, func(r record) (bool, error) {
			for i, d := range r.Docs {
				s.next = r.Labels[i]
				s.link(&entry{d, s.next})
			}
			return len(r.Docs) > 0, nil
		})
		if err == nil {
			_, err = f.Seek(at, io.SeekStart)
		}
		if err == nil {
			if s.index, err = hnsw.ReadMutable(f, runtime.GOMAXPROCS(0)); err != nil {
				err = fmt.Errorf("%w: %w", errDamaged, err)
			}
		}
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			err = errDamaged
		}
		if err != nil {
			err = fmt.Errorf("%s: %w", f.Name(), err)
		}
	}
	if err != nil {
		return err
	}
	s.index.SetRepairShare(0) // swap repairs
	logs, err := s.logs(first)
	if err != nil {
		return err
	}
	if len(logs) == 0 && first == 1 {
		return s.newLog(1)
	}
	for i := range max(1, len(logs)) {
		if i == len(logs) || logs[i] != first+i {
			return fmt.Errorf("%s is missing: restore the directory from a backup", s.logPath(first+i))
		}
		if err := s.replay(logs[i], i == len(logs)-1); err != nil {
			return err
		}
	}
	return nil
}

// logs returns the numbers of the logs from first on and removes those before,
// whose writes are in save.
func (s *Store) logs(first int) (logs []int, err error) {
	files, err := os.ReadDir(s.dir)
	for _, f := range files {
		number, ok := strings.CutPrefix(f.Name(), "log.")
		if n, err := strconv.Atoi(number); ok && err == nil && n >= first {
			logs = append(logs, n)
		} else if ok && err == nil {
			os.Remove(s.logPath(n))
		}
	}
	slices.Sort(logs)
	return logs, err
}

func (s *Store) replay(n int, last bool) error {
	f, err := os.Open(s.logPath(n))
	if err != nil {
		return err
	}
	defer f.Close()
	_, at, err := s.read(f, func(r record) (bool, error) { return true, s.apply(r.Docs, r.Deleted) })
	switch {
	case last && err == io.ErrUnexpectedEOF: // the write that a kill cut short was not confirmed
		if err := os.Truncate(f.Name(), at); err != nil {
			return err
		}
	case err == io.ErrUnexpectedEOF:
		err = errDamaged
		fallthrough
	case err != io.EOF:
		return fmt.Errorf("%s, byte %d: %w", f.Name(), at, err)
	}
	if !last {
		return nil
	}
	return errors.Join(s.openLog(n), s.log.Sync())
}

func (s *Store) path(name string) string { return filepath.Join(s.dir, name) }
func (s *Store) logPath(n int) string    { return s.path("log." + strconv.Itoa(n)) }

// newLog makes log.N and sends the writes there.
func (s *Store) newLog(n int) error {
	err := s.create(s.logPath(n), func(f *os.File) error { return s.append(f, head{version, s.dim, s.metric, n}) })
	if err == nil {
		err = s.openLog(n)
	}
	if err != nil {
		os.Remove(s.logPath(n)) // the writes go on in the log before
	}
	return err
}

func (s *Store) openLog(n int) error {
	f, err := os.OpenFile(s.logPath(n), os.O_WRONLY|os.O_APPEND, 0)
	if err == nil {
		s.log.Close()
		s.log, s.n = f, n
	}
	return err
}

func (s *Store) append(f *os.File, v any) error {
	b, err := encode(v)
	if err == nil {
		_, err = f.Write(b)
	}
	return err
}

// create writes a file beside path and renames it once it is on the disk, so
// that a kill leaves all of it or what was there before.
func (s *Store) create(path string, write func(*os.File) error) error {
	f, err := os.OpenFile(path+".tmp", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) // of a failure: it could fill the disk
	if err := errors.Join(write(f), f.Sync(), f.Close()); err != nil {
		return err
	}
	step("renames " + filepath.Base(path))
	return errors.Join(os.Rename(f.Name(), path), syncDir(s.dir))
}

// step is called at each step of a save, for the test that kills the process there.
var step = func(string) {}

// save starts a new log and, in the background, writes the documents and the
// index as they are now. The caller holds wmu and waits while WriteTo copies
// the links. If a save fails, the logs keep the writes, and the next save is
// made as many writes later as after one that did not.
func (s *Store) save() {
	s.logged = 0
	first := s.n + 1
	if err := s.newLog(first); err != nil {
		s.endSave(err)
		return
	}
	step("has two logs")
	records := []any{head{version, s.dim, s.metric, first}}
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
		err := s.create(s.path("save"), func(f *os.File) error {
			_, err := s.index.WriteTo(writerFunc(func(b []byte) (int, error) {
				begin() // later writes do not change what WriteTo goes on to write
				for ; len(records) > 0; records = records[1:] {
					if err := s.append(f, records[0]); err != nil {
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
			s.logs(first)
		}
		s.wmu.Lock()
		s.endSave(err)
		s.wmu.Unlock()
	}()
	<-copied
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

// syncDir puts the names of dir's files on the disk. Windows has no such call.
func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err == nil && runtime.GOOS != "windows" {
		err = d.Sync()
	}
	d.Close()
	return err
}
