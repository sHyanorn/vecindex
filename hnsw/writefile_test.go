package hnsw

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// sameFile fails unless the file at path is want.
func sameFile(t *testing.T, path string, want []byte) {
	t.Helper()
	if got := must(os.ReadFile(path)); !bytes.Equal(got, want) {
		t.Fatalf("%s has %d bytes, want %d", path, len(got), len(want))
	}
}

// holds fails unless dir has one file, "index", with want and the permissions of like.
func holds(t *testing.T, dir string, want []byte, like string) {
	t.Helper()
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatalf("%v, want one file", files)
	}
	sameFile(t, filepath.Join(dir, "index"), want)
	if got, want := must(os.Stat(filepath.Join(dir, "index"))).Mode(), must(os.Stat(like)).Mode(); got != want {
		t.Fatalf("permissions %v, want %v", got, want)
	}
}

// A file is made and replaced by what an Index and a Mutable write, with the
// permissions that a file has. A write that fails partway leaves the old file.
func TestWriteFile(t *testing.T) {
	x := must(Build(hashVectors(300, 8), 8, Config{M: 4, EfConstruction: 16}))
	m := must(NewMutableFrom(x, 300, Config{M: 4, EfConstruction: 16}))
	var graph, index bytes.Buffer
	must(x.WriteAligned(&graph))
	must(m.WriteTo(&index))
	dir, like := t.TempDir(), filepath.Join(t.TempDir(), "like")
	path := filepath.Join(dir, "index")
	if err := errors.Join(must(os.Create(like)).Close(), WriteFile(path, m.WriteTo)); err != nil {
		t.Fatal(err)
	}
	holds(t, dir, index.Bytes(), like)
	for _, mode := range []os.FileMode{0o600, 0o666} { // the first is less than os.Create gives, the second mostly more
		if err := errors.Join(os.Chmod(like, mode), os.Chmod(path, mode), WriteFile(path, x.WriteAligned)); err != nil {
			t.Fatal(err)
		}
		holds(t, dir, graph.Bytes(), like)
	}
	if err := errors.Join(os.Chmod(like, 0o600), os.Chmod(path, 0o600)); err != nil {
		t.Fatal(err)
	}
	if err := WriteFile(path, func(w io.Writer) (int64, error) {
		for _, f := range must(os.ReadDir(dir)) { // the new file too, while it is written
			if got, want := must(f.Info()).Mode(), must(os.Stat(like)).Mode(); got != want {
				t.Errorf("%s has permissions %v amid the write, want %v", f.Name(), got, want)
			}
		}
		// Another program that saves amid this one has a file of its own.
		if err := WriteFile(path, m.WriteTo); err != nil {
			t.Error(err)
		}
		sameFile(t, path, index.Bytes())
		return x.WriteAligned(w)
	}); err != nil {
		t.Fatal(err)
	}
	holds(t, dir, graph.Bytes(), like)
	broken := errors.New("broken")
	err := WriteFile(path, func(w io.Writer) (int64, error) {
		n, err := w.Write(index.Bytes()[:index.Len()/2])
		return int64(n), errors.Join(err, broken)
	})
	if !errors.Is(err, broken) {
		t.Fatalf("a write that broke returns %v", err)
	}
	holds(t, dir, graph.Bytes(), like)
	full := t.TempDir()
	if err := os.Mkdir(filepath.Join(full, "index"), 0o777); err != nil {
		t.Fatal(err)
	}
	must(os.Create(filepath.Join(full, "index", "file"))).Close()
	if err := WriteFile(filepath.Join(full, "index"), m.WriteTo); err == nil || len(must(os.ReadDir(full))) != 1 {
		t.Fatalf("over a directory: %v, and %v is there", err, must(os.ReadDir(full)))
	}
	if err := WriteFile(filepath.Join(dir, "none", "index"), m.WriteTo); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a directory that is not there: %v", err)
	}
}

// A link at the path is replaced by a file with the permissions of the one that it led
// to, which stays as it was.
func TestWriteFileOverLink(t *testing.T) {
	dir, far := t.TempDir(), filepath.Join(t.TempDir(), "far")
	path, text := filepath.Join(dir, "index"), []byte("new")
	if err := os.WriteFile(far, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(far, path); err != nil {
		t.Skip(err) // Windows lets few users make one
	}
	if err := WriteFile(path, func(w io.Writer) (int64, error) { return io.Copy(w, bytes.NewReader(text)) }); err != nil {
		t.Fatal(err)
	}
	holds(t, dir, text, far)
	if fi := must(os.Lstat(path)); !fi.Mode().IsRegular() {
		t.Errorf("the link is still there: %v", fi.Mode())
	}
	sameFile(t, far, []byte("old"))
}

// A process killed partway through a write leaves the old file, and the next write
// replaces it.
func TestWriteFileKilled(t *testing.T) {
	old, text := []byte("the old file"), bytes.Repeat([]byte("new"), 1<<20)
	if path := os.Getenv("WRITE_FILE"); path != "" {
		WriteFile(path, func(w io.Writer) (int64, error) {
			must(w.Write(text[:len(text)/2]))
			fmt.Println("half")
			time.Sleep(time.Hour)
			return 0, nil
		})
	}
	path := filepath.Join(t.TempDir(), "index")
	if err := os.WriteFile(path, old, 0o666); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestWriteFileKilled$")
	cmd.Env = append(os.Environ(), "WRITE_FILE="+path)
	out := must(cmd.StdoutPipe())
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(out).ReadString('\n')
	if line != "half\n" {
		t.Errorf("the process says %q, %v", line, err)
	}
	cmd.Process.Kill()
	cmd.Wait()
	if got := must(os.ReadFile(path)); !bytes.Equal(got, old) {
		t.Fatalf("the old file has %d bytes after the kill, want %d", len(got), len(old))
	}
	if err := WriteFile(path, func(w io.Writer) (int64, error) { return io.Copy(w, bytes.NewReader(text)) }); err != nil {
		t.Fatal(err)
	}
	if got := must(os.ReadFile(path)); !bytes.Equal(got, text) {
		t.Fatalf("the new file has %d bytes, want %d", len(got), len(text))
	}
}
