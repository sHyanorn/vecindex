package hnsw

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// byteRows are rows that a range of 255 steps could fit badly, of dim values each.
func byteRows(r *rand.Rand, dim int) [][]float32 {
	const large = math.MaxFloat32
	var rows [][]float32
	add := func(f func(j int) float32) {
		row := make([]float32, dim)
		for j := range row {
			row[j] = f(j)
		}
		rows = append(rows, row)
	}
	add(func(int) float32 { return float32(r.NormFloat64()) })
	add(func(int) float32 { return 1000 + r.Float32() }) // far from zero
	add(func(int) float32 { return -r.Float32() * 1e-20 })
	add(func(int) float32 { return r.Float32() * 1e-44 }) // subnormal
	add(func(int) float32 { return 0.1 })                 // no range at all
	add(func(int) float32 { return large })
	add(func(j int) float32 { return []float32{large, -large, 1}[j%3] })
	add(func(j int) float32 { return []float32{1000, r.Float32()}[min(j, 1)] }) // one far out
	return rows
}

// Each value comes back within half a step of what it was, the smallest and the
// largest within a rounding, and the head holds what the codes add up to.
func TestBytesRows(t *testing.T) {
	r := rand.New(rand.NewPCG(75, 1))
	for _, dim := range []int{1, 2, 3, 4, 5, 8, 50, 127, 5001} {
		for kind, v := range byteRows(r, dim) {
			for _, metric := range []Metric{InnerProduct, L2, Cosine} {
				x := &Index{dim: dim, metric: metric, bytes: true}
				row := make([]float32, x.width())
				x.encode(v, row)
				lo, hi := float64(slices.Min(v)), float64(slices.Max(v))
				got, step, rounding := x.decode(row), (hi-lo)/254, 2e-7*max(math.Abs(lo), math.Abs(hi))+1e-44
				code := func(j int) int8 { return int8(math.Float32bits(row[headWords+j/4]) >> (j % 4 * 8)) } // on any CPU
				var sum, squares int32
				var length float64
				for j, a := range got {
					off := math.Abs(float64(a) - float64(v[j]))
					if off > step/2+rounding || (float64(v[j]) == lo || float64(v[j]) == hi) && off > 127*rounding/64 {
						t.Fatalf("%d values, row %d: value %d is %v, and was %v, with steps of %v", dim, kind, j, a, v[j], step)
					}
					c := int32(code(j))
					if c < -127 {
						t.Fatalf("%d values, row %d: a code of %d", dim, kind, c)
					}
					sum, squares, length = sum+c, squares+c*c, length+float64(a)*float64(a)
				}
				if s := int32(math.Float32bits(row[2])); s != sum {
					t.Fatalf("%d values, row %d: the sum of the codes is %d, want %d", dim, kind, s, sum)
				}
				if metric != Cosine {
					if s := int32(math.Float32bits(row[3])); s != squares {
						t.Fatalf("%d values, row %d: the sum of the squares is %d, want %d", dim, kind, s, squares)
					}
				} else if inv := 1 / math.Sqrt(length); inv >= 1e-18 && inv <= 1e18 && math.Abs(float64(row[3])-inv) > 1e-6*inv {
					t.Fatalf("%d values, row %d: the inverse length is %v, want %v", dim, kind, row[3], inv)
				}
				for j := dim; j < 4*len(row[headWords:]); j++ {
					if code(j) != 0 {
						t.Fatalf("%d values, row %d: code %d behind the last is %d", dim, kind, j, code(j))
					}
				}
			}
		}
	}
}

