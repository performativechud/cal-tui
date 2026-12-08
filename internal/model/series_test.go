package model

import (
	"testing"
	"time"
)

func TestExpandEventSkipsExDates(t *testing.T) {
	start := time.Date(2026, 3, 2, 9, 0, 0, 0, time.Local)
	ev := Event{ID: "ev_1", Title: "Standup", Start: start, End: start.Add(30 * time.Minute),
		Recurrence: Weekly, ExDates: []time.Time{start.AddDate(0, 0, 7)}}
	got := ExpandEvent(ev, start, start.AddDate(0, 0, 21))
	if len(got) != 2 {
		t.Fatalf("got %d occurrences, want 2", len(got))
	}
	for _, oc := range got {
		if oc.Start.Equal(start.AddDate(0, 0, 7)) {
			t.Errorf("excluded instance was expanded")
		}
	}
}

func TestRemoveSeriesDropsOverrides(t *testing.T) {
	start := time.Date(2026, 3, 2, 9, 0, 0, 0, time.Local)
	db := &DB{Events: []Event{
		{ID: "parent", Start: start, Recurrence: Weekly},
		{ID: "child", Start: start.AddDate(0, 0, 7), SeriesID: "parent"},
		{ID: "other", Start: start},
	}}
	db.RemoveSeries("parent")
	if len(db.Events) != 1 || db.Events[0].ID != "other" {
		t.Fatalf("left %v", db.Events)
	}
}
