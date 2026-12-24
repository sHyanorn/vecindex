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
