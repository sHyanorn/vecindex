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

func fuzzGraphs(f *testing.F) (data []float32, ixs []*Index) {
	data = hashVectors(fuzzRows, fuzzDim)
	for _, m := range []int{2, 4} {
		ix, err := Build(data, fuzzDim, Config{M: m, EfConstruction: 16, Seed: 1, Workers: 1})
		if err != nil {
			f.Fatal(err)
		}
		ixs = append(ixs, ix)
	}
	return data, ixs
}

func FuzzRead(f *testing.F) {
	data, ixs := fuzzGraphs(f)
	for _, ix := range ixs {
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
		ix.Search(data[:fuzzDim], 5, 20, nil)
	})
}

// FuzzView seeds files of both versions: the one without the rows'
// checksum lets mutations reach the graph's checks.
func FuzzView(f *testing.F) {
	data, ixs := fuzzGraphs(f)
	for _, ix := range ixs {
		var file bytes.Buffer
		if _, err := ix.WriteAligned(&file); err != nil {
			f.Fatal(err)
		}
		b := file.Bytes()
		f.Add(b)
		f.Add(append([]byte(alignedMagic2+string(b[len(alignedMagic):len(alignedMagic)+headerLen])), b[len(alignedMagic)+headerLen+8:]...))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		buf, _ := aligned(b)
		ix, err := View(buf, data, fuzzDim)
		if err != nil {
			return
		}
		ix.Search(data[:fuzzDim], 5, 20, nil)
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
			m.Search(q, 3, 10, nil)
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
