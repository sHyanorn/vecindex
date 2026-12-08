package ann

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

// S3Build is one build of vecindex timed in S3 (D018): its label, the commit
// of the library it was built from, as its records give their version, and
// the SHA-256 of its annbench binary.
type S3Build struct{ Label, Commit, Binary string }

// Impl is the name the build's timed passes are reported under.
func (b S3Build) Impl() string { return Vecindex + "-" + b.Label }

// ReadBuilds reads a builds file: per line a label, a commit and a SHA-256,
// separated by tabs, each build after the one its change is judged against.
func ReadBuilds(path string) ([]S3Build, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []S3Build
	for i, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 3 || f[0] == "" || f[1] == "" || f[2] == "" {
			return nil, fmt.Errorf("%s:%d: want a label, a commit and a SHA-256, got %q", path, i+1, line)
		}
		for _, b := range out {
			if b.Label == f[0] || b.Commit == f[1] {
				return nil, fmt.Errorf("%s:%d: label %s or commit %s repeats", path, i+1, f[0], f[1])
			}
		}
		out = append(out, S3Build{f[0], f[1], f[2]})
	}
	if len(out) < 2 {
		return nil, fmt.Errorf("%s: %d builds, want at least two", path, len(out))
	}
	return out, nil
}

// SplitBuilds names each timed vecindex record after its build, found by
// its version; a version that is no build's commit is an error.
func SplitBuilds(recs []Record, builds []S3Build) error {
	for i, r := range recs {
		if !r.Timed || r.Impl != Vecindex {
			continue
		}
		j := slices.IndexFunc(builds, func(b S3Build) bool { return b.Commit == r.Version })
		if j < 0 {
			return fmt.Errorf("%s vecindex M %d ef %d rep %d: version %s is no build's commit", r.Dataset, r.M, r.Ef, r.Rep, r.Version)
		}
		recs[i].Impl = builds[j].Impl()
	}
	return nil
}

// D018's rule, fixed before S3's first timed pass, for change Ck, build Bk
// against Bk−1.
const (
	MinValid    = 2    // valid passes each build needs at a point for it to count
	MinMedianR  = 1.03 // least median r over the counted points
	MinDatasetR = 1.00 // least median r of any dataset
	// At least two thirds of the counted points must be separated.
)

// ChangePoint is one dataset, M and ef in one slot, at which either build
// of a change ran a timed single-query pass.
type ChangePoint struct {
	Slot, Dataset string
	M, Ef         int
	Before, After Point   // Passes 0 where the build has no valid pass
	Counted       bool    // both builds have at least MinValid valid passes
	R             float64 // After's median QPS over Before's, where counted
	Separated     bool    // After's slowest valid pass beats Before's fastest
}

// DatasetR is the median r over a dataset's counted points.
type DatasetR struct {
	Dataset string
	R       float64
}

// Change is a change judged by D018's rule.
type Change struct {
	Name               string // C1 for B1 against B0, and so on
	Before, After      S3Build
	Points             []ChangePoint
	Counted, Separated int
	MedianR            float64 // over the counted points; NaN without any
	Datasets           []DatasetR
	Short              []string // datasets with under half their points counted
	Status             string   // accepted, rejected or pending
	Reason             string   // why, where the figures do not say
}

