package hnsw

import "slices"

// Variant is the remedy on trial: 0 none, 1 fill after each selection, 2 short rows
// prune nothing, 3 fill the new node's list alone.
var Variant int

// Floor is how many links variant 4 fills a list up to if fewer are selected.
var Floor int

// fill adds the nearest of cands that the selection left out, up to limit.
func fill(sel, cands []item, limit int) []item {
	for _, c := range cands {
		if len(sel) >= limit {
			break
		}
		if !slices.ContainsFunc(sel, func(e item) bool { return e.id == c.id }) {
			sel = append(sel, c)
		}
	}
	return sel
}

// Counts returns how many distances there were, to queries and between rows.
func (m *Mutable) Counts() (nd, nb int64) { return m.x.nd, m.x.nb }

// Shape returns whether searches go along the ring, how many nodes the lists of layer 0 do not
// lead to, the mean length of these lists, and how many lists lead to slot.
func (m *Mutable) Shape(slot int32) (cut bool, lost int, mean float64, to int) {
	x := m.x
	at, queue := make([]bool, x.n), []int32{x.entry}
	at[x.entry] = true
	for h := 0; h < len(queue); h++ {
		l := x.list(queue[h], 0)
		for _, j := range l[1 : 1+l[0]] {
			if !at[j] {
				at[j] = true
				queue = append(queue, j)
			}
		}
	}
	for i := range int32(m.used()) {
		l := x.list(i, 0)
		mean += float64(l[0]) / float64(m.used())
		if slices.Contains(l[1:1+l[0]], slot) {
			to++
		}
		if !at[i] {
			lost++
		}
	}
	return x.cut.Load(), lost, mean, to
}

// Lists returns the lists of each node, on all layers.
func (m *Mutable) Lists() [][]int32 {
	out := make([][]int32, m.used())
	for i := range out {
		for layer := 0; layer <= int(m.x.levels[i]); layer++ {
			l := m.x.list(int32(i), layer)
			out[i] = append(out[i], -1)
			out[i] = append(out[i], l[1:1+l[0]]...)
		}
	}
	return out
}
