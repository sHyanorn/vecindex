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

// holds fails unless dir has one file, "index", with want and the permissions of like.
func holds(t *testing.T, dir string, want []byte, like string) {
	t.Helper()
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := must(os.ReadFile(filepath.Join(dir, "index"))); len(files) != 1 || !bytes.Equal(got, want) {
		t.Fatalf("%v with an index of %d bytes, want one file of %d", files, len(got), len(want))
	}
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
	broken := errors.New("broken")
	err := WriteFile(path, func(w io.Writer) (int64, error) {
		n, err := w.Write(index.Bytes()[:index.Len()/2])
		return int64(n), errors.Join(err, broken)
	})
	if !errors.Is(err, broken) {
		t.Fatalf("a write that broke returns %v", err)
	}
	holds(t, dir, graph.Bytes(), like)
	if err := WriteFile(filepath.Join(dir, "none", "index"), m.WriteTo); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a directory that is not there: %v", err)
	}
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
