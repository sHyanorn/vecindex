package hnsw

import (
	"fmt"
	"math"
	"slices"
	"unsafe"

	"github.com/sHyanorn/vecindex/vec"
)

// With Config.Bytes a row is kept in one byte a value (D072, D075): a code c from
// -127 to 127 for each, which stands for mid + step*c, in 255 steps from the
// smallest to the largest value of the row. The codes lie four to a word in the
// []float32 that holds the rows, so that what copies, grows and saves rows is the
// same for both kinds. Before them each row has a head of headWords words.
const headWords = 4

type head struct {
	step, mid float32
	sum       int32 // of the codes
	last      int32 // the sum of their squares, or for Cosine the bits of the inverse of the row's length
}

// headOf returns the head of the coded row that begins at first.
func headOf(first *float32) *head { return (*head)(unsafe.Pointer(first)) }

func (g *head) inverse() float32 { return math.Float32frombits(uint32(g.last)) }

// maxBytesDim is the most values for which the sum of the squares fits in int32.
const maxBytesDim = math.MaxInt32 / (127 * 127)

// width returns how many values of x.data a row takes.
func (x *Index) width() int {
	if x.bytes {
		return headWords + (x.dim+3)/4
	}
	return x.dim
}

// asBytes returns words as the bytes that they hold.
func asBytes(words []float32) []int8 {
	return unsafe.Slice((*int8)(unsafe.Pointer(unsafe.SliceData(words))), 4*len(words))
}

// codes returns the codes of a row, and zeros up to the end of its last word.
func codes(row []float32) []int8 { return asBytes(row[headWords:]) }

// encode writes v into row, of width words. A v with a NaN or an infinite value
// gives a row whose distances are NaN.
func (x *Index) encode(v, row []float32) {
	clear(row)
	g := headOf(&row[0])
	// A float64 holds the sum of the squares of any finite values. Dot32 would run on
	// AVX-512, which lowers the clock for the search that follows, all of it in AVX2.
	if n := vec.Dot(v, v); n-n != 0 {
		*g = head{step: float32(math.NaN()), mid: float32(math.NaN())}
		return
	}
	lo, hi := v[0], v[0]
	for _, a := range v { // min and max take several times as long
		if a < lo {
			lo = a
		}
		if a > hi {
			hi = a
		}
	}
	step, mid := float32((float64(hi)-float64(lo))/254), float32((float64(lo)+float64(hi))/2+0) // makes 0 of -0
	var sum, squares int32
	if step > 0 {
		per := 1 / float64(step)
		for j := 0; j < len(v); j += 4 {
			// Shifted into a word, so that the words are the same on every CPU.
			var word uint32
			for k, a := range v[j:min(j+4, len(v))] {
				c := int32(math.RoundToEven(float64((float64(a) - float64(mid)) * per)))
				c = min(max(c, -127), 127) // step is rounded
				word |= uint32(uint8(c)) << (8 * k)
				sum += c
				squares += c * c
			}
			row[headWords+j/4] = math.Float32frombits(word)
		}
	}
	*g = head{step, mid, sum, squares}
	if x.metric == Cosine {
		h := newScorer(g, x.dim, InnerProduct)
		g.last = int32(math.Float32bits(float32(1 / math.Sqrt(h.product(g, float64(squares))))))
	}
}

// encodeAll makes x.data the coded rows of data, which checkRows has passed.
func (x *Index) encodeAll(data []float32) error {
	w := x.width()
	x.data = make([]float32, x.n*w)
	for i := range x.n {
		v := data[i*x.dim:][:x.dim]
		if x.metric == Cosine {
			if _, err := inverseLength(v); err != nil {
				return fmt.Errorf("hnsw: row %d %w", i, err)
			}
		}
		x.encode(v, x.data[i*w:][:w])
	}
	return nil
}

// decode returns the values that a row stands for.
func (x *Index) decode(row []float32) []float32 {
	v, g := make([]float32, x.dim), headOf(&row[0])
	for j := range v {
		c := int8(math.Float32bits(row[headWords+j/4]) >> (j % 4 * 8))
		a := float64(g.mid) + float64(float64(g.step)*float64(c))
		v[j] = float32(min(max(a, -math.MaxFloat32), math.MaxFloat32))
	}
	return v
}

// kept returns v as the index keeps it.
func (x *Index) kept(s *searcher, v []float32) []float32 {
	if !x.bytes {
		return v
	}
	s.row = slices.Grow(s.row[:0], x.width())[:x.width()]
	x.encode(v, s.row)
	return s.row
}

// asQuery returns a coded row as dist takes it: with zeros for its head, so that a
// product with a whole row leaves that row's head out, and its head behind it.
func (x *Index) asQuery(s *searcher, row []float32) []float32 {
	s.q = append(append(s.q[:0], row...), row[:headWords]...)
	clear(s.q[:headWords])
	return s.q
}

// scorer scores rows against the one whose head it was made of. Each product that is
// not exact is converted, so that no CPU fuses it with an addition (D004).
type scorer struct {
	step, mid, inv, dim float64
	all                 float64 // the sum of the values
	self                float64 // for L2 what square returns for the row itself
}

