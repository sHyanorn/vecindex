package hnsw

import "github.com/sHyanorn/vecindex/vec"

// Count is Search without a filter, and how many rows the search of layer 0
// scored. prepare.sh adds it to each version's library, since a Mutable has no
// SearchFunc.
func (m *Mutable) Count(q []float32, k, ef int) ([]vec.Hit, int) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	x := m.x
	var skip func(int32) bool
	if m.ndel > 0 {
		skip = func(i int32) bool { return m.deleted[i] }
	}
	s := x.pool.Get().(*searcher)
	defer x.pool.Put(s)
	hits, n := x.search(s, x.unit(s, q), k, ef, skip), 0
	for _, e := range s.visited {
		if e == s.epoch {
			n++
		}
	}
	for i := range hits {
		hits[i].ID = m.label[hits[i].ID]
	}
	return hits, n
}

// Copy is NewMutableFrom with the Config that x was built with.
func (x *Index) Copy() (*Mutable, error) {
	return NewMutableFrom(x, x.n, Config{M: x.m, EfConstruction: x.efc, Metric: x.metric})
}

// Scored returns how many rows a Search on layer 0 without a filter scores.
func (x *Index) Scored(q []float32, k, ef int) (n int) {
	s := x.newSearcher()
	x.search(s, x.unit(s, q), k, ef, nil)
	for _, e := range s.visited {
		if e == s.epoch {
			n++
		}
	}
	return n
}
