package ui

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// TestQuickAddPrefillMonthIsReal guards the "jan" format-literal bug: a
// prefill for any month must name that month, not January.
func TestQuickAddPrefillMonthIsReal(t *testing.T) {
	m := newTestModel(t)
	for _, d := range []time.Time{
		time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 7, 19, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
	} {
		qa := m.quickAddAt(d, 10*60)
		v := qa.quickAdd.Input.Value()
		want := d.Format("Jan 2")
		if !contains(v, want) {
			t.Errorf("prefill for %s = %q, want it to contain %q", d.Format("2006-01-02"), v, want)
		}
		ds := qa.quickAdd.Draft().Start
		if ds.Year() != d.Year() || ds.Month() != d.Month() || ds.Day() != d.Day() || ds.Hour() != 10 {
			t.Errorf("draft start = %s, want %s 10:00", ds, d.Format("2006-01-02"))
		}
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// TestDragPrefillSavesCorrectDay checks a drag-created event lands on the
// dragged day, not January.
func TestDragPrefillSavesCorrectDay(t *testing.T) {
	tempStore(t)
	m := newTestModel(t)
	m = press(m, "t")
	cx, cy := m.mainOrigin()
	x := cx + 12
	m = update(m, mouseAt(tea.MouseActionPress, x, cy+12))
	m = update(m, mouseAt(tea.MouseActionMotion, x, cy+18))
	m = update(m, mouseAt(tea.MouseActionRelease, x, cy+18))
	if m.modal != modalQuickAdd {
		t.Fatalf("modal = %v, want quick add", m.modal)
	}
	m.quickAdd.Input.SetValue("Deep work " + m.quickAdd.Input.Value())
	m.quickAdd.reparse()
	d := m.quickAdd.Draft()
	if !d.Valid {
		t.Fatalf("prefilled draft invalid: %q", m.quickAdd.Input.Value())
	}
	if d.Start.Month() == time.January && m.now.Month() != time.January {
		t.Errorf("draft start = %s, landed in January", d.Start)
	}
	if !sameDay(d.Start, m.cursor) {
		t.Errorf("draft start = %s, want the cursor day %s", d.Start, m.cursor)
	}
}

// TestPrefillCursorAtEnd ensures typing after a drag/double-click appends to the
// prefill tokens instead of inserting before them.
func TestPrefillCursorAtEnd(t *testing.T) {
	m := newTestModel(t)
	day := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	cases := map[string]Model{
		"range":    m.quickAddRange(day, 12*60, 13*60),
		"at":       m.quickAddAt(day, 12*60),
		"day":      m.quickAddDay(day),
		"dayRange": m.quickAddDayRange(day, day.AddDate(0, 0, 2)),
	}
	for name, got := range cases {
		if c, n := got.quickAdd.Input.Position(), len(got.quickAdd.Input.Value()); c != n {
			t.Errorf("%s cursor = %d, want end at %d (value %q)", name, c, n, got.quickAdd.Input.Value())
		}
	}
}

func sameDay(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
}
