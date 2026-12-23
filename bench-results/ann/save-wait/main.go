// Command savewait measures what a save of a Mutable costs the searches and
// writes beside it: two goroutines search without pause while the index is
// saved again and again, first with no writer, then with one. Every other
// round makes no save and lasts as long as one, for comparison.
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sHyanorn/vecindex/bench/ann"
	"github.com/sHyanorn/vecindex/hnsw"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// timed is a file that records when the first bytes reach it, which WriteTo
// writes after it has released the index's locks.
type timed struct {
	*os.File
	first time.Time
}

func (f *timed) Write(p []byte) (int, error) {
	if f.first.IsZero() {
		f.first = time.Now()
	}
	return f.File.Write(p)
}

// save saves m to a file and returns the time until WriteTo began to write and
// that until the file was on the disk.
func save(m *hnsw.Mutable) (locked, wall time.Duration) {
	out, err := os.CreateTemp("", "savewait")
	check(err)
	defer os.Remove(out.Name())
	f := &timed{File: out}
	t := time.Now()
	_, err = m.WriteTo(f)
	check(err)
	check(f.Sync())
	wall = time.Since(t)
	check(f.Close())
	return f.first.Sub(t), wall
}

func main() {
	file := flag.String("file", "", "an index of mutableload -make, in ../mutable-load")
	code := flag.String("code", "", "the name of the code under test, printed on each line")
	saves := flag.Int("saves", 12, "saves with a writer, and as many without")
	flag.Parse()
	in, err := os.Open(*file)
	check(err)
	m, err := hnsw.ReadMutable(in, 1)
	check(err)
	queries := ann.Synth(1000, m.Dim(), 2)
	extra := ann.Synth(20000, m.Dim(), 3)

	var stop, writing atomic.Bool
	var mu sync.Mutex
	var searches []time.Duration // since the last save began
	var wg sync.WaitGroup
	for w := range 2 {
		wg.Go(func() {
			for i := w; !stop.Load(); i++ {
				q := queries.Row(i % 1000)
				t := time.Now()
				m.Search(q, 10, 100, nil)
				d := time.Since(t)
				mu.Lock()
				searches = append(searches, d)
				mu.Unlock()
			}
		})
	}
	var writes atomic.Int64
	wg.Go(func() { // deletes a row and inserts another, over and over
		for i := 0; !stop.Load(); i++ {
			if !writing.Load() {
				time.Sleep(time.Millisecond)
				continue
			}
			check(m.Delete(int32(i)))
			check(m.Insert(int32(1<<20+i), extra.Row(i%20000)))
			writes.Add(2)
		}
	})
	wall := 350 * time.Millisecond
	for _, on := range []bool{false, true} {
		writing.Store(on)
		for round := range 2 * *saves {
			time.Sleep(100 * time.Millisecond)
			mu.Lock()
			searches = searches[:0]
			mu.Unlock()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			w0 := writes.Load()
			var locked time.Duration
			if round%2 == 0 {
				time.Sleep(wall)
			} else {
				locked, wall = save(m)
			}
			runtime.ReadMemStats(&after)
			mu.Lock()
			s := slices.Clone(searches)
			mu.Unlock()
			slices.Sort(s)
			fmt.Printf("%s\t%v\t%v\t%.1f\t%.1f\t%.0f\t%d\t%d\t%.3f\t%.1f\n", *code, on, round%2 == 1, ms(locked), ms(wall),
				float64(after.TotalAlloc-before.TotalAlloc)/1e6, writes.Load()-w0, len(s), ms(s[len(s)/2]), ms(s[len(s)-1]))
		}
	}
	stop.Store(true)
	wg.Wait()
}
