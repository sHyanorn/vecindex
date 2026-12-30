package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/store"
)

// The test binary runs the service itself when this variable is set.
func TestMain(m *testing.M) {
	if os.Getenv("RUN_SERVICE") != "" {
		main()
		return
	}
	os.Exit(m.Run())
}

// run runs the service in cwd, in a process of its own, and returns the first
// line it logs and a function that kills it and waits.
func run(t *testing.T, cwd string, args ...string) (line string, kill func()) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, append(args, "-addr", "127.0.0.1:0", "-dim", "2")...)
	cmd.Dir, cmd.Env = cwd, append(os.Environ(), "RUN_SERVICE=1")
	stderr, err := cmd.StderrPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		t.Fatal(err)
	}
	kill = func() { cmd.Process.Kill(); cmd.Wait() }
	t.Cleanup(kill)
	line, _ = bufio.NewReader(stderr).ReadString('\n')
	return strings.TrimSpace(line), kill
}

// start runs the service on dir and returns its URL and a function that kills it.
func start(t *testing.T, dir string) (url string, kill func()) {
	t.Helper()
	line, kill := run(t, "", "-dir", dir)
	_, addr, ok := strings.Cut(line, " documents in "+dir+", listening on ")
	if !ok {
		t.Fatalf("the service did not start: %s", line)
	}
	return "http://" + addr, kill
}

// post sends body to url and returns the status and the reply.
func post(t *testing.T, url, body string) (int, string) {
	t.Helper()
	resp, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(b)
}

// Documents are written, found among their customer's, read and deleted, and
// are there again after the service was killed.
func TestService(t *testing.T) {
	dir := t.TempDir()
	url, kill := start(t, dir)
	for _, body := range []string{
		`{"id": "a", "customer": "acme", "text": "red \"shoes\"\n", "vector": [1, 2]}`,
		`{"id": "b", "customer": "acme", "text": "hats", "vector": [2, -1]}`,
		`{"id": "c", "customer": "other", "text": "socks", "vector": [1, 2]}`,
		`{"id": "d", "customer": "acme", "vector": [1, 2]}`,
		`{"id": "d", "delete": true}`,
	} {
		if status, reply := post(t, url+"/write", body); status != 200 {
			t.Fatalf("/write of %s: %d, %s", body, status, reply)
		}
	}
	for range 2 {
		var hits []hit
		status, reply := post(t, url+"/search", `{"customer": "acme", "vector": [2, 4], "k": 10}`)
		if err := json.Unmarshal([]byte(reply), &hits); err != nil || len(hits) != 2 || hits[0].ID != "a" || hits[0].Text != "red \"shoes\"\n" || hits[0].Cosine < 0.999 || hits[1].ID != "b" {
			t.Errorf("/search: %d, %s; want a and b", status, reply)
		}
		var got document
		want := document{ID: "a", Customer: "acme", Text: "red \"shoes\"\n", Vector: []float32{1, 2}}
		status, reply = post(t, url+"/read", `{"id": "a"}`)
		if err := json.Unmarshal([]byte(reply), &got); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("/read: %d, %s; want %+v", status, reply, want)
		}
		if status, reply := post(t, url+"/read", `{"id": "d"}`); status != 404 {
			t.Errorf("/read of a deleted document: %d, %s", status, reply)
		}
		kill()
		url, kill = start(t, dir)
	}
}