// The scores are those of the values that the bytes stand for, by the definition in
// float64, whichever way they are computed, and a row is at distance 0 from itself.
func TestBytesScores(t *testing.T) {
	r := rand.New(rand.NewPCG(75, 2))
	for _, dim := range []int{1, 2, 3, 7, 50, 128, 301} {
		const n = 40
		data := make([]float32, n*dim)
		for i := range data {
			data[i] = float32(r.NormFloat64()*[]float64{1, 100, 0.01}[i/dim%3] + []float64{0, 0, 0, 5}[i/dim%4])
		}
		for _, metric := range []Metric{InnerProduct, L2, Cosine} {
			x, err := Build(data, dim, Config{M: 4, EfConstruction: 20, Metric: metric, Bytes: true})
			if err != nil {
				t.Fatal(err)
			}
			want := func(a, b []float32) (score, scale float64) {
				var ab, aa, bb, d float64
				for j := range a {
					u, v := float64(a[j]), float64(b[j])
					ab, aa, bb, d = ab+u*v, aa+u*u, bb+v*v, d+(u-v)*(u-v)
				}
				switch metric {
				case L2:
					return -d, aa + bb
				case Cosine:
					return ab / math.Sqrt(aa*bb), 1
				}
				return ab, math.Sqrt(aa * bb)
			}
			s := x.newSearcher()
			ids := upTo(n)
			for i := range int32(n) {
				for name, q := range map[string][]float32{"the row": slices.Clone(x.unitRow(s, i)), "a query": slices.Clone(x.unit(s, data[int(i)*dim:][:dim]))} {
					for k, dot := range x.dots(s, q, ids) {
						score, scale := want(x.decode(x.vec(i)), x.decode(x.vec(int32(k))))
						if math.Abs(float64(dot)-score) > 1e-6*scale {
							t.Fatalf("metric %d, %d values: %s %d scores row %d with %v, want %v", metric, dim, name, i, k, dot, score)
						}
						if d := x.dist(q, int32(k)); math.Float32bits(-d) != math.Float32bits(dot) {
							t.Fatalf("metric %d, %d values: dist of %s %d and row %d is %v, and dots has %v", metric, dim, name, i, k, d, dot)
						}
						if d := x.far(i, int32(k)); metric == InnerProduct {
							a, b := x.decode(x.vec(i)), x.decode(x.vec(int32(k)))
							var apart, scale float64
							for j := range a {
								u, v := float64(a[j]), float64(b[j])
								apart, scale = apart+(u-v)*(u-v), scale+u*u+v*v
							}
							if math.Abs(float64(d)-apart) > 1e-6*scale {
								t.Fatalf("%d values: rows %d and %d are %v apart on the ring, want %v", dim, i, k, d, apart)
							}
						}
						if d := x.between(i, int32(k)); name == "the row" && math.Float32bits(-d) != math.Float32bits(dot) {
							t.Fatalf("metric %d, %d values: between(%d, %d) is %v, and dots has %v", metric, dim, i, k, d, dot)
						}
					}
				}
				if hit := x.Search(data[int(i)*dim:][:dim], 1, n, nil)[0]; metric == L2 && hit.Score != 0 {
					t.Fatalf("%d values: the nearest to row %d has the score %v", dim, i, hit.Score)
				}
			}
		}
	}
}

// Rows without a range, with one value far above the others, at the ends of float32
// and below its normal numbers have the scores of the values that their bytes stand
// for, by the definition in float64, against each other and as queries. None is NaN.
func TestBytesExtremes(t *testing.T) {
	const largest = math.MaxFloat32
	r := rand.New(rand.NewPCG(75, 5))
	for _, dim := range []int{1, 2, 3, 50} {
		all := byteRows(r, dim)
		for _, f := range []func(j int) float32{
			func(int) float32 { return 0 },
			func(int) float32 { return -7 },
			func(int) float32 { return -largest },
			func(j int) float32 { return []float32{-largest, largest}[j%2] },
			func(j int) float32 { return []float32{1e6, r.Float32()}[min(j, 1)] }, // the others have one code
			func(j int) float32 { return []float32{largest, r.Float32()}[min(j, 1)] },
			func(j int) float32 { return float32(j%2) * math.SmallestNonzeroFloat32 },
		} {
			row := make([]float32, dim)
			for j := range row {
				row[j] = f(j)
			}
			all = append(all, row)
		}
		for _, metric := range []Metric{InnerProduct, L2, Cosine} {
			var rows [][]float32
			for _, row := range all {
				if _, err := inverseLength(row); metric != Cosine || err == nil {
					rows = append(rows, row)
				}
			}
			x, err := Build(slices.Concat(rows...), dim, Config{M: 4, EfConstruction: 20, Metric: metric, Bytes: true})
			if err = errors.Join(err, x.Check()); err != nil {
				t.Fatal(err)
			}
			s := x.newSearcher()
			for i, q := range rows {
				hits := x.Search(q, len(rows), len(rows), nil)
				if len(hits) != len(rows) {
					t.Fatalf("metric %d, %d values: %d of %d rows found", metric, dim, len(hits), len(rows))
				}
				x.unit(s, q)
				u := x.decode(s.row)
				for _, h := range hits {
					v := x.decode(x.vec(h.ID))
					var ab, aa, bb, d float64
					for j := range u {
						a, b := float64(u[j]), float64(v[j])
						ab, aa, bb, d = ab+a*b, aa+a*a, bb+b*b, d+(a-b)*(a-b)
					}
					want, scale := ab, math.Sqrt(aa)*math.Sqrt(bb)
					switch metric {
					case L2:
						want, scale = -d, aa+bb
					case Cosine:
						want, scale = ab/scale, 1
					}
					if got := h.Score; math.IsNaN(got) || math.IsInf(got, 0) != (math.Abs(want) > largest) && math.Abs(math.Abs(want)/largest-1) > 1e-6 ||
						math.IsInf(got, 0) && (got > 0) != (want > 0) || !math.IsInf(got, 0) && math.Abs(got-want) > 1e-6*scale+2*math.SmallestNonzeroFloat32 {
						t.Errorf("metric %d, %d values: row %d as a query scores row %d with %v, want %v", metric, dim, i, h.ID, got, want)
					}
				}
			}
		}
	}
}

