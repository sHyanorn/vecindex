package ann

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestMatrixRoundTrip(t *testing.T) {
	dir := t.TempDir()
	f := Matrix[float32]{Rows: 2, Cols: 3, Data: []float32{1, -2, 3.5, 0, 1e-30, -0}}
	i := Matrix[int32]{Rows: 3, Cols: 1, Data: []int32{-1, 0, 1 << 30}}
	d := Matrix[float64]{Rows: 1, Cols: 2, Data: []float64{0.1, -1e300}}
	for name, write := range map[string]func(string) error{
		"f": func(p string) error { return WriteMatrix(p, f) },
		"i": func(p string) error { return WriteMatrix(p, i) },
		"d": func(p string) error { return WriteMatrix(p, d) },
	} {
		if err := write(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	gf, err := ReadMatrix[float32](filepath.Join(dir, "f"))
	if err != nil || gf.Rows != 2 || gf.Cols != 3 || !slices.Equal(gf.Data, f.Data) {
		t.Errorf("float32: %v %v", gf, err)
	}
	gi, err := ReadMatrix[int32](filepath.Join(dir, "i"))
	if err != nil || !slices.Equal(gi.Data, i.Data) {
		t.Errorf("int32: %v %v", gi, err)
	}
	gd, err := ReadMatrix[float64](filepath.Join(dir, "d"))
	if err != nil || !slices.Equal(gd.Data, d.Data) {
		t.Errorf("float64: %v %v", gd, err)
	}
	// The header: magic, rows, cols, little-endian, so numpy reads it at offset 24.
	b, _ := os.ReadFile(filepath.Join(dir, "i"))
	if want := "anni32\n\x00\x03\x00\x00\x00\x00\x00\x00\x00\x01\x00\x00\x00\x00\x00\x00\x00\xff\xff\xff\xff"; string(b[:28]) != want {
		t.Errorf("header and first element %q, want %q", b[:28], want)
	}
	if _, err := ReadMatrix[float32](filepath.Join(dir, "i")); err == nil || !strings.Contains(err.Error(), "magic") {
		t.Errorf("int32 file read as float32: %v", err)
	}
	os.WriteFile(filepath.Join(dir, "short"), b[:len(b)-1], 0o644)
	os.WriteFile(filepath.Join(dir, "long"), append(b, 0), 0o644)
	for _, name := range []string{"short", "long"} {
		if _, err := ReadMatrix[int32](filepath.Join(dir, name)); err == nil {
			t.Errorf("%s file read without error", name)
		}
		if _, err := MapMatrix[int32](filepath.Join(dir, name)); err == nil {
			t.Errorf("%s file mapped without error", name)
		}
	}
	mf, err := MapMatrix[float32](filepath.Join(dir, "f"))
	if err != nil || mf.Rows != 2 || mf.Cols != 3 || !slices.Equal(mf.Data, f.Data) {
		t.Errorf("mapped float32: %v %v", mf, err)
	}
}
