package hnsw_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/sHyanorn/vecindex/hnsw"
)

// Each Go block of README.md and docs/REFERENCE.md has the code lines of
// its function in example_test.go, which go test runs, and as its comment
// lines the example's output, so a block that drifts from its example
// fails.
func TestREADMEBlocks(t *testing.T) {
	// The examples whose bodies, with their output as comments, each page
	// shows, in order.
	pageBlocks(t, "../README.md", "Example", "ExampleMutable")
	pageBlocks(t, "../docs/REFERENCE.md", "Example_l2")
}

func pageBlocks(t *testing.T, page string, examples ...string) {
	text, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	blocks := regexp.MustCompile("(?ms)^```go\n(.*?)^```$").FindAllSubmatch(text, -1)
	if len(blocks) != len(examples) {
		t.Fatalf("%s has %d Go blocks, the test names %d", page, len(blocks), len(examples))
	}
	src, err := os.ReadFile("example_test.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "example_test.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	funcs := map[string]*ast.FuncDecl{}
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok {
			funcs[fn.Name.Name] = fn
		}
	}
	for i, name := range examples {
		fn := funcs[name]
		if fn == nil {
			t.Errorf("%s, block %d: example_test.go has no func %s", page, i+1, name)
			continue
		}
		body := string(src[fset.Position(fn.Body.Lbrace).Offset+2 : fset.Position(fn.Body.Rbrace).Offset])
		want := strings.ReplaceAll("\n"+body, "\n\t", "\n")[1:]
		gotCode, gotComments := splitComments(string(blocks[i][1]))
		wantCode, wantComments := splitComments(want)
		for _, c := range []struct {
			what      string
			got, want []string
		}{{"code", gotCode, wantCode}, {"comment", gotComments, wantComments}} {
			if j := firstDiff(c.got, c.want); j >= 0 {
				t.Errorf("%s, block %d, %s line %d has %q, %s in example_test.go %q", page, i+1, c.what, j+1, at(c.got, j), name, at(c.want, j))
			}
		}
	}
}

// Each exported method of Index and of Mutable has a line in its type's
// section of docs/REFERENCE.md that starts with its name and arguments, so a
// method added without one fails.
func TestReferenceMethods(t *testing.T) {
	reference, err := os.ReadFile("../docs/REFERENCE.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, typ := range []reflect.Type{reflect.TypeFor[*hnsw.Index](), reflect.TypeFor[*hnsw.Mutable]()} {
		_, section, _ := strings.Cut(string(reference), "\n## "+typ.Elem().Name()+"\n")
		section, _, _ = strings.Cut(section, "\n## ")
		for i := range typ.NumMethod() {
			if name := typ.Method(i).Name; !strings.Contains(section, "\n- `"+name+"(") {
				t.Errorf("docs/REFERENCE.md, %s: no line starts with - `%s(", typ, name)
			}
		}
	}
}

// splitComments returns the lines of src that are not whole-line comments,
// and those that are, with an example's "// Output:" taken out.
func splitComments(src string) (code, comments []string) {
	for _, line := range strings.Split(strings.TrimSuffix(src, "\n"), "\n") {
		c, ok := strings.CutPrefix(strings.TrimLeft(line, "\t"), "//")
		switch {
		case !ok:
			code = append(code, line)
		case c == " Output:":
		default:
			comments = append(comments, "//"+strings.TrimPrefix(c, " Output:"))
		}
	}
	return code, comments
}

// firstDiff returns the first index where a and b differ, or -1.
func firstDiff(a, b []string) int {
	for i := range max(len(a), len(b)) {
		if i >= len(a) || i >= len(b) || a[i] != b[i] {
			return i
		}
	}
	return -1
}

func at(s []string, i int) string {
	if i < len(s) {
		return s[i]
	}
	return "(none)"
}
