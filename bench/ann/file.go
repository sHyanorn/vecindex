// Package ann is the ANN benchmark of docs/BENCHMARKS.md: matrix files,
// synthetic data, exact ground truth, recall, the timed search pass and
// the tables and curves made from its records.
package ann

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"unsafe"
)

// A matrix file holds an 8-byte magic naming the element type, the row and
// column counts as uint64, then the elements row by row, all little-endian.
// The 24-byte header keeps every element aligned, so numpy reads a file
// with fromfile(..., offset=24).
const headerLen = 24

// Elem is an element type a matrix file can hold.
type Elem interface{ float32 | int32 | float64 }

// Matrix is a row-major matrix.
type Matrix[T Elem] struct {
	Rows, Cols int
	Data       []T
}

// Row returns row i.
func (m Matrix[T]) Row(i int) []T { return m.Data[i*m.Cols : (i+1)*m.Cols] }

func magic[T Elem]() string {
	var z T
	switch any(z).(type) {
	case float32:
		return "annf32\n\x00"
	case int32:
		return "anni32\n\x00"
	default:
		return "annf64\n\x00"
	}
}

// bytesOf views the elements as bytes; amd64 and arm64 are little-endian,
// as the format is.
func bytesOf[T Elem](d []T) []byte {
	if len(d) == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(&d[0])), len(d)*int(unsafe.Sizeof(d[0])))
}

// WriteMatrix writes m to path.
func WriteMatrix[T Elem](path string, m Matrix[T]) error {
	if len(m.Data) != m.Rows*m.Cols {
		return fmt.Errorf("matrix %d×%d holds %d values", m.Rows, m.Cols, len(m.Data))
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := bufio.NewWriterSize(f, 1<<20)
	h := []byte(magic[T]())
	h = binary.LittleEndian.AppendUint64(h, uint64(m.Rows))
	h = binary.LittleEndian.AppendUint64(h, uint64(m.Cols))
	w.Write(h)
	w.Write(bytesOf(m.Data))
	if err := w.Flush(); err != nil {
		f.Close()
		return fmt.Errorf("write %s: %w", path, err)
	}
	return f.Close()
}

// ReadMatrix reads a matrix file of element type T.
func ReadMatrix[T Elem](path string) (Matrix[T], error) {
	f, err := os.Open(path)
	if err != nil {
		return Matrix[T]{}, err
	}
	defer f.Close()
	h := make([]byte, headerLen)
	if _, err := io.ReadFull(f, h); err != nil {
		return Matrix[T]{}, fmt.Errorf("%s: header: %w", path, err)
	}
	if got, want := string(h[:8]), magic[T](); got != want {
		return Matrix[T]{}, fmt.Errorf("%s: magic %q, want %q", path, got, want)
	}
	rows, cols := binary.LittleEndian.Uint64(h[8:]), binary.LittleEndian.Uint64(h[16:])
	st, err := f.Stat()
	if err != nil {
		return Matrix[T]{}, err
	}
	var z T
	if want := headerLen + int64(rows*cols)*int64(unsafe.Sizeof(z)); st.Size() != want {
		return Matrix[T]{}, fmt.Errorf("%s: %d bytes, want %d for %d×%d", path, st.Size(), want, rows, cols)
	}
	m := Matrix[T]{Rows: int(rows), Cols: int(cols), Data: make([]T, rows*cols)}
	if _, err := io.ReadFull(f, bytesOf(m.Data)); err != nil {
		return Matrix[T]{}, fmt.Errorf("%s: %w", path, err)
	}
	return m, nil
}