// Rows whose heads differ by a rounding have no distance below 0. By Cosine they are
// copies of each other, as are rows of one direction, which have one hash, and by the
// other metrics not. 0 and -0 are alike.
func TestBytesNearlyEqual(t *testing.T) {
	r := rand.New(rand.NewPCG(75, 4))
	for range 20_000 {
		dim := 2 + r.IntN(60)
		x := &Index{dim: dim, n: 3, metric: L2, bytes: true}
		w := x.width()
		x.data = make([]float32, 3*w)
		v, twice := make([]float32, dim), make([]float32, dim)
		off := []float64{0, 1, 1000}[r.IntN(3)]
		for j := range v {
			v[j] = float32(r.NormFloat64() + off)
			twice[j] = 2 * v[j]
		}
		x.encode(v, x.vec(0))
		copy(x.vec(1), x.vec(0))
		word := r.IntN(2)
		x.vec(1)[word] = math.Nextafter32(x.vec(1)[word], float32(r.IntN(2)*2e9-1e9))
		x.encode(twice, x.vec(2))
		if d := x.between(0, 1); !(d >= 0) {
			t.Fatalf("two rows that differ by a rounding are %v apart", d)
		}
		if x.equal(0, 1) || x.equal(0, 2) || !x.equal(0, 0) {
			t.Fatal("by L2 a row is equal to another one, or not to itself")
		}
		x.metric = Cosine
		x.encode(v, x.vec(0))
		step, mid := x.vec(1)[0], x.vec(1)[1]
		copy(x.vec(1), x.vec(0))
		x.vec(1)[0], x.vec(1)[1] = step, mid
		x.encode(twice, x.vec(2))
		if !x.equal(0, 1) || !x.equal(0, 2) {
			t.Fatal("by Cosine a row is not equal to itself, or to twice itself")
		}
		if byteHash(x.vec(0), Cosine) != byteHash(x.vec(2), Cosine) {
			t.Fatal("by Cosine a row has another hash than twice itself")
		}
		x.vec(2)[1] *= -1
		if mid := math.Abs(float64(x.vec(0)[1])); mid > 0.01*float64(x.vec(0)[0]) && x.equal(0, 2) {
			t.Fatal("by Cosine a row is equal to one with another middle")
		}
	}
	x := &Index{dim: 3, n: 2, metric: L2, bytes: true, data: make([]float32, 2*(headWords+1))}
	below := float32(math.Copysign(0, -1))
	x.encode([]float32{0, 0, 0}, x.vec(0))
	x.encode([]float32{below, 0, below}, x.vec(1))
	if !x.equal(0, 1) || byteHash(x.vec(0), L2) != byteHash(x.vec(1), L2) {
		t.Error("rows of 0 and of -0 are not equal")
	}
}

