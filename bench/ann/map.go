//go:build unix

package ann

import (
	"encoding/binary"
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

// MapMatrix maps a matrix file read-only into memory for the life of the
// process, so a large set of rows sits in the page cache instead of the
// heap. Reading every row once, as CheckUnit does, maps its pages before
// any timing.
func MapMatrix[T Elem](path string) (Matrix[T], error) {
	f, err := os.Open(path)
	if err != nil {
		return Matrix[T]{}, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return Matrix[T]{}, err
	}
	if st.Size() < headerLen {
		return Matrix[T]{}, fmt.Errorf("%s: %d bytes, shorter than the header", path, st.Size())
	}
	b, err := syscall.Mmap(int(f.Fd()), 0, int(st.Size()), syscall.PROT_READ, syscall.MAP_SHARED)
	if err != nil {
		return Matrix[T]{}, fmt.Errorf("%s: mmap: %w", path, err)
	}
	if got, want := string(b[:8]), magic[T](); got != want {
		return Matrix[T]{}, fmt.Errorf("%s: magic %q, want %q", path, got, want)
	}
	rows, cols := binary.LittleEndian.Uint64(b[8:]), binary.LittleEndian.Uint64(b[16:])
	var z T
	if want := headerLen + int64(rows*cols)*int64(unsafe.Sizeof(z)); st.Size() != want {
		return Matrix[T]{}, fmt.Errorf("%s: %d bytes, want %d for %d×%d", path, st.Size(), want, rows, cols)
	}
	m := Matrix[T]{Rows: int(rows), Cols: int(cols)}
	if rows*cols > 0 {
		m.Data = unsafe.Slice((*T)(unsafe.Pointer(&b[headerLen])), rows*cols)
	}
	return m, nil
}
