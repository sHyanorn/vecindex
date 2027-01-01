package common

import (
	"math/rand/v2"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

func pct(d []time.Duration, p float64) float64 {
	if len(d) == 0 {
		return -1
	}
	return float64(d[min(len(d)-1, int(p*float64(len(d))))].Microseconds()) / 1000
}

// Mixed replaces `writes` single documents, one after the other, while `readers` goroutines search without pause.
func Mixed(lib string, n, writes, readers int, search func(i int), write func(doc, row int)) {
	var stop atomic.Bool
	var wg sync.WaitGroup
	lat := make([][]time.Duration, readers)
	for r := range readers {
		wg.Go(func() {
			rng := rand.New(rand.NewPCG(1, uint64(r)))
			for !stop.Load() {
				i := rng.IntN(1 << 30)
				t := time.Now()
				search(i)
				lat[r] = append(lat[r], time.Since(t))
			}
		})
	}
	rng := rand.New(rand.NewPCG(7, 7))
	var w []time.Duration
	t0 := time.Now()
	for range writes {
		doc, row := rng.IntN(n), rng.IntN(n)
		t := time.Now()
		write(doc, row)
		w = append(w, time.Since(t))
	}
	sec := time.Since(t0).Seconds()
	stop.Store(true)
	wg.Wait()
	s := slices.Concat(lat...)
	slices.Sort(s)
	slices.Sort(w)
	Emit(map[string]any{"lib": lib, "n": n, "writes": writes, "readers": readers, "sec": sec, "writes_s": float64(writes) / sec, "search_s": float64(len(s)) / sec,
		"w50": pct(w, .5), "w99": pct(w, .99), "w999": pct(w, .999), "wmax": pct(w, 1), "s50": pct(s, .5), "s99": pct(s, .99), "s999": pct(s, .999), "smax": pct(s, 1), "rss_mb": Status("VmRSS")})
}
