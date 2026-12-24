package vec

import (
	"math"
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
	p := pairs{beforeGuard[float32](t, n), beforeGuard[float32](t, n), beforeGuard[int8](t, n), beforeGuard[int16](t, n)}
	for i := range n {
		p.a[i], p.b[i], p.c[i], p.v[i] = float32(i), 1, int8(i), 1
	}
	for m := range n + 1 {
		last := pairs{p.a[n-m:], p.b[n-m:], p.c[n-m:], p.v[n-m:]}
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
	const most = 40
	ids, out := beforeGuard[int32](t, most), beforeGuard[float32](t, most)
	for _, n := range []int{1, 7, 8, 100, 768, 1536, 3000} { // up to all 40 rows ahead, and down to one
		q, data := make([]float32, n), make([]float32, 3*n)
		for i := range q {
			q[i], data[i], data[n+i], data[2*n+i] = 1, 1, 2, 3
		}
		for count := range most + 1 {
			ids, out := ids[most-count:], out[most-count:]
			for k := range ids {
				ids[k] = int32(k % 3)
			}
			for name, rows := range rowImplementations() {
				clear(out)
				rows(q, data, ids, out)
				for k, s := range out {
					if want := float32(n * (k%3 + 1)); s != want {
						t.Fatalf("%s, %d ids of rows of %d values: sum %d is %v, want %v", name, count, n, k, s, want)
					}
				}
			}
			for name, rows := range l2RowImplementations() {
				clear(out)
				rows(q, data, ids, out)
				for k, s := range out {
					if want := float32(n * (k % 3) * (k % 3)); s != want {
						t.Fatalf("%s by L2, %d ids of rows of %d values: sum %d is %v, want %v", name, count, n, k, s, want)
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
	const n = 200
	size := int64(5 << 30)
	if strconv.IntSize == 32 {
		t.Skip("NOT TESTED HERE: rows beyond 4 GB, which a program of 32 bits cannot hold")
	}
	m, err := syscall.Mmap(-1, 0, int(size), syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE|syscall.MAP_NORESERVE)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { syscall.Munmap(m) })
	data := unsafe.Slice((*float32)(unsafe.Pointer(&m[0])), size/4)
	const row = 4 * n
	last := int32(size/row - 1)
	ids := []int32{1, last, 1<<31/row + 1, 1<<31/row - 1, 1<<32/row + 1, 1<<32/row - 1, last - 7} // out of order
	q := make([]float32, n)
	for i := range q {
		q[i] = 1
	}
	for k, id := range ids {
		for i := range n {
			data[int(id)*n+i] = float32(k + 2)
		}
	}
	for l2, impls := range map[bool]map[string]rowsFunc{false: rowImplementations(), true: l2RowImplementations()} {
		for name, rows := range impls {
			out := make([]float32, len(ids))
			rows(q, data, ids, out)
			for k, got := range out {
				want := float32(n * (k + 2))
				if l2 {
					want = float32(n * (k + 1) * (k + 1))
				}
				if math.Float32bits(got) != math.Float32bits(want) {
					t.Errorf("%s, L2 %v: row %d, %.2f GB into the data: %v, want %v", name, l2, ids[k], float64(ids[k])*row/(1<<30), got, want)
				}
			}
		}
	}
}
