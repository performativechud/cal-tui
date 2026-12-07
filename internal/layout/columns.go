// Package layout computes side-by-side placement for overlapping events.
package layout

import (
	"sort"
	"time"

	"cal-tui/internal/model"
)

// Block is one occurrence placed in a column cluster.
type Block struct {
	Occ       model.Occurrence
	Col, Cols int // 0-based column, total columns in the cluster
	Lane      int // vertical lane for equal-time stacking (unused, kept for API)
}

// Columns assigns side-by-side slots for timed occurrences on one day.
// Two events overlap when start < other.End && end > other.Start; touching
// events do not overlap. The output preserves input order.
func Columns(occs []model.Occurrence) []Block {
	out := make([]Block, len(occs))
	for i, o := range occs {
		out[i].Occ = o
	}
	order := make([]int, len(occs))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		return occs[order[a]].Start.Before(occs[order[b]].Start)
	})

	for i := 0; i < len(order); {
		// Grow one cluster of transitively overlapping events.
		j := i
		clusterEnd := occs[order[i]].End
		for j < len(order) {
			o := occs[order[j]]
			if j > i && !o.Start.Before(clusterEnd) {
				break
			}
			if o.End.After(clusterEnd) {
				clusterEnd = o.End
			}
			j++
		}

		// Greedy column assignment inside the cluster.
		var colEnds []time.Time
		cols := 0
		for k := i; k < j; k++ {
			o := occs[order[k]]
			col := -1
			for c := range colEnds {
				if !colEnds[c].After(o.Start) {
					col = c
					break
				}
			}
			if col == -1 {
				colEnds = append(colEnds, o.End)
				col = len(colEnds) - 1
			} else {
				colEnds[col] = o.End
			}
			out[order[k]].Col = col
			if col+1 > cols {
				cols = col + 1
			}
		}
		for k := i; k < j; k++ {
			out[order[k]].Cols = cols
		}
		i = j
	}
	return out
}
