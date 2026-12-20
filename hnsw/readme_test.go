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

// readmeBlocks names, in order, the function in example_test.go that each
// Go block of README.md shows: a whole function where the block starts with
// func, else an example's body with its output as comments.
var readmeBlocks = []string{"Example", "Example_l2", "ExampleMutable", "save"}

// Each Go block of README.md has the code lines of its function in
// example_test.go, which go test runs, and as its comment lines the
// example's output, so a block that drifts from its example fails.
func TestREADMEBlocks(t *testing.T) {
	readme, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	blocks := regexp.MustCompile("(?ms)^```go\n(.*?)^```$").FindAllSubmatch(readme, -1)
	if len(blocks) != len(readmeBlocks) {
		t.Fatalf("README.md has %d Go blocks, readmeBlocks names %d", len(blocks), len(readmeBlocks))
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
	for i, name := range readmeBlocks {
		fn := funcs[name]
		if fn == nil {
			t.Errorf("block %d: example_test.go has no func %s", i+1, name)
			continue
		}
		block := string(blocks[i][1])
		var want string
		if strings.HasPrefix(block, "func ") {
			want = string(src[fset.Position(fn.Pos()).Offset:fset.Position(fn.End()).Offset]) + "\n"
		} else {
			body := string(src[fset.Position(fn.Body.Lbrace).Offset+2 : fset.Position(fn.Body.Rbrace).Offset])
			want = strings.ReplaceAll("\n"+body, "\n\t", "\n")[1:]
		}
		gotCode, gotComments := splitComments(block)
		wantCode, wantComments := splitComments(want)
		for _, c := range []struct {
			what      string
			got, want []string
		}{{"code", gotCode, wantCode}, {"comment", gotComments, wantComments}} {
			if j := firstDiff(c.got, c.want); j >= 0 {
				t.Errorf("block %d, %s line %d: README.md has %q, %s in example_test.go %q", i+1, c.what, j+1, at(c.got, j), name, at(c.want, j))
			}
		}
	}
}

// Each exported method of Mutable has a line of README.md's list that starts
// with its name and arguments, so a method added without one fails.
func TestREADMEMutableMethods(t *testing.T) {
	readme, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	for _, m := range regexp.MustCompile("(?m)^- `(\\w+)\\(").FindAllSubmatch(readme, -1) {
		listed[string(m[1])] = true
	}
	typ := reflect.TypeFor[*hnsw.Mutable]()
	for i := range typ.NumMethod() {
		if name := typ.Method(i).Name; !listed[name] {
			t.Errorf("README.md has no line starting with - `%s(", name)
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