// Requests that the service does not understand or the store does not take
// are refused, with an error that says what is wrong.
func TestRefuses(t *testing.T) {
	url, _ := start(t, t.TempDir())
	put := `{"id": "a", "customer": "c", "vector": [1, 2]}`
	for _, c := range []struct{ path, body, want string }{
		{"/write", `{"id": "a", "delet": true}`, "delet"},
		{"/write", `{"id": "b", "custmer": "c", "vector": [1, 2]}`, "custmer"},
		{"/write", `{"id": "b", "vector": [1, 2]}`, "needs a customer"},
		{"/write", `{"customer": "c", "vector": [1, 2]}`, "no ID"},
		{"/write", `{"id": "b", "customer": "c", "vector": [1]}`, "1 values"},
		{"/write", `{"id": "b", "customer": "c", "vector": [0, 0]}`, "zeros"},
		{"/write", put + put, "after the first JSON document"},
		{"/write", put + "x", "after the first JSON document"},
		{"/search", `{"vector": [1, 2], "k": 10}`, "needs a customer"},
		{"/search", `{"customer": "c", "vector": [1, 2]}`, "0 documents"},
		{"/search", `{"customer": "c", "vector": [1, 2], "k": 101}`, "above 100"},
		{"/search", `{"customer": "c", "vector": [], "k": 1}`, "0 values"},
		{"/search", `{"customer": "c", "vector": [0, 0], "k": 1}`, "length 0"},
	} {
		if status, reply := post(t, url+c.path, c.body); status != 400 || !strings.Contains(reply, c.want) {
			t.Errorf("%s of %s: %d, %s; want 400 with %q", c.path, c.body, status, reply, c.want)
		}
	}
	if status, reply := post(t, url+"/read", `{"id": "a"}`); status != 404 {
		t.Errorf("a refused document is there: %d, %s", status, reply)
	}
	if status, reply := post(t, url+"/write", put+" \n"); status != 200 {
		t.Errorf("a body that ends in a space and a newline: %d, %s", status, reply)
	}
}

// The service does not start an empty store on or beside the files of v0.10.0
// or earlier, and takes no other file for them.
func TestOldFiles(t *testing.T) {
	log, index := `05970ade{"ID":"d1","Customer":"a","Vector":[1,1]}`+"\n", "99914b93{}\n"
	for _, c := range []struct {
		file, content string
		args          []string
		refused       bool
	}{
		{"here/log", log, []string{"-dir", "here"}, true},
		{"here/index", index, []string{"-dir", "here"}, true},
		{"data/log", log, nil, true},
		{"log", log, nil, true},
		{"index", index, nil, true},
		{"log", log, []string{"-dir", "data"}, false},
		{"log", "", nil, false},
		{"log", "2026/12/23 10:00:00 0 documents\n", nil, false},
		{"log/2026", log, nil, false},
	} {
		cwd := t.TempDir()
		file := filepath.Join(cwd, c.file)
		if err := errors.Join(os.MkdirAll(filepath.Dir(file), 0o700), os.WriteFile(file, []byte(c.content), 0o600)); err != nil {
			t.Fatal(err)
		}
		line, kill := run(t, cwd, c.args...)
		kill()
		want := " documents in " // and the directory
		if c.refused {
			want = filepath.FromSlash(c.file) + " has documents of v0.10.0 or earlier: CHANGELOG.md"
		}
		if !strings.Contains(line, want) {
			t.Errorf("%q in %s, started with %v: %s; want %q", c.content, c.file, c.args, line, want)
		}
	}
}

// What the disk refuses and what comes while the service stops is no fault of
// the client.
func TestStatus(t *testing.T) {
	s, err := store.Open(t.TempDir(), 2, hnsw.Cosine)
	if err == nil {
		err = s.Close()
	}
	if err != nil {
		t.Fatal(err)
	}
	stopping.Store(true)
	defer stopping.Store(false)
	fails := func(err error) http.HandlerFunc {
		return handle(s, func(*store.Store, document) (string, error) { return "", fmt.Errorf("store: %w", err) })
	}
	for _, c := range []struct {
		name   string
		h      http.Handler
		body   string
		status int
	}{
		{"a write after Close", handle(s, write), `{"id": "a", "customer": "c", "vector": [1, 2]}`, 503},
		{"a delete after Close", handle(s, write), `{"id": "a", "delete": true}`, 503},
		{"a search after Close", handle(s, search), `{"customer": "c", "vector": [1, 2], "k": 1}`, 503},
		{"a read after Close", handle(s, read), `{"id": "a"}`, 503},
		{"a full disk", fails(syscall.ENOSPC), `{}`, 507},
		{"an I/O error", fails(&os.PathError{Op: "sync", Path: "log.1", Err: syscall.EIO}), `{}`, 500},
	} {
		w := httptest.NewRecorder()
		c.h.ServeHTTP(w, httptest.NewRequest("POST", "/", strings.NewReader(c.body)))
		if w.Code != c.status || w.Body.Len() < 2 {
			t.Errorf("%s: %d, %s; want %d", c.name, w.Code, w.Body, c.status)
		}
	}
}