// A row of equal values has the bytes that Build gives it, whatever row was inserted
// before it, and a second one is its copy.
func TestBytesEqualValues(t *testing.T) {
	const dim = 8
	data := hashVectors(4, dim)
	for j := range dim {
		data[dim+j], data[3*dim+j] = 0.5, 0.5
	}
	for metric := range Metric(3) {
		cfg := Config{M: 4, EfConstruction: 20, Seed: 1, Metric: metric, Bytes: true}
		x, err := Build(data, dim, cfg)
		m, merr := NewMutable(dim, 4, cfg)
		for l := range int32(4) {
			merr = errors.Join(merr, m.Insert(l, data[l*dim:][:dim]))
		}
		if err = errors.Join(err, merr); err != nil {
			t.Fatal(err)
		}
		if m.x.mark(3) != isCopy {
			t.Errorf("metric %d: the second row of equal values is no copy of the first", metric)
		}
		if !slices.Equal(asBytes(m.x.data), asBytes(x.data)) {
			t.Errorf("metric %d: a row has other bytes after Insert than after Build", metric)
		}
	}
}

// bytesIndex is an index over the rows of hashVectors, of lengths from 1 to 3.
func bytesIndex(t testing.TB, metric Metric) (x *Index, queries []float32) {
	all := hashVectors(hashRows+hashQueries, hashDim)
	for i := range all {
		all[i] *= float32(1 + i/hashDim%3)
	}
	data := all[:hashRows*hashDim]
	given := slices.Clone(data)
	x, err := Build(data, hashDim, Config{M: 16, EfConstruction: 200, Seed: 1, Metric: metric, Bytes: true})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(data, given) {
		t.Fatal("Build changed the caller's rows")
	}
	clear(data) // which the index does not need
	return x, all[hashRows*hashDim:]
}

// Files and hits are the same on every CPU: these were taken on amd64 (D075).
func TestBytesHashes(t *testing.T) {
	for metric, want := range map[Metric][2]string{
		InnerProduct: {"acd7dbcf53fbf420922ca8f50152625a422ccccfb0207dac02ca08a168afef40", "6bf1bd5abe97262eb2b3319112f2dc7293d1e81bdf60841be2a780b25a3d7f7e"},
		L2:           {"cd4b4a7b87b15a4fe906b7d7b2b9abac57ac99e508c8fab396e802fcd60472da", "c261070457cf6111f42ec426d77454b2645c89c49e005729c1862394cb7b243e"},
		Cosine:       {"328b24854df6333caf0bb665e89a506ff82e0a8614b1d3b4968720570ef29b13", "dff14fc208eb92fccfcd8198b2f63766e489754d73cbb7e8c646dc52a0d0f60c"},
	} {
		x, queries := bytesIndex(t, metric)
		var file bytes.Buffer
		if _, err := x.WriteAligned(&file); err != nil {
			t.Fatal(err)
		}
		var hits []byte
		for i := range hashQueries {
			for _, h := range x.Search(queries[i*hashDim:][:hashDim], 50, 50, nil) {
				hits = binary.LittleEndian.AppendUint32(hits, uint32(h.ID))
				hits = binary.LittleEndian.AppendUint64(hits, math.Float64bits(h.Score))
			}
		}
		if got := [2]string{sha256Hex(file.Bytes()), sha256Hex(hits)}; got != want {
			t.Errorf("metric %d: the file and the hits have the hashes %q, want %q", metric, got, want)
		}
	}
}

