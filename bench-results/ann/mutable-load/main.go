// Command mutableload times ReadMutable on a saved file, and the deletes and
// the repair of the index it loads, one run per process.
package main

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"os"
	"strings"
	"syscall"
	"time"

	"github.com/sHyanorn/vecindex/bench/ann"
	"github.com/sHyanorn/vecindex/hnsw"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func cpu() time.Duration {
	var ru syscall.Rusage
	check(syscall.Getrusage(syscall.RUSAGE_SELF, &ru))
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

// proc returns the value after key on its line of a file of /proc, and the
// file's first field when key is empty.
func proc(file, key string) string {
	b, err := os.ReadFile(file)
	check(err)
	_, rest, _ := strings.Cut(string(b), key)
	return strings.Fields(rest)[0]
}

func main() {
	file := flag.String("file", "", "the index's file")
	rows := flag.Int("make", 0, "make the file with this many rows of ann.Synth and stop")
	dim := flag.Int("dim", 384, "values per row, for -make")
	slots := flag.Int("slots", 0, "slots, for -make")
	workers := flag.Int("workers", 4, "goroutines of Build and of a repair")
	deletes := flag.Int("delete", 0, "delete this many labels, spread evenly, and time the longest Delete")
	flag.Parse()
	if *rows > 0 {
		cfg := hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: *workers}
		ix, err := hnsw.Build(ann.Synth(*rows, *dim, 1).Data, *dim, cfg)
		check(err)
		m, err := hnsw.NewMutableFrom(ix, *slots, cfg)
		check(err)
		f, err := os.Create(*file)
		check(err)
		n, err := m.WriteTo(f)
		check(err)
		check(f.Close())
		fmt.Printf("%d rows of %d values in %d slots, %d bytes\n", *rows, *dim, *slots, n)
		return
	}
	f, err := os.Open(*file)
	check(err)
	load, w0, c0 := proc("/proc/loadavg", ""), time.Now(), cpu()
	m, err := hnsw.ReadMutable(f, *workers)
	check(err)
	fmt.Printf("load\twall_s %.3f\tcpu_s %.3f\tVmHWM_MB %s\tload1 %s\n",
		time.Since(w0).Seconds(), (cpu() - c0).Seconds(), megabytes(proc("/proc/self/status", "VmHWM:")), load)
	if *deletes == 0 {
		return
	}
	labels := m.Labels()
	var longest time.Duration
	load = proc("/proc/loadavg", "")
	for i := range *deletes {
		t := time.Now()
		check(m.Delete(labels[i*len(labels)/(*deletes)]))
		longest = max(longest, time.Since(t))
	}
	h := sha256.New()
	_, err = m.WriteTo(h)
	check(err)
	fmt.Printf("delete\tworkers %d\tlongest_s %.3f\tleft %d\tload1 %s\tfile %x\n", *workers, longest.Seconds(), m.Deleted(), load, h.Sum(nil)[:8])
}

// megabytes turns the kB of /proc, 1,024 bytes each, into 10^6 bytes.
func megabytes(kb string) string {
	var n float64
	_, err := fmt.Sscan(kb, &n)
	check(err)
	return fmt.Sprintf("%.0f", n*1024/1e6)
}
