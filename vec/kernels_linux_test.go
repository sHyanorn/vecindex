package vec

import (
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
