// Command kills kills processes that replace documents of a store, at random moments,
// and looks at what is left. Of 20,000 documents a repair takes the last 700 of each
// 2,200 replaced. Its arguments are the directory of base.f32, that of the store and how
// many processes to kill.
package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"time"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/store"
)

const n, dim = 20000, 128

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func number(s string) int {
	k, err := strconv.Atoi(s)
	check(err)
	return k
}

func open(dir string) *store.Store {
	s, err := store.Open(dir, dim, hnsw.L2)
	check(err)
	return s
}

// doc is document w%n as write w of a document puts it.
func doc(rows []float32, w int) store.Doc {
	return store.Doc{ID: fmt.Sprint(w % n), Vector: rows[w%(len(rows)/dim)*dim:][:dim:dim]}
}

func main() {
	b, err := os.ReadFile(os.Args[1] + "/base.f32")
	check(err)
	rows := make([]float32, len(b)/4)
	_, err = binary.Decode(b, binary.LittleEndian, rows)
	check(err)
	dir := os.Args[2]
	if len(os.Args) == 6 { // a writer: from which write on, and how many in a Put
		s := open(dir)
		for w, size := number(os.Args[4]), number(os.Args[5]); ; w += size {
			docs := make([]store.Doc, size)
			for i := range docs {
				docs[i] = doc(rows, w+i)
			}
			check(s.Put(docs...))
			fmt.Println(w + size)
		}
	}
	r := rand.New(rand.NewPCG(1, 1))
	have, under, amid := 0, 0, 0
	kills := number(os.Args[3])
	for k := range kills {
		size := []int{1, 10, 100, 1000}[r.IntN(4)]
		if k == 0 {
			size = n
		}
		cmd := exec.Command(os.Args[0], os.Args[1], dir, "writer", fmt.Sprint(have), fmt.Sprint(size))
		cmd.Stderr = os.Stderr
		out, err := cmd.StdoutPipe()
		check(err)
		check(cmd.Start())
		time.AfterFunc(time.Duration(700+r.IntN(2500))*time.Millisecond, func() {
			if k > 0 {
				cmd.Process.Kill()
			}
		})
		for lines := bufio.NewScanner(out); lines.Scan(); {
			have = number(lines.Text())
			if k == 0 {
				cmd.Process.Kill()
			}
		}
		cmd.Wait()
		s := open(dir)
		if s.Len() != n {
			panic(fmt.Sprintf("kill %d: %d documents", k, s.Len()))
		}
		as := func(have int) bool { // whether all are as after this many writes
			for w := have - n; w < have; w++ {
				if d, ok := s.Get(fmt.Sprint(w % n)); !ok || !slices.Equal(d.Vector, doc(rows, w).Vector) {
					return false
				}
			}
			return true
		}
		if !as(have) {
			if have += size; !as(have) {
				panic(fmt.Sprintf("kill %d: after %d writes and %d under way documents are lost or in part", k, have-size, size))
			}
			under++
		}
		for w := have - 200; w < have; w++ {
			hits, err := s.Search(doc(rows, w).Vector, 1, nil)
			check(err)
			if hits[0].Score != 0 {
				amid++
			}
		}
		check(s.Close())
	}
	fmt.Printf("%d processes killed after %d documents put in all: none that was confirmed is lost, of the Puts under way %d were there whole and %d not at all, and %d of %d searches miss a document like the query\n", kills, have, under, kills-under, amid, 200*kills)
}
