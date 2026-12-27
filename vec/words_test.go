package vec

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Each WORD of the arm64 assembly is the instruction in the comment behind it:
// Go 1.27 assembles the comments to the same code. Go 1.26 cannot (D062).
func TestWords(t *testing.T) {
	if strings.HasPrefix(runtime.Version(), "go1.26") {
		t.Skip("NOT TESTED HERE: the WORDs of the arm64 assembly, whose instructions Go 1.26 does not know")
	}
	files, err := filepath.Glob("*_arm64.s")
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	text := "TEXT words(SB), 4, $0\n"
	for _, name := range files {
		source, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		words := regexp.MustCompile(`WORD \$0x([0-9a-f]{8}) /\* (.+?) \*/`).FindAllStringSubmatch(string(source), -1)
		if n := strings.Count(string(source), "WORD $"); n == 0 || n != len(words) {
			t.Fatalf("%s: %d WORDs, %d with an instruction behind them", name, n, len(words))
		}
		for _, w := range words {
			// Go does not know this one. Arm's manual gives its code.
			if m := regexp.MustCompile(`^VSADALP V(\d+)\.H8, V(\d+)\.S4$`).FindStringSubmatch(w[2]); m != nil {
				from, _ := strconv.Atoi(m[1])
				to, _ := strconv.Atoi(m[2])
				if code := fmt.Sprintf("%08x", 0x4e606800|from<<5|to); code != w[1] {
					t.Errorf("%s: WORD $0x%s, and %s is 0x%s", name, w[1], w[2], code)
				}
				continue
			}
			want = append(want, w[1])
			text += w[2] + "\n"
		}
	}
	file := filepath.Join(t.TempDir(), "words.s")
	if err := os.WriteFile(file, []byte(text+"RET\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		cmd := exec.Command("go", args...)
		cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH=arm64")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, out)
		}
		return string(out)
	}
	run("tool", "asm", "-p", "vec", "-o", file+".o", file)
	want = append(want, "d65f03c0") // RET
	var got []string
	for _, line := range regexp.MustCompile(`words\.s:\d+\s+0x[0-9a-f]+\s+([0-9a-f]{8})\s`).FindAllStringSubmatch(run("tool", "objdump", file+".o"), -1) {
		got = append(got, line[1])
	}
	if got = got[:min(len(got), len(want))]; !slices.Equal(got, want) { // zeros follow
		t.Fatalf("the instructions behind the WORDs assemble to\n%s\nand the WORDs are\n%s", got, want)
	}
}