// View returns the index that WriteAligned wrote, and refuses what it did not write.
func TestBytesView(t *testing.T) {
	const head = len(alignedMagic5) + headerLen + 16
	r := rand.New(rand.NewPCG(75, 3))
	for _, metric := range []Metric{InnerProduct, L2, Cosine} {
		for _, n := range []int{0, 1, 500} {
			const dim = 6
			data := make([]float32, n*dim)
			for i := range data {
				data[i] = r.Float32() + 0.1
			}
			x, err := Build(data, dim, Config{M: 4, EfConstruction: 20, Seed: 1, Metric: metric, Bytes: true})
			if err != nil {
				t.Fatal(err)
			}
			var file bytes.Buffer
			if _, err := x.WriteAligned(&file); err != nil {
				t.Fatal(err)
			}
			buf, _ := aligned(file.Bytes())
			y, err := View(buf, nil, dim)
			if err != nil {
				t.Fatal(err)
			}
			if y.Metric() != metric || y.Len() != n {
				t.Fatalf("an index of %d rows by metric %d, want %d and %d", y.Len(), y.Metric(), n, metric)
			}
			var again bytes.Buffer
			if _, err := y.WriteAligned(&again); err != nil || !bytes.Equal(again.Bytes(), file.Bytes()) {
				t.Fatalf("metric %d, %d rows: the index read writes another file, %v", metric, n, err)
			}
			if n == 0 {
				continue
			}
			for i := range n {
				q := data[i*dim:][:dim]
				if a, b := x.Search(q, 5, 20, nil), y.Search(q, 5, 20, nil); !sameBits(a, b) {
					t.Fatalf("metric %d, query %d: %v, and from the file %v", metric, i, a, b)
				}
			}
			refused := func(what, message string, data []float32, dim int, change func(b []byte) []byte) {
				t.Helper()
				buf, _ := aligned(change(file.Bytes()))
				if _, err := View(buf, data, dim); err == nil || !strings.Contains(err.Error(), message) {
					t.Fatalf("metric %d, %d rows, %s: %v, want an error with %q", metric, n, what, err, message)
				}
			}
			same := func(b []byte) []byte { return b }
			if n == 1 {
				for i := range file.Len() {
					refused(fmt.Sprintf("byte %d changed", i), "", nil, dim, func(b []byte) []byte {
						b = slices.Clone(b)
						b[i] ^= 1
						return b
					})
				}
			}
			// damage sets a word of the last row's head, and the checksum to match.
			damage := func(word int, v float32) func(b []byte) []byte {
				return func(b []byte) []byte {
					b = slices.Clone(b)
					binary.LittleEndian.PutUint32(b[head+4*((n-1)*x.width()+word):], math.Float32bits(v))
					return withCRC(b)
				}
			}
			nan := float32(math.NaN())
			refused("with its rows", "holds its rows", data, dim, same)
			refused("another dimension", "rows of 6 values", nil, dim+1, same)
			refused("dimension 0", "rows of 6 values", nil, 0, same)
			refused("a changed code", "CRC-32", nil, dim, func(b []byte) []byte {
				b = slices.Clone(b)
				b[head+4*headWords]++
				return b
			})
			refused("cut", "CRC-32", nil, dim, func(b []byte) []byte { return b[:len(b)-1] })
			refused("cut behind the header", "checksum", nil, dim, func(b []byte) []byte { return b[:head+3] })
			// These have the checksum to match.
			refused("cut in the rows", "index of", nil, dim, func(b []byte) []byte { return withCRC(b[:head+8]) })
			refused("cut in the levels", "aligned graph of", nil, dim, func(b []byte) []byte { return withCRC(b[:len(b)-1]) })
			refused("another metric", "metric 3", nil, dim, func(b []byte) []byte {
				b = slices.Clone(b)
				b[head-8] = 3
				return withCRC(b)
			})
			refused("a step of NaN", "damaged", nil, dim, damage(0, nan))
			refused("a step below 0", "damaged", nil, dim, damage(0, -1))
			refused("a middle of infinity", "damaged", nil, dim, damage(1, float32(math.Inf(-1))))
			if metric == Cosine {
				refused("an inverse length of 0", "damaged", nil, dim, damage(3, 0))
			}
			if _, err := x.WriteTo(&again); err == nil || !strings.Contains(err.Error(), "WriteAligned") {
				t.Fatalf("WriteTo returns %v", err)
			}
		}
	}
}

// What has no score has NaN, as with float32, and a row is refused as with float32.
func TestBytesRefuses(t *testing.T) {
	nan, inf := float32(math.NaN()), float32(math.Inf(1))
	for _, metric := range []Metric{InnerProduct, L2, Cosine} {
		cfg := Config{M: 4, EfConstruction: 20, Metric: metric, Bytes: true}
		x, err := Build([]float32{1, 2, 3, 4, 5, 7}, 2, cfg)
		if err != nil {
			t.Fatal(err)
		}
		queries := [][]float32{{nan, 1}, {1, nan}, {1, inf}, {-inf, inf}}
		if metric == Cosine {
			queries = append(queries, []float32{0, 0})
		}
		for _, q := range queries {
			for _, h := range x.Search(q, 3, 3, nil) {
				if !math.IsNaN(h.Score) {
					t.Errorf("metric %d, query %v: a score of %v", metric, q, h.Score)
				}
			}
		}
		for _, row := range [][]float32{{1, nan}, {inf, 1}, {0, 0}} {
			_, err := Build(append([]float32{1, 2}, row...), 2, cfg)
			if refused := metric == Cosine || row[0] != 0; (err != nil) != refused || refused && !strings.Contains(err.Error(), "row 1") {
				t.Errorf("metric %d: Build of a row %v returns %v", metric, row, err)
			}
		}
		if _, err := Build(nil, mostBytes+1, cfg); err == nil {
			t.Errorf("Build takes rows of %d values", mostBytes+1)
		}
	}
}

