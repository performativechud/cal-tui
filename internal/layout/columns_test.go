package layout

import (
	"testing"
	"time"

	"cal-tui/internal/model"
)

func occ(title string, hh, mm, durMin int) model.Occurrence {
	start := time.Date(2026, time.November, 20, hh, mm, 0, 0, time.Local)
	return model.Occurrence{
		Event: model.Event{Title: title},
		Start: start,
		End:   start.Add(time.Duration(durMin) * time.Minute),
	}
}

func check(t *testing.T, blocks []Block, wantCols []int, wantColsN []int) {
	t.Helper()
	if len(blocks) != len(wantCols) {
		t.Fatalf("got %d blocks, want %d", len(blocks), len(wantCols))
	}
	for i := range wantCols {
		if blocks[i].Col != wantCols[i] || blocks[i].Cols != wantColsN[i] {
			t.Errorf("block[%d] (%s) = Col %d/%d, want Col %d/%d",
				i, blocks[i].Occ.Event.Title, blocks[i].Col, blocks[i].Cols, wantCols[i], wantColsN[i])
		}
	}
}

func TestColumnsSingleEvent(t *testing.T) {
	blocks := Columns([]model.Occurrence{occ("solo", 9, 0, 60)})
	check(t, blocks, []int{0}, []int{1})
}

func TestColumnsOverlapSideBySide(t *testing.T) {
	blocks := Columns([]model.Occurrence{
		occ("a", 9, 0, 60),
		occ("b", 9, 30, 60),
	})
	check(t, blocks, []int{0, 1}, []int{2, 2})
}

func TestColumnsTouchingEventsDoNotOverlap(t *testing.T) {
	blocks := Columns([]model.Occurrence{
		occ("a", 9, 0, 60),
		occ("b", 10, 0, 60),
	})
	check(t, blocks, []int{0, 0}, []int{1, 1})
}

func TestColumnsThreeWayOverlap(t *testing.T) {
	blocks := Columns([]model.Occurrence{
		occ("a", 9, 0, 120),
		occ("b", 9, 15, 120),
		occ("c", 9, 30, 120),
	})
	check(t, blocks, []int{0, 1, 2}, []int{3, 3, 3})
}

func TestColumnsClusterIsolation(t *testing.T) {
	// Two separate clusters: a/b overlap in the morning, c/d touch in the afternoon.
	blocks := Columns([]model.Occurrence{
		occ("a", 9, 0, 60),
		occ("b", 9, 30, 60),
		occ("c", 14, 0, 60),
		occ("d", 15, 0, 60),
	})
	check(t, blocks, []int{0, 1, 0, 0}, []int{2, 2, 1, 1})
}

func TestColumnsPreservesInputOrder(t *testing.T) {
	// Input deliberately not sorted by start.
	in := []model.Occurrence{
		occ("late", 15, 0, 60),
		occ("early", 9, 0, 60),
		occ("mid", 10, 0, 60),
	}
	blocks := Columns(in)
	if len(blocks) != len(in) {
		t.Fatalf("got %d blocks, want %d", len(blocks), len(in))
	}
	for i := range in {
		if blocks[i].Occ.Event.Title != in[i].Event.Title {
			t.Errorf("block[%d] = %q, want %q", i, blocks[i].Occ.Event.Title, in[i].Event.Title)
		}
	}
}

func TestColumnsEmpty(t *testing.T) {
	blocks := Columns(nil)
	if len(blocks) != 0 {
		t.Errorf("got %d blocks, want 0", len(blocks))
	}
}

func TestColumnsReusesFreedColumn(t *testing.T) {
	// a[9,10) b[9,11) c[10,12): a frees its column for c once it ends.
	blocks := Columns([]model.Occurrence{
		occ("a", 9, 0, 60),
		occ("b", 9, 0, 120),
		occ("c", 10, 0, 120),
	})
	check(t, blocks, []int{0, 1, 0}, []int{2, 2, 2})
}
