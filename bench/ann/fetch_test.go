package ann

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestFetch(t *testing.T) {
	body := []byte("not an hdf5 file")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(body) }))
	defer srv.Close()
	dir := t.TempDir()
	d := Dataset{"x", srv.URL, int64(len(body))}
	want := sha256Hex(body)
	if got, err := Fetch(d, dir, ""); err != nil || got != want {
		t.Fatalf("first download: %s %v", got, err)
	}
	if _, err := Fetch(d, dir, want); err != nil {
		t.Errorf("present file: %v", err)
	}
	if _, err := Fetch(d, dir, sha256Hex([]byte("other"))); err == nil {
		t.Error("wrong SHA-256 accepted")
	}
	d.Size++
	os.Remove(filepath.Join(dir, "x.hdf5"))
	if _, err := Fetch(d, dir, want); err == nil {
		t.Error("short download accepted")
	}
	if _, err := os.Stat(filepath.Join(dir, "x.hdf5")); err == nil {
		t.Error("short download kept")
	}
}

func TestReadSums(t *testing.T) {
	sums, err := ReadSums(filepath.Join("..", "data.sha256"))
	if err != nil {
		t.Fatal(err)
	}
	if sums["yandex-200-cosine.hdf5"] != "6026207dfe23ef0730d227f8269744fbf24c4052989feecffaeb12ce22264af5" {
		t.Errorf("sums %v", sums)
	}
	for _, d := range Datasets {
		if d.Size <= 0 || d.URL == "" {
			t.Errorf("%+v", d)
		}
	}
}
