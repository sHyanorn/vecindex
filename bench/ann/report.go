package ann

import (
	"bufio"
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// SentinelTol is the largest relative distance of the mean of a valid
// pass's sentinels from the median of its language's sentinels in the slot.
const SentinelTol = 0.05

// BatchGain is how much faster a Python comparator's batch pass must be
// than its single-query passes for the headline to use it.
const BatchGain = 1.03

// Thresholds are the recalls of the headline.
var Thresholds = []float64{0.90, 0.95}

// ReadRecords reads the records of every .jsonl file in dir, files in name
// order.
func ReadRecords(dir string) ([]Record, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	if err != nil {
		return nil, err
	}
	var out []Record
	for _, name := range files {
		f, err := os.Open(name)
		if err != nil {
			return nil, err
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(nil, 1<<24)
		for line := 1; sc.Scan(); line++ {
			var r Record
			if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
				f.Close()
				return nil, fmt.Errorf("%s:%d: %w", name, line, err)
			}
			out = append(out, r)
		}
		f.Close()
		if err := sc.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Valid reports per record whether it counts. A timed record counts when
// it ran pinned to one CPU and the mean of its sentinels lies within
// SentinelTol of the median of the sentinels of the timed records of its
// slot and language. The mean, not each sentinel: an interrupt that hits one
// sentinel weighs by its length, as it does in the pass's own time, while
// time slicing with another process, which stretches several, still fails
// (D015). Sentinels during which a Go GC cycle ended are left out of both.
// Untimed records do not count.
func Valid(recs []Record) []bool {
	type group struct{ slot, lang string }
	all := map[group][]int64{}
	for _, r := range recs {
		if r.Timed {
			all[group{r.Slot, r.Lang}] = append(all[group{r.Slot, r.Lang}], sentinels(r)...)
		}
	}
	out := make([]bool, len(recs))
	for i, r := range recs {
		s := sentinels(r)
		m := median(all[group{r.Slot, r.Lang}])
		out[i] = r.Timed && len(s) > 0 && singleCPU(r.CPUs) && math.Abs(mean(s)-m) <= SentinelTol*m // false for a NaN median
	}
	return out
}

// sentinels returns r's sentinels without those a GC cycle ended in.
func sentinels(r Record) []int64 {
	var out []int64
	for i, s := range r.SentinelNS {
		if i >= len(r.SentinelGC) || !r.SentinelGC[i] {
			out = append(out, s)
		}
	}
	return out
}

// singleCPU reports whether a Cpus_allowed_list names one CPU.
func singleCPU(list string) bool {
	return list != "" && !strings.ContainsAny(list, ",-")
}

func mean(v []int64) float64 {
	var sum float64
	for _, x := range v {
		sum += float64(x)
	}
	return sum / float64(len(v))
}

func median[T int64 | float64](v []T) float64 {
	if len(v) == 0 {
		return math.NaN()
	}
	s := slices.Clone(v)
	slices.Sort(s)
	n := len(s)
	if n%2 == 1 {
		return float64(s[n/2])
	}
	return (float64(s[n/2-1]) + float64(s[n/2])) / 2
}

type pointKey struct {
	Slot, Dataset, Impl, Mode string
	M, Ef                     int
}

// CheckResults returns an error for each timed record that searched
// another graph than an untimed pass with the same dataset,
// implementation, M and ef, or, for a deterministic implementation,
// returned other IDs than the untimed pass over its graph: a bug, which
// stops the slot. Two builds of vecindex can search a graph each, and then
// have an untimed pass each (D042).
func CheckResults(recs []Record) []error {
	untimed := map[pointKey][]Record{}
	for _, r := range recs {
		if !r.Timed {
			k := pointKey{Dataset: r.Dataset, Impl: r.Impl, M: r.M, Ef: r.Ef}
			untimed[k] = append(untimed[k], r)
		}
	}
	var errs []error
	for _, r := range recs {
		if !r.Timed {
			continue
		}
		us := untimed[pointKey{Dataset: r.Dataset, Impl: r.Impl, M: r.M, Ef: r.Ef}]
		i := slices.IndexFunc(us, func(u Record) bool { return u.Graph == r.Graph })
		name := fmt.Sprintf("%s %s M %d ef %d %s rep %d", r.Dataset, r.Impl, r.M, r.Ef, r.Mode, r.Rep)
		switch {
		case len(us) == 0:
			errs = append(errs, fmt.Errorf("%s: no untimed pass", name))
		case i < 0:
			errs = append(errs, fmt.Errorf("%s: graph %s, the untimed pass searched %s", name, r.Graph, us[0].Graph))
		case r.Deterministic && r.Results != us[i].Results:
			errs = append(errs, fmt.Errorf("%s: results differ from the untimed pass", name))
		}
	}
	return errs
}

// OneVersion returns an error if the timed passes of an implementation come
// from more than one version, whose figures Points would pool. S3 names
// vecindex's builds apart with SplitBuilds first (D018).
func OneVersion(recs []Record) error {
	seen := map[string]string{}
	for _, r := range recs {
		if !r.Timed {
			continue
		}
		if v, ok := seen[r.Impl]; ok && v != r.Version {
			return fmt.Errorf("timed passes of %s from versions %s and %s", r.Impl, v, r.Version)
		}
		seen[r.Impl] = r.Version
	}
	return nil
}

// Point is one implementation, M and ef on one dataset in one slot over its
// valid timed passes.
type Point struct {
	Slot, Dataset, Impl, Mode string
	M, Ef                     int
	Recall                    float64 // median over the passes
	QPS                       float64 // median over the passes
	QPSMin, QPSMax            float64
	P50NS, P99NS              float64 // medians over the passes
	Passes                    int
}

// Points groups the valid records into points, in the order dataset, slot,
// implementation, mode, M, ef.
func Points(recs []Record, valid []bool) []Point {
	groups := map[pointKey][]Record{}
	for i, r := range recs {
		if valid[i] {
			k := pointKey{r.Slot, r.Dataset, r.Impl, r.Mode, r.M, r.Ef}
			groups[k] = append(groups[k], r)
		}
	}
	var out []Point
	for k, rs := range groups {
		var qps, rec []float64
		var p50, p99 []int64
		for _, r := range rs {
			qps, rec = append(qps, r.QPS), append(rec, r.Recall)
			p50, p99 = append(p50, r.P50NS), append(p99, r.P99NS)
		}
		out = append(out, Point{
			Slot: k.Slot, Dataset: k.Dataset, Impl: k.Impl, Mode: k.Mode, M: k.M, Ef: k.Ef,
			Recall: median(rec), QPS: median(qps), QPSMin: slices.Min(qps), QPSMax: slices.Max(qps),
			P50NS: median(p50), P99NS: median(p99), Passes: len(rs),
		})
	}
	slices.SortFunc(out, func(a, b Point) int {
		return cmp.Or(cmp.Compare(a.Dataset, b.Dataset), cmp.Compare(a.Slot, b.Slot), cmp.Compare(a.Impl, b.Impl),
			cmp.Compare(a.Mode, b.Mode), cmp.Compare(a.M, b.M), cmp.Compare(a.Ef, b.Ef))
	})
	return out
}

// AtRecall returns the point of the largest QPS among those of dataset,
// impl and mode with recall at least r, ann-benchmarks' reading of a
// curve, and false if no point reaches r.
func AtRecall(points []Point, dataset, impl, mode string, r float64) (Point, bool) {
	var best Point
	found := false
	for _, p := range points {
		if p.Dataset == dataset && p.Impl == impl && p.Mode == mode && p.Recall >= r && (!found || p.QPS > best.QPS) {
			best, found = p, true
		}
	}
	return best, found
}

// Headline returns the point of impl that the headline uses at recall r:
// the single-query point, or the batch pass at the same M and ef when it is
// more than BatchGain times as fast.
func Headline(points []Point, dataset, impl string, r float64) (Point, bool) {
	p, ok := AtRecall(points, dataset, impl, "single", r)
	if !ok {
		return p, false
	}
	for _, b := range points {
		if b.Dataset == dataset && b.Impl == impl && b.Mode == "batch" && b.M == p.M && b.Ef == p.Ef && b.QPS > BatchGain*p.QPS {
			return b, true
		}
	}
	return p, true
}

// Ratio is a's median QPS over b's, with the range over their passes.
func Ratio(a, b Point) (mid, lo, hi float64) {
	return a.QPS / b.QPS, a.QPSMin / b.QPSMax, a.QPSMax / b.QPSMin
}

// Section is one dataset in one slot. Figures from different slots are not
// compared, so a dataset timed in more than one slot has a section per slot,
// named with the slot; otherwise Name and Base are the dataset's name.
type Section struct {
	Dataset, Slot string
	Name          string // heading: the dataset, or "<dataset>, slot <slot>"
	Base          string // file name of the curve without .svg
}

// Sections returns the sections of the points, by dataset and slot.
func Sections(points []Point) []Section {
	slots := map[string][]string{}
	for _, p := range points {
		if !slices.Contains(slots[p.Dataset], p.Slot) {
			slots[p.Dataset] = append(slots[p.Dataset], p.Slot)
		}
	}
	var out []Section
	for _, ds := range slices.Sorted(maps.Keys(slots)) {
		ss := slices.Sorted(slices.Values(slots[ds]))
		for _, slot := range ss {
			s := Section{Dataset: ds, Slot: slot, Name: ds, Base: ds}
			if len(ss) > 1 {
				s.Name, s.Base = ds+", slot "+slot, ds+"-"+slot
			}
			out = append(out, s)
		}
	}
	return out
}

// Of returns the points of the section.
func (s Section) Of(points []Point) []Point {
	var out []Point
	for _, p := range points {
		if p.Dataset == s.Dataset && p.Slot == s.Slot {
			out = append(out, p)
		}
	}
	return out
}

// IsVecindex reports whether impl is vecindex or one of its builds.
func IsVecindex(impl string) bool { return impl == Vecindex || strings.HasPrefix(impl, Vecindex+"-") }

// Tables writes Markdown tables of the points: per section every point,
// then the QPS at each threshold and each vecindex build's ratio to hnswlib.
func Tables(points []Point) string {
	var b strings.Builder
	sections := Sections(points)
	for _, s := range sections {
		fmt.Fprintf(&b, "#### %s\n\n", s.Name)
		b.WriteString("| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |\n")
		b.WriteString("|---|---|---|---|---|---|---|---|---|---|\n")
		for _, p := range s.Of(points) {
			fmt.Fprintf(&b, "| %s | %s | %d | %d | %.4f | %.0f | %.0f to %.0f | %.1f | %.1f | %d |\n",
				p.Impl, p.Mode, p.M, p.Ef, p.Recall, p.QPS, p.QPSMin, p.QPSMax, p.P50NS/1e3, p.P99NS/1e3, p.Passes)
		}
		b.WriteString("\n")
	}
	b.WriteString("#### QPS at recall\n\n")
	b.WriteString("| Dataset | Implementation |")
	for _, r := range Thresholds {
		fmt.Fprintf(&b, " QPS at %.2f |", r)
	}
	b.WriteString("\n|---|---|" + strings.Repeat("---|", len(Thresholds)) + "\n")
	for _, s := range sections {
		pts := s.Of(points)
		impls := uniq(pts, func(p Point) string { return p.Impl })
		for _, impl := range impls {
			fmt.Fprintf(&b, "| %s | %s |", s.Name, impl)
			for _, r := range Thresholds {
				if p, ok := Headline(pts, s.Dataset, impl, r); ok {
					fmt.Fprintf(&b, " %.0f (%s, M %d, ef %d) |", p.QPS, p.Mode, p.M, p.Ef)
				} else {
					b.WriteString(" not reached |")
				}
			}
			b.WriteString("\n")
		}
		vs := slices.DeleteFunc(slices.Clone(impls), func(impl string) bool { return !IsVecindex(impl) })
		if len(vs) == 0 {
			vs = []string{Vecindex}
		}
		for _, v := range vs {
			fmt.Fprintf(&b, "| %s | %s / hnswlib |", s.Name, v)
			for _, r := range Thresholds {
				vp, okv := Headline(pts, s.Dataset, v, r)
				hp, okh := Headline(pts, s.Dataset, "hnswlib", r)
				if okv && okh {
					mid, lo, hi := Ratio(vp, hp)
					fmt.Fprintf(&b, " %.2f (%.2f to %.2f) |", mid, lo, hi)
				} else {
					b.WriteString(" not reached |")
				}
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}

func uniq(points []Point, key func(Point) string) []string {
	var out []string
	for _, p := range points {
		if k := key(p); k != "" && !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

// Frontier returns the points of one series that no other point beats in
// both recall and QPS, by recall ascending.
func Frontier(series []Point) []Point {
	s := slices.Clone(series)
	slices.SortFunc(s, func(a, b Point) int { return cmp.Or(cmp.Compare(b.Recall, a.Recall), cmp.Compare(b.QPS, a.QPS)) })
	var out []Point
	for _, p := range s {
		if len(out) == 0 || p.QPS > out[len(out)-1].QPS {
			out = append(out, p)
		}
	}
	slices.Reverse(out)
	return out
}

var implColor = map[string]string{
	Vecindex: "#1f77b4", "hnswlib": "#d62728", "faiss": "#2ca02c", Coder: "#9467bd",
}

// moreColors go, in order, to the implementations implColor does not name,
// such as S3's builds of vecindex.
var moreColors = []string{"#ff7f0e", "#8c564b", "#17becf", "#e377c2", "#7f7f7f", "#bcbd22"}

// SVG draws dataset's single-query curves: per implementation the frontier
// of its points over both M, recall on x, QPS on a log scale on y.
func SVG(points []Point, dataset string) string {
	const w, h, left, right, top, bottom = 640, 420, 70, 150, 20, 50
	var pts []Point
	for _, p := range points {
		if p.Dataset == dataset && p.Mode == "single" {
			pts = append(pts, p)
		}
	}
	if len(pts) == 0 {
		return ""
	}
	minR := 1.0
	minQ, maxQ := math.Inf(1), math.Inf(-1)
	for _, p := range pts {
		minR, minQ, maxQ = min(minR, p.Recall), min(minQ, p.QPS), max(maxQ, p.QPS)
	}
	x0 := min(math.Floor(minR*10)/10, 0.9)
	y0, y1 := math.Floor(math.Log10(minQ)), math.Ceil(math.Log10(maxQ))
	if y1 == y0 {
		y1++
	}
	x := func(r float64) float64 { return left + (r-x0)/(1-x0)*(w-left-right) }
	y := func(q float64) float64 { return h - bottom - (math.Log10(q)-y0)/(y1-y0)*(h-top-bottom) }
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 %d %d\" font-family=\"sans-serif\" font-size=\"12\">\n", w, h)
	fmt.Fprintf(&b, "<rect width=\"%d\" height=\"%d\" fill=\"#fff\"/>\n", w, h)
	for r := x0; r <= 1.0001; r += 0.1 {
		fmt.Fprintf(&b, "<line x1=\"%.1f\" y1=\"%d\" x2=\"%.1f\" y2=\"%d\" stroke=\"#ddd\"/><text x=\"%.1f\" y=\"%d\" text-anchor=\"middle\">%.1f</text>\n",
			x(r), top, x(r), h-bottom, x(r), h-bottom+16, r)
	}
	for e := y0; e <= y1; e++ {
		q := math.Pow(10, e)
		fmt.Fprintf(&b, "<line x1=\"%d\" y1=\"%.1f\" x2=\"%d\" y2=\"%.1f\" stroke=\"#ddd\"/><text x=\"%d\" y=\"%.1f\" text-anchor=\"end\">%.0f</text>\n",
			left, y(q), w-right, y(q), left-6, y(q)+4, q)
	}
	fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" text-anchor=\"middle\">Recall@10</text>\n", (left+w-right)/2, h-12)
	fmt.Fprintf(&b, "<text x=\"16\" y=\"%d\" text-anchor=\"middle\" transform=\"rotate(-90 16 %d)\">Queries per second, one thread</text>\n", (top+h-bottom)/2, (top+h-bottom)/2)
	more := 0
	for i, impl := range uniq(pts, func(p Point) string { return p.Impl }) {
		var series []Point
		for _, p := range pts {
			if p.Impl == impl {
				series = append(series, p)
			}
		}
		color, ok := implColor[impl]
		if !ok {
			color = moreColors[more%len(moreColors)]
			more++
		}
		var line []string
		for _, p := range Frontier(series) {
			line = append(line, fmt.Sprintf("%.1f,%.1f", x(p.Recall), y(p.QPS)))
		}
		fmt.Fprintf(&b, "<polyline fill=\"none\" stroke=\"%s\" stroke-width=\"2\" points=\"%s\"/>\n", color, strings.Join(line, " "))
		for _, p := range Frontier(series) {
			fmt.Fprintf(&b, "<circle cx=\"%.1f\" cy=\"%.1f\" r=\"3\" fill=\"%s\"/>\n", x(p.Recall), y(p.QPS), color)
		}
		ly := top + 10 + 20*i
		fmt.Fprintf(&b, "<line x1=\"%d\" y1=\"%d\" x2=\"%d\" y2=\"%d\" stroke=\"%s\" stroke-width=\"2\"/><text x=\"%d\" y=\"%d\">%s</text>\n",
			w-right+10, ly, w-right+30, ly, color, w-right+36, ly+4, impl)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
