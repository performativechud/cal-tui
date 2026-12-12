package nlp

import (
	"testing"
	"time"
)

func TestParseAllDayDateRange(t *testing.T) {
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.Local)
	r := Parse("Offsite Jan 5 - 7 all day", now, nil)
	if !r.Valid || !r.AllDay || r.Title != "Offsite" {
		t.Fatalf("result = %+v", r)
	}
	wantStart := time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local)
	wantEnd := time.Date(2027, 1, 8, 0, 0, 0, 0, time.Local)
	if !r.Start.Equal(wantStart) || !r.End.Equal(wantEnd) {
		t.Errorf("range = %s – %s, want %s – %s", r.Start, r.End, wantStart, wantEnd)
	}
}

func TestParseCompactDateRange(t *testing.T) {
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.Local)
	r := Parse("Offsite Jan 5-7 all day", now, nil)
	wantStart := time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local)
	wantEnd := time.Date(2027, 1, 8, 0, 0, 0, 0, time.Local)
	if !r.Start.Equal(wantStart) || !r.End.Equal(wantEnd) {
		t.Errorf("range = %s – %s, want %s – %s", r.Start, r.End, wantStart, wantEnd)
	}
}

func TestParseCrossMonthDateRange(t *testing.T) {
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.Local)
	r := Parse("Trip Jan 30 - Feb 2 all day", now, nil)
	wantStart := time.Date(2026, 1, 30, 0, 0, 0, 0, time.Local)
	wantEnd := time.Date(2026, 2, 3, 0, 0, 0, 0, time.Local)
	if !r.Start.Equal(wantStart) || !r.End.Equal(wantEnd) {
		t.Errorf("range = %s – %s, want %s – %s", r.Start, r.End, wantStart, wantEnd)
	}
}

func TestSingleDateStillParses(t *testing.T) {
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.Local)
	r := Parse("Lunch jan 20 12pm", now, nil)
	if !r.Valid || r.AllDay {
		t.Fatalf("result = %+v", r)
	}
	if r.Start.Day() != 20 || r.Start.Hour() != 12 {
		t.Errorf("start = %s", r.Start)
	}
}
