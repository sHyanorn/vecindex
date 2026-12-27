package vec

import (
	"strconv"
	"syscall"
	"testing"
	"unsafe"
)

// beforeGuard returns n values that end where a page begins that nobody may
// read.
func beforeGuard[T any](t *testing.T, n int) []T {
	t.Helper()
	page := syscall.Getpagesize()
	size := n * int(unsafe.Sizeof(*new(T)))
	if size > page {
		t.Fatalf("%d bytes do not fit in a page", size)
	}
	m, err := syscall.Mmap(-1, 0, 2*page, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { syscall.Munmap(m) })
	if err := syscall.Mprotect(m[page:], syscall.PROT_NONE); err != nil {
		t.Fatal(err)
	}
	return unsafe.Slice((*T)(unsafe.Pointer(&m[page-size])), n)
}

// No kernel reads past its last value: one that does crashes here.
func TestKernelsStayInside(t *testing.T) {
	const n = 300
	p := pairs{beforeGuard[float32](t, n), beforeGuard[float32](t, n), beforeGuard[int8](t, n), beforeGuard[int16](t, n), beforeGuard[int8](t, n), beforeGuard[int8](t, n)}
	for i := range n {
		p.a[i], p.b[i], p.c[i], p.v[i], p.d[i], p.e[i] = float32(i), 1, int8(i), 1, int8(i%128), 1
	}
	for m := range n + 1 {
		last := pairs{p.a[n-m:], p.b[n-m:], p.c[n-m:], p.v[n-m:], p.d[n-m:], p.e[n-m:]}
		for _, k := range kernels(last) {
			if got, want := k.run(m, 0); got != want {
				t.Fatalf("%s, %d values: %x, want %x", k.name, m, got, want)
			}
		}
	}
}

// The row kernels ask for rows ahead of the one they compute, and read the
// ids for it. They must not read past the last id, whatever a row's size,
// nor write past the last sum.
func TestRowKernelsStayInside(t *testing.T) {
	rowsStayInside(t, rowImplementations(), func(x float32) float32 { return x })
	rowsStayInside(t, l2RowImplementations(), func(x float32) float32 { return (x - 1) * (x - 1) })
	rowsStayInside(t, byteRowImplementations(), func(x int32) int32 { return x })
}

// rowsStayInside takes a query of ones, and term is what a value of a row adds.
func rowsStayInside[T float32 | int8, S float32 | int32](t *testing.T, impls map[string]func(q, data []T, ids []int32, out []S), term func(x S) S) {
	const most = 40
	ids, out := beforeGuard[int32](t, most), beforeGuard[S](t, most)
	for _, n := range []int{1, 7, 8, 100, 768, 1536, 3000, 7000} { // up to all 40 rows ahead, and down to one
		q, data := make([]T, n), make([]T, 3*n)
		for i := range q {
			q[i], data[i], data[n+i], data[2*n+i] = 1, 1, 2, 3
		}
		for count := range most + 1 {
			ids, out := ids[most-count:], out[most-count:]
			for k := range ids {
				ids[k] = int32(k % 3)
			}
			for name, rows := range impls {
				clear(out)
				rows(q, data, ids, out)
				for k, s := range out {
					if want := S(n) * term(S(k%3+1)); s != want {
						t.Fatalf("%s, %d ids of rows of %d %T: sum %d is %v, want %v", name, count, n, q[0], k, s, want)
					}
				}
			}
		}
	}
}

// A row's offset needs more than 32 bits once the data passes 4 GB, and more
// than 31 from 2 GB on. The data is a mapping of 5 GB of which only the pages
// of a few rows are written, so it takes no memory. A kernel that cuts the
// offset reads another place, whose values are 0.
func TestRowsBeyond4GB(t *testing.T) {
	if strconv.IntSize == 32 {
		t.Skip("NOT TESTED HERE: rows beyond 4 GB, which a program of 32 bits cannot hold")
	}
	rowsBeyond4GB(t, rowImplementations(), func(x float32) float32 { return x })
	rowsBeyond4GB(t, l2RowImplementations(), func(x float32) float32 { return (x - 1) * (x - 1) })
	rowsBeyond4GB(t, byteRowImplementations(), func(x int32) int32 { return x })
}

func rowsBeyond4GB[T float32 | int8, S float32 | int32](t *testing.T, impls map[string]func(q, data []T, ids []int32, out []S), term func(x S) S) {
	const n = 200
	size := int64(5 << 30)
	m, err := syscall.Mmap(-1, 0, int(size), syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE|syscall.MAP_NORESERVE)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Munmap(m)
	q := make([]T, n)
	for i := range q {
		q[i] = 1
	}
	row := n * int64(unsafe.Sizeof(q[0]))
	data := unsafe.Slice((*T)(unsafe.Pointer(&m[0])), size/row*n)
	last := int32(size/row - 1)
	ids := []int32{1, last, int32(1<<31/row + 1), int32(1<<31/row - 1), int32(1<<32/row + 1), int32(1<<32/row - 1), last - 7} // out of order
	for k, id := range ids {
		for i := range n {
			data[int(id)*n+i] = T(k + 2)
		}
	}
	for name, rows := range impls {
		out := make([]S, len(ids))
		rows(q, data, ids, out)
		for k, got := range out {
			if want := n * term(S(k+2)); got != want {
				t.Errorf("%s, rows of %T: row %d, %.2f GB into the data: %v, want %v", name, q[0], ids[k], float64(ids[k])*float64(row)/(1<<30), got, want)
			}
		}
	}
}