// Judge applies D018's rule to every build against the one before it, from
// the timed records, split by SplitBuilds, and their points.
func Judge(recs []Record, points []Point, builds []S3Build) []Change {
	byKey := map[pointKey]Point{}
	for _, p := range points {
		byKey[pointKey{p.Slot, p.Dataset, p.Impl, p.Mode, p.M, p.Ef}] = p
	}
	var changes []Change
	for k := 1; k < len(builds); k++ {
		c := Change{Name: fmt.Sprintf("C%d", k), Before: builds[k-1], After: builds[k]}
		seen := map[pointKey]bool{}
		for _, r := range recs {
			if !r.Timed || r.Mode != "single" || (r.Impl != c.Before.Impl() && r.Impl != c.After.Impl()) {
				continue
			}
			key := pointKey{Slot: r.Slot, Dataset: r.Dataset, Mode: "single", M: r.M, Ef: r.Ef}
			if seen[key] {
				continue
			}
			seen[key] = true
			p := ChangePoint{Slot: r.Slot, Dataset: r.Dataset, M: r.M, Ef: r.Ef}
			key.Impl = c.Before.Impl()
			p.Before = byKey[key]
			key.Impl = c.After.Impl()
			p.After = byKey[key]
			if p.Before.Passes >= MinValid && p.After.Passes >= MinValid {
				p.Counted, p.R, p.Separated = true, p.After.QPS/p.Before.QPS, p.After.QPSMin > p.Before.QPSMax
			}
			c.Points = append(c.Points, p)
		}
		slices.SortFunc(c.Points, func(a, b ChangePoint) int {
			return cmp.Or(cmp.Compare(a.Dataset, b.Dataset), cmp.Compare(a.Slot, b.Slot), cmp.Compare(a.M, b.M), cmp.Compare(a.Ef, b.Ef))
		})
		var rs []float64
		perDataset := map[string][]float64{}
		total := map[string]int{}
		slots := map[string]map[string]bool{}
		for _, p := range c.Points {
			total[p.Dataset]++
			if slots[p.Dataset] == nil {
				slots[p.Dataset] = map[string]bool{}
			}
			slots[p.Dataset][p.Slot] = true
			if p.Counted {
				rs = append(rs, p.R)
				perDataset[p.Dataset] = append(perDataset[p.Dataset], p.R)
				if p.Separated {
					c.Separated++
				}
			}
		}
		c.Counted, c.MedianR = len(rs), median(rs)
		datasetsOK := true
		for _, ds := range slices.Sorted(maps.Keys(total)) {
			if len(perDataset[ds]) > 0 {
				r := median(perDataset[ds])
				c.Datasets = append(c.Datasets, DatasetR{ds, r})
				datasetsOK = datasetsOK && r >= MinDatasetR
			}
			if 2*len(perDataset[ds]) < total[ds] {
				c.Short = append(c.Short, ds)
				if len(slots[ds]) == 1 {
					c.Status, c.Reason = "pending", ds+" runs in its slot once more (rule 4)"
				}
			}
		}
		prev := ""
		if k > 1 {
			prev = changes[k-2].Status
		}
		switch {
		case prev == "rejected":
			c.Status, c.Reason = "rejected", fmt.Sprintf("since %s is: %s is measured on it only (rule 4)", changes[k-2].Name, c.Name)
		case c.Status == "pending":
		case prev == "pending":
			c.Status, c.Reason = "pending", fmt.Sprintf("until %s is decided: %s is measured on it only (rule 4)", changes[k-2].Name, c.Name)
		case c.Counted > 0 && c.MedianR >= MinMedianR && 3*c.Separated >= 2*c.Counted && datasetsOK:
			c.Status = "accepted"
		default:
			c.Status = "rejected"
		}
		changes = append(changes, c)
	}
	return changes
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// Summary states the rule's figures for c and its outcome.
func (c Change) Summary() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s, %s against %s: %d of %d points counted; ", c.Name, c.After.Label, c.Before.Label, c.Counted, len(c.Points))
	if c.Counted == 0 {
		b.WriteString("no median r; ")
	} else {
		fmt.Fprintf(&b, "median r %.3f (at least %.2f: %s); %d of %d separated (at least two thirds: %s); median r per dataset",
			c.MedianR, MinMedianR, yesNo(c.MedianR >= MinMedianR), c.Separated, c.Counted, yesNo(3*c.Separated >= 2*c.Counted))
		low := false
		for i, d := range c.Datasets {
			sep := ","
			if i == 0 {
				sep = ""
			}
			fmt.Fprintf(&b, "%s %s %.3f", sep, d.Dataset, d.R)
			low = low || d.R < MinDatasetR
		}
		fmt.Fprintf(&b, " (none below %.2f: %s); ", MinDatasetR, yesNo(!low))
	}
	short := "none"
	if len(c.Short) > 0 {
		short = strings.Join(c.Short, ", ")
	}
	fmt.Fprintf(&b, "under half of their points counted: %s. Outcome: %s", short, c.Status)
	if c.Reason != "" {
		b.WriteString(", " + c.Reason)
	}
	return b.String() + "."
}

func passQPS(p Point) string {
	if p.Passes == 0 {
		return "none"
	}
	return fmt.Sprintf("%.0f", p.QPS)
}

// S3Tables writes the builds, each change's points and the outcome of
// D018's rule for each change.
func S3Tables(builds []S3Build, changes []Change) string {
	var b strings.Builder
	b.WriteString("\n#### Builds\n\n| Build | vecindex commit | SHA-256 of its annbench |\n|---|---|---|\n")
	for _, bd := range builds {
		fmt.Fprintf(&b, "| %s | %s | %s |\n", bd.Label, bd.Commit, bd.Binary)
	}
	for _, c := range changes {
		fmt.Fprintf(&b, "\n#### %s: %s against %s\n\n", c.Name, c.After.Label, c.Before.Label)
		fmt.Fprintf(&b, "| Dataset | Slot | M | ef | %s QPS | %s QPS | Valid passes | r | Separated |\n", c.Before.Label, c.After.Label)
		b.WriteString("|---|---|---|---|---|---|---|---|---|\n")
		for _, p := range c.Points {
			r, sep := "not counted", ""
			if p.Counted {
				r, sep = fmt.Sprintf("%.3f", p.R), yesNo(p.Separated)
			}
			fmt.Fprintf(&b, "| %s | %s | %d | %d | %s | %s | %d, %d | %s | %s |\n",
				p.Dataset, p.Slot, p.M, p.Ef, passQPS(p.Before), passQPS(p.After), p.Before.Passes, p.After.Passes, r, sep)
		}
		b.WriteString("\n" + c.Summary() + "\n")
	}
	return b.String()
}