// mostBytes is the most values of a row in bytes: 127*127 of each is the most that fits
// in int32.
const mostBytes = 133_144

// Rows of the most values, with the largest codes in each, have the scores of the
// definition, and ReadMutable refuses longer ones as Build does.
func TestBytesLongestRows(t *testing.T) {
	data := make([]float32, 2*mostBytes)
	for i := range mostBytes {
		data[i] = float32(1 - i%2*2)
		data[mostBytes+i] = -data[i]
	}
	for metric, want := range map[Metric]float64{InnerProduct: -mostBytes, L2: -4 * mostBytes, Cosine: -1} {
		m, err := NewMutable(mostBytes, 2, Config{M: 4, EfConstruction: 20, Metric: metric, Bytes: true})
		if err = errors.Join(err, m.InsertAll(upTo(2), data)); err != nil {
			t.Fatal(err)
		}
		hits := m.Search(data[:mostBytes], 2, 2, nil)
		if len(hits) != 2 || hits[0].ID != 0 || hits[1].ID != 1 || math.Abs(hits[1].Score-want) > 1e-6*math.Abs(want) {
			t.Errorf("metric %d: hits %v, want 0 and then 1 with the score %v", metric, hits, want)
		}
		file := saveMutable(t, m)
		if _, err := ReadMutable(bytes.NewReader(file), 1); err != nil {
			t.Error(err)
		}
		binary.LittleEndian.PutUint64(file[len(mutableMagic3)+8:], mostBytes+1)
		if _, err := ReadMutable(bytes.NewReader(withCRC(file)), 1); err == nil || !strings.Contains(err.Error(), "out of range") {
			t.Errorf("metric %d: ReadMutable of rows of %d values: %v", metric, mostBytes+1, err)
		}
	}
}

// A Mutable gives the graph of Build, returns the values that its bytes
// stand for, the same before and after a save, and its file after deletes, inserts and
// repairs is the same on every CPU and for any number of goroutines.
func TestBytesMutable(t *testing.T) {
	const rows = 2000
	all := hashVectors(rows+hashQueries, hashDim)
	for i := range all {
		all[i] *= float32(1 + i/hashDim%3)
	}
	data, queries := all[:rows*hashDim], all[rows*hashDim:]
	row := func(l int32) []float32 { return data[int(l)*hashDim:][:hashDim] }
	for metric, want := range map[Metric]string{
		InnerProduct: "06f6df021a6fd5536bf44539e32096d5cb0a84e964c9f175b46cb5504907fbdf",
		L2:           "f1a0a1b22573d66d1f37eebcd08612e8097416caa57124761750b5e82302623a",
		Cosine:       "453621e0d6c048acdaff60ab36cdd74be41697eeaa1624c41595228a63959d7e",
	} {
		for _, workers := range []int{1, 3} {
			cfg := Config{M: 16, EfConstruction: 100, Seed: 1, Workers: workers, Metric: metric, Bytes: true}
			m, err := NewMutable(hashDim, rows, cfg)
			for l := range int32(rows) {
				err = errors.Join(err, m.Insert(l, row(l)))
			}
			cfg.Workers = 1
			x, berr := Build(data, hashDim, cfg)
			if err = errors.Join(err, berr, m.Check()); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(m.x.links0, x.links0) || !slices.Equal(m.x.upper, x.upper) || !slices.Equal(asBytes(m.x.data), asBytes(x.data)) {
				t.Fatalf("metric %d: the graph is not Build's", metric)
			}
			var again []int32
			var back []float32
			for l := int32(0); l < rows; l += 3 {
				err = errors.Join(err, m.Delete(l))
				again, back = append(again, l), append(back, row(l)...)
			}
			if err = errors.Join(err, m.InsertAll(again, back), m.Check()); err != nil {
				t.Fatal(err)
			}
			file := saveMutable(t, m)
			if got := sha256Hex(file); got != want {
				t.Errorf("metric %d, %d workers: the file has the hash %s, want %s", metric, workers, got, want)
			}
			g, err := ReadMutable(bytes.NewReader(file), 1)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(saveMutable(t, g), file) {
				t.Errorf("metric %d: the index read writes another file", metric)
			}
			for l := range int32(rows) {
				a, err := m.Vector(l)
				b, gerr := g.Vector(l)
				if err = errors.Join(err, gerr); err != nil || !slices.Equal(a, b) {
					t.Fatalf("metric %d: row %d is %v, and from the file %v, %v", metric, l, a, b, err)
				}
				v := row(l)
				step := float64(slices.Max(v)-slices.Min(v)) / 254
				for j := range v {
					if math.Abs(float64(a[j]-v[j])) > .501*step {
						t.Fatalf("metric %d: value %d of row %d is %v, and was %v, with steps of %v", metric, j, l, a[j], v[j], step)
					}
				}
			}
			for i := range hashQueries {
				q := queries[i*hashDim:][:hashDim]
				if a, b := m.Search(q, rows, rows, nil), g.Search(q, rows, rows, nil); len(a) != rows || !sameBits(a, b) {
					t.Fatalf("metric %d, query %d: %v, and from the file %v", metric, i, a, b)
				}
			}
		}
	}
}

