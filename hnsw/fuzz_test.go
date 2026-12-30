package hnsw

import (
	"bytes"
	"math"
	"testing"
)

// The fuzz targets give Read, View and ReadMutable damaged files, from a
// seed corpus of valid ones: each must return an index that passes its
// checks and searches, or an error, never panic. go test runs them on the
// seeds and on testdata/fuzz; go test -fuzz mutates the seeds.

const fuzzRows, fuzzDim = 40, 4

// fuzzGraphs returns inner-product graphs at M 2 and 4 and an L2 and a
// Cosine graph at M 4 over the same rows.
func fuzzGraphs(f *testing.F) (data []float32, ixs []*Index) {
	data = hashVectors(fuzzRows, fuzzDim)
	for _, cfg := range []Config{{M: 2}, {M: 4}, {M: 4, Metric: L2}, {M: 4, Metric: Cosine}} {
		cfg.EfConstruction, cfg.Seed, cfg.Workers = 16, 1, 1
		ix, err := Build(data, fuzzDim, cfg)
		if err != nil {
			f.Fatal(err)
		}
		ixs = append(ixs, ix)
	}
	return data, ixs
}

func FuzzRead(f *testing.F) {
	data, ixs := fuzzGraphs(f)
	for _, ix := range ixs[:2] { // WriteTo saves inner-product graphs only
		var file bytes.Buffer
		if _, err := ix.WriteTo(&file); err != nil {
			f.Fatal(err)
		}
		f.Add(file.Bytes())
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		ix, err := Read(bytes.NewReader(b), data, fuzzDim)
		if err != nil {
			return
		}
		must(ix.Search(data[:fuzzDim], 5, 20, nil))
	})
}

// FuzzView seeds files of every version: the one without the rows'
// checksum lets mutations reach the graph's checks.
func FuzzView(f *testing.F) {
	data, ixs := fuzzGraphs(f)
	for _, metric := range []Metric{InnerProduct, Cosine} {
		ix, err := Build(data, fuzzDim, Config{M: 4, EfConstruction: 16, Seed: 1, Metric: metric, Bytes: true})
		if err != nil {
			f.Fatal(err)
		}
		ixs = append(ixs, ix)
	}
	for _, ix := range ixs {
		var file bytes.Buffer
		if _, err := ix.WriteAligned(&file); err != nil {
			f.Fatal(err)
		}
		b := file.Bytes()
		f.Add(b)
		if ix.metric == InnerProduct && !ix.bytes {
			f.Add(append([]byte(alignedMagic2+string(b[len(alignedMagic):len(alignedMagic)+headerLen])), b[len(alignedMagic)+headerLen+8:]...))
		}
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		rows := data
		if bytes.HasPrefix(b, []byte(alignedMagic5)) {
			rows, b = nil, withCRC(b) // or no mutation passes the checksum
		}
		buf, _ := aligned(b)
		ix, err := View(buf, rows, fuzzDim)
		if err != nil {
			return
		}
		must(ix.Search(data[:fuzzDim], 5, 20, nil))
	})
}

// FuzzReadMutable loads each input as it is and with its CRC-32 set to
// match, so that mutations reach the checks after the checksum. An index
// that loads takes a search, an insert, a delete and a repair, and still
// passes Check.
func FuzzReadMutable(f *testing.F) {
	empty, err := NewMutable(fuzzDim, 10, Config{M: 4, EfConstruction: 16, Seed: 1})
	if err != nil {
		f.Fatal(err)
	}
	f.Add(saveMutable(f, empty))
	f.Add(smallSaved(f))
	rows := hashVectors(8, fuzzDim)
	for kind, metric := range []Metric{L2, Cosine, InnerProduct, Cosine} {
		m, err := NewMutable(fuzzDim, 10, Config{M: 4, EfConstruction: 16, Seed: 1, Metric: metric, Bytes: kind >= 2})
		if err != nil {
			f.Fatal(err)
		}
		for i := range 8 {
			if err := m.Insert(int32(i), rows[i*fuzzDim:(i+1)*fuzzDim]); err != nil {
				f.Fatal(err)
			}
		}
		m.Delete(3)
		f.Add(saveMutable(f, m))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		inputs := [][]byte{b}
		if len(b) >= 4 {
			inputs = append(inputs, withCRC(b))
		}
		for _, b := range inputs {
			m, err := ReadMutable(bytes.NewReader(b), 2)
			if err != nil {
				continue
			}
			q := m.x.data[:m.x.dim]
			if m.x.bytes {
				q = m.x.decode(m.x.vec(0))
			}
			must(m.Search(q, 3, 10, nil))
			m.Insert(math.MinInt32, q)
			for l := range m.slot {
				m.Delete(l)
				break
			}
			m.Repair()
			if err := m.Check(); err != nil {
				t.Fatal(err)
			}
		}
	})
}
