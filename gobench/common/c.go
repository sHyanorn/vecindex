// Package common: what all Go runners share.
package common

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"
)

func Must[T any](v T, err error) T { Check(err); return v }
func Check(err error) {
	if err != nil {
		panic(err)
	}
}
func F32(path string) []float32 {
	f := Must(os.Open(path))
	defer f.Close()
	n := Must(f.Stat()).Size() / 4
	out := make([]float32, n)
	b := unsafe.Slice((*byte)(unsafe.Pointer(&out[0])), n*4)
	for len(b) > 0 {
		k := Must(f.Read(b[:min(len(b), 1<<26)]))
		b = b[k:]
	}
	return out
}
func I32(path string) []int32 {
	f := F32(path)
	return unsafe.Slice((*int32)(unsafe.Pointer(&f[0])), len(f))
}

type Set struct {
	Name, Dir string
	Dim       int
	Q         []float32
	Truth     []int32
}

// unit: the unit-length copy of cohere, for libraries that are given L2 or IP.
func Load(root, name string, unit bool) (Set, string) {
	s := Set{Name: name, Dir: filepath.Join(root, "data", name), Dim: 128}
	suffix := ""
	if name == "cohere" {
		s.Dim = 768
		if unit {
			suffix = "-unit"
		}
	}
	s.Q = F32(s.Dir + "/test" + suffix + ".f32")
	s.Truth = I32(s.Dir + "/truth.i32")
	return s, s.Dir + "/train" + suffix + ".f32"
}
func (s Set) N() int             { return len(s.Q) / s.Dim }
func (s Set) At(i int) []float32 { return s.Q[i*s.Dim : (i+1)*s.Dim] }
func (s Set) Recall(got [][]int32) float64 {
	hit := 0
	for i, g := range got {
		for _, t := range s.Truth[i*100 : i*100+10] {
			for _, x := range g {
				if x == t {
					hit++
					break
				}
			}
		}
	}
	return float64(hit) / float64(10*len(got))
}

// Status returns a value of /proc/self/status in MB.
func Status(key string) float64 {
	for _, l := range strings.Split(string(Must(os.ReadFile("/proc/self/status"))), "\n") {
		if strings.HasPrefix(l, key+":") {
			return float64(Must(strconv.Atoi(strings.Fields(l)[1]))) / 1024
		}
	}
	return 0
}
func Emit(m map[string]any) { fmt.Println(string(Must(json.Marshal(m)))) }

var MinTime = 2 * time.Second

// Sweep measures recall once and queries a second with each number of threads.
func Sweep(s Set, lib string, efs []int, threads []int, search func(ef, i int) []int32) {
	n := s.N()
	for _, ef := range efs {
		got := make([][]int32, n)
		run := func(t, total int, keep bool) float64 {
			var next atomic.Int64
			var wg sync.WaitGroup
			t0 := time.Now()
			for range t {
				wg.Go(func() {
					for {
						i := int(next.Add(1)) - 1
						if i >= total {
							return
						}
						r := search(ef, i%n)
						if keep {
							got[i%n] = r
						}
					}
				})
			}
			wg.Wait()
			return time.Since(t0).Seconds()
		}
		sec := run(4, n, true)
		rec := s.Recall(got)
		m := map[string]any{"set": s.Name, "lib": lib, "ef": ef, "recall": rec}
		for _, t := range threads {
			per := sec / float64(n) * 4 / float64(t)
			total := max(n, int(MinTime.Seconds()/per))
			d := run(t, total, false)
			m["qps"+strconv.Itoa(t)] = float64(total) / d
		}
		Emit(m)
		if rec > 0.997 {
			return
		}
	}
}
func Ints(s string) []int {
	var o []int
	for _, x := range strings.Split(s, ",") {
		o = append(o, Must(strconv.Atoi(x)))
	}
	return o
}