// NewMutableFrom takes an index in bytes with a config in bytes alone, and
// ReadMutable refuses a head that no row has.
func TestBytesMutableRefuses(t *testing.T) {
	data := hashVectors(20, 4)
	cfg := Config{M: 4, EfConstruction: 20, Seed: 1, Metric: Cosine}
	for _, inBytes := range []bool{false, true} {
		cfg.Bytes = inBytes
		x, err := Build(data, 4, cfg)
		if err != nil {
			t.Fatal(err)
		}
		cfg.Bytes = !inBytes
		if _, err := NewMutableFrom(x, 20, cfg); err == nil || !strings.Contains(err.Error(), "Bytes") {
			t.Errorf("an index with Bytes %v and a config with %v: %v", inBytes, !inBytes, err)
		}
	}
	if _, err := NewMutable(mostBytes+1, 1, Config{M: 4, EfConstruction: 20, Bytes: true}); err == nil {
		t.Errorf("NewMutable takes rows of %d values", mostBytes+1)
	}
	cfg.Bytes = true
	m, err := NewMutable(4, 30, cfg)
	if err = errors.Join(err, m.InsertAll(upTo(20), data)); err != nil {
		t.Fatal(err)
	}
	m.x.vec(19)[1] = float32(math.NaN())
	if _, err := ReadMutable(bytes.NewReader(saveMutable(t, m)), 1); err == nil || !strings.Contains(err.Error(), "row 19") {
		t.Errorf("a row whose middle is NaN: %v", err)
	}
}