func newScorer(g *head, dim int, metric Metric) scorer {
	h := scorer{step: float64(g.step), mid: float64(g.mid), inv: float64(g.inverse()), dim: float64(dim)}
	h.all = float64(h.step*float64(g.sum)) + float64(h.dim*h.mid)
	if metric == L2 {
		h.self = h.square(g, float64(g.last))
	}
	return h
}

// product is the inner product of h's row and g's, whose codes have the product p.
func (h *scorer) product(g *head, p float64) float64 {
	return float64(float64(g.step)*(float64(h.step*p)+float64(h.mid*float64(g.sum)))) + float64(float64(g.mid)*h.all)
}

// square is the squared distance of h's row and g's but for the squared length of h's.
func (h *scorer) square(g *head, p float64) float64 {
	step, mid := float64(g.step), float64(g.mid)
	return float64(step*(float64(step*float64(g.last))+2*(float64((mid-h.mid)*float64(g.sum))-float64(h.step*p)))) + float64(mid*(float64(h.dim*mid)-2*h.all))
}

// score writes into out the scores by metric of the rows ids of rows, of w words each,
// where sums holds the products of their codes with those of h's row.
func (h *scorer) score(rows []float32, w int, ids, sums []int32, metric Metric, out []float32) {
	sums, out = sums[:len(ids)], out[:len(ids)]
	for k, id := range ids {
		g, p := headOf(&rows[int(id)*w]), float64(sums[k])
		switch metric {
		case L2:
			d := h.square(g, p) - h.self // 0 for equal rows
			if d < 0 {
				d = 0
			}
			out[k] = -float32(d)
		case Cosine:
			out[k] = float32(float64(h.product(g, p)*h.inv) * float64(g.inverse()))
		default:
			out[k] = float32(h.product(g, p))
		}
	}
}

// byteDots is dots over coded rows.
func (x *Index) byteDots(q []float32, ids, sums []int32, out []float32) {
	w, rows := x.width(), x.usedRows()
	vec.DotBytesRows(asBytes(q[:w]), asBytes(rows), ids, sums)
	h := newScorer(headOf(&q[w]), x.dim, x.metric)
	h.score(rows, w, ids, sums, x.metric, out)
}

// byteDist is dist over coded rows.
func (x *Index) byteDist(q []float32, i int32) float32 {
	var sum [1]int32
	var dot [1]float32
	x.byteDots(q, []int32{i}, sum[:], dot[:])
	return -dot[0]
}

// byteBetween is the distance of the coded rows i and j by metric.
func (x *Index) byteBetween(i, j int32, metric Metric) float32 {
	a := x.vec(i)
	h := newScorer(headOf(&a[0]), x.dim, metric)
	var dot [1]float32
	h.score(x.data, len(a), []int32{j}, []int32{vec.DotBytes(codes(a), codes(x.vec(j)))}, metric, dot[:])
	return -dot[0]
}

// byteEqual is equal over coded rows. For Cosine the codes are the same and what
// they stand for, scaled to unit length, but for its rounding.
func (x *Index) byteEqual(i, j int32) bool {
	a, b := x.vec(i), x.vec(j)
	if x.metric != Cosine {
		return slices.Equal(asBytes(a), asBytes(b))
	}
	g, h := headOf(&a[0]), headOf(&b[0])
	step, mid := float64(g.step)*float64(g.inverse()), float64(g.mid)*float64(g.inverse())
	return slices.Equal(codes(a), codes(b)) &&
		math.Abs(step-float64(h.step)*float64(h.inverse())) <= 5e-7*step &&
		math.Abs(mid-float64(h.mid)*float64(h.inverse())) <= 5e-7*(float64(127*step)+math.Abs(mid))
}

// byteHash hashes a coded row for bucket. For Cosine it takes the codes and what the
// head is after the row is scaled to unit length, in steps as bucket has them.
func byteHash(row []float32, metric Metric) (h uint64) {
	add := func(b uint32) { h = (h ^ uint64(b)) * 0x9e3779b97f4a7c15 }
	if metric == Cosine {
		g := headOf(&row[0])
		add(uint32(int32(float32(g.step*g.inverse()) * 4096)))
		add(uint32(int32(float32(g.mid*g.inverse()) * 4096)))
		row = row[headWords:]
	}
	for _, v := range row {
		add(math.Float32bits(v))
	}
	return h
}

// checkBytes returns an error if the head of a row in x.data is not one that encode
// makes: its distances could be NaN, which no search can order.
func (x *Index) checkBytes(rows int) error {
	for i := range int32(rows) {
		g := headOf(&x.vec(i)[0])
		if !(g.step >= 0 && g.step <= math.MaxFloat32) || !(math.Abs(float64(g.mid)) <= math.MaxFloat32) ||
			x.metric == Cosine && !(g.inverse() > 0 && g.inverse() <= math.MaxFloat32) {
			return fmt.Errorf("hnsw: row %d of one byte a value is damaged", i)
		}
	}
	return nil
}