// An index in bytes that is saved early or late in each phase of a repair comes back
// with the same rows and copies. Rows deleted once or twice are put back in both, and
// every row has links or is the copy of one that has.
func TestBytesAmidARound(t *testing.T) {
	partsOf(t, 40)
	const n, dim, capacity = 600, 8, 750
	data := hashVectors(n+100, dim)
	row := func(l int32) []float32 { return data[l*dim:][:dim] }
	for i := range int32(n + 100) {
		for j := range row(i) {
			row(i)[j] *= float32(1 + i%3)
		}
		if i%7 == 3 {
			copy(row(i), row(i-1))
		}
	}
	queries := hashVectors(n+110, dim)[(n+100)*dim:]
	for k := range 30 {
		metric, p, parts := Metric(k%3), relinking+phase(k/3%5), 1+k/15*7
		t.Run(fmt.Sprintf("metric %d, phase %d, %d parts", metric, p, parts), func(t *testing.T) {
			m, err := NewMutable(dim, capacity, Config{M: 6, EfConstruction: 32, Seed: 1, Workers: 2, Metric: metric, Bytes: true})
			err = errors.Join(err, m.InsertAll(upTo(n), data[:n*dim]))
			for l := int32(0); l < n; l += 9 { // the first 60 or so begin the round
				if err = errors.Join(err, m.Delete(l)); l%4 == 0 {
					err = errors.Join(err, m.Insert(l, row(l)), m.Delete(l))
				}
			}
			for m.round.phase != resting && m.round.phase < p {
				m.part(40)
			}
			for range parts {
				m.part(40)
			}
			if err != nil || m.round.phase != p {
				t.Fatalf("phase %d: %v", m.round.phase, err)
			}
			g, err := ReadMutable(bytes.NewReader(saveMutable(t, m)), 2)
			if err != nil {
				t.Fatal(err)
			}
			same := func(when string) (copies [2]int) {
				t.Helper()
				if !slices.Equal(m.Labels(), g.Labels()) {
					t.Fatalf("%s: the labels differ", when)
				}
				for k, x := range []*Mutable{m, g} {
					for l, i := range x.slot {
						a, err := m.Vector(l)
						b, berr := x.Vector(l)
						if err = errors.Join(err, berr); err != nil || !slices.Equal(a, b) {
							t.Fatalf("%s: label %d is %v and %v, %v", when, l, a, b, err)
						}
						links := int32(1)
						if x.x.mark(i) == isCopy {
							copies[k]++
							i = x.x.list(i, 0)[1]
						}
						if x.x.mark(i) == hasCopies {
							links++ // the first goes to a copy
						}
						if x.x.list(i, 0)[0] < links {
							t.Errorf("%s: label %d has no links in slot %d of index %d", when, l, i, k)
						}
					}
					if err := errors.Join(x.Check(), liveSearchIsExact(t, x, queries)); err != nil {
						t.Fatalf("%s: %v", when, err)
					}
				}
				return copies
			}
			if c := same("after the load"); c[0] != c[1] || c[0] < 50 {
				t.Errorf("%d copies, and %d after the load", c[0], c[1])
			}
			for _, x := range []*Mutable{m, g} {
				for l := int32(0); l < n; l += 9 {
					err = errors.Join(err, x.Insert(l, row(l)))
				}
			}
			same("with the deleted rows put back")
			for _, x := range []*Mutable{m, g} {
				err = errors.Join(err, x.InsertAll(upTo(n + 50)[n:], data[n*dim:(n+50)*dim]))
				for l := range int32(20) {
					err = errors.Join(err, x.Delete(9*l+1))
				}
				x.Repair()
			}
			if err != nil {
				t.Fatal(err)
			}
			same("after more writes and a Repair")
		})
	}
}

// Before and after a Grow a row that codes to the bytes of another is its copy, also if
// its values differ, and one with the same codes and another head is not.
func TestBytesGrowFindsCopies(t *testing.T) {
	const n, dim = 40, 16
	data := hashVectors(n, dim)
	for _, metric := range []Metric{InnerProduct, L2} {
		m, err := NewMutable(dim, n, Config{M: 4, EfConstruction: 16, Seed: 1, Metric: metric, Bytes: true})
		if err = errors.Join(err, m.InsertAll(upTo(n), data)); err != nil {
			t.Fatal(err)
		}
		high := upTo(n) // the highest levels first, since a row gets a node of its own on a higher one
		slices.SortStableFunc(high, func(a, b int32) int { return int(m.x.levels[b]) - int(m.x.levels[a]) })
		for round, first := range high[:3] {
			if err := m.Grow(m.Cap() + 4); err != nil {
				t.Fatal(err)
			}
			v := data[int(first)*dim:][:dim]
			// The values that the bytes stand for, but for the ends of the range.
			other, err := m.Vector(first)
			for j := range other {
				if v[j] == slices.Min(v) || v[j] == slices.Max(v) {
					other[j] = v[j]
				}
			}
			twice := slices.Clone(v)
			for j := range twice {
				twice[j] *= 2
			}
			label := int32(100 + 10*round)
			if err = errors.Join(err, m.Insert(label, other), m.Insert(label+1, twice), m.Check()); err != nil {
				t.Fatal(err)
			}
			if slices.Equal(other, v) || !slices.Equal(asBytes(m.x.vec(first)), asBytes(m.x.vec(m.slot[label]))) {
				t.Fatal("precondition: the values are the same, or the bytes are not")
			}
			if m.x.mark(m.slot[label]) != isCopy || m.x.mark(m.slot[label+1]) == isCopy {
				t.Errorf("metric %d, Grow %d: a row with the same bytes has the mark %d, and one of twice the length %d", metric, round, m.x.mark(m.slot[label]), m.x.mark(m.slot[label+1]))
			}
		}
	}
}
