package store

import (
	"strings"
	"testing"
	"time"

	"cal-tui/internal/model"
)

func TestParseTZIDConvertsToLocalInstant(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("no tzdata")
	}
	ics := "BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nUID:ev_1\r\n" +
		"DTSTART;TZID=America/New_York:20260310T090000\r\n" +
		"DTEND;TZID=America/New_York:20260310T100000\r\n" +
		"SUMMARY:Call\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
	evs, _ := parseICS(ics)
	if len(evs) != 1 {
		t.Fatalf("got %d events", len(evs))
	}
	want := time.Date(2026, 3, 10, 9, 0, 0, 0, ny)
	if !evs[0].Start.Equal(want) {
		t.Errorf("Start = %s, want instant %s", evs[0].Start, want)
	}
	if evs[0].TZID != "America/New_York" {
		t.Errorf("TZID = %q", evs[0].TZID)
	}
}

func TestParseUTCConvertsToLocalInstant(t *testing.T) {
	ics := "BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nUID:ev_1\r\n" +
		"DTSTART:20260310T140000Z\r\nSUMMARY:Call\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
	evs, _ := parseICS(ics)
	want := time.Date(2026, 3, 10, 14, 0, 0, 0, time.UTC)
	if !evs[0].Start.Equal(want) {
		t.Errorf("Start = %s, want instant %s", evs[0].Start, want)
	}
}

func TestTZIDRoundTrip(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("no tzdata")
	}
	db := &model.DB{
		Calendars: []model.Calendar{{Name: "Work", Slot: "blue", Visible: true}},
		Events: []model.Event{{
			ID: "ev_1", Title: "Call", Calendar: "Work",
			Start: time.Date(2026, 3, 10, 9, 0, 0, 0, ny),
			End:   time.Date(2026, 3, 10, 10, 0, 0, 0, ny),
			TZID:  "America/New_York",
		}},
	}
	text := renderICS(db)
	if strings.Contains(text, "TZID=") {
		t.Errorf("export still uses TZID, needs a VTIMEZONE block:\n%s", text)
	}
	if !strings.Contains(text, "DTSTART:20260310T130000Z") {
		t.Errorf("DTSTART is not UTC:\n%s", text)
	}
	evs, _ := parseICS(text)
	if len(evs) != 1 {
		t.Fatalf("got %d events", len(evs))
	}
	if !evs[0].Start.Equal(db.Events[0].Start) {
		t.Errorf("Start round trip = %s, want %s", evs[0].Start, db.Events[0].Start)
	}
}

func TestSameUIDOverrideGetsOwnId(t *testing.T) {
	ics := "BEGIN:VCALENDAR\r\n" +
		"BEGIN:VEVENT\r\nUID:shared\r\nDTSTART:20260310T090000Z\r\nRRULE:FREQ=WEEKLY\r\nSUMMARY:Base\r\nEND:VEVENT\r\n" +
		"BEGIN:VEVENT\r\nUID:shared\r\nRECURRENCE-ID:20260317T090000Z\r\nDTSTART:20260317T110000Z\r\nSUMMARY:Moved\r\nEND:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
	evs, _ := parseICS(ics)
	if len(evs) != 2 {
		t.Fatalf("got %d events", len(evs))
	}
	var override model.Event
	for _, ev := range evs {
		if ev.Title == "Moved" {
			override = ev
		}
	}
	if override.ID == "" || override.ID == "shared" {
		t.Errorf("override id = %q, want a distinct id", override.ID)
	}
	if override.SeriesID != "shared" {
		t.Errorf("SeriesID = %q, want shared", override.SeriesID)
	}
}

func containsTime(list []time.Time, want time.Time) bool {
	for _, t := range list {
		if t.Equal(want) {
			return true
		}
	}
	return false
}

func TestExceptionAndOverrideRoundTrip(t *testing.T) {
	base := time.Date(2026, 3, 2, 9, 0, 0, 0, time.Local)
	parent := model.Event{ID: "ev_p", Title: "Standup", Calendar: "Work",
		Start: base, End: base.Add(30 * time.Minute), Recurrence: model.Weekly,
		ExDates: []time.Time{base.AddDate(0, 0, 7)}}
	moved := base.AddDate(0, 0, 14).Add(2 * time.Hour)
	child := model.Event{ID: "ev_c", Title: "Standup (moved)", Calendar: "Work",
		Start: moved, End: moved.Add(30 * time.Minute), SeriesID: "ev_p",
		RecurrenceID: base.AddDate(0, 0, 14)}
	db := &model.DB{
		Calendars: []model.Calendar{{Name: "Work", Slot: "blue", Visible: true}},
		Events:    []model.Event{parent, child},
	}
	evs, _ := parseICS(renderICS(db))
	if len(evs) != 2 {
		t.Fatalf("got %d events", len(evs))
	}
	var gotParent, gotChild model.Event
	for _, ev := range evs {
		if ev.ID == "ev_p" {
			gotParent = ev
		} else {
			gotChild = ev
		}
	}
	// The explicit EXDATE and the override's original slot are both excluded.
	if len(gotParent.ExDates) != 2 ||
		!containsTime(gotParent.ExDates, parent.ExDates[0]) ||
		!containsTime(gotParent.ExDates, base.AddDate(0, 0, 14)) {
		t.Errorf("ExDates round trip = %v", gotParent.ExDates)
	}
	if gotChild.SeriesID != "ev_p" || !gotChild.RecurrenceID.Equal(base.AddDate(0, 0, 14)) {
		t.Errorf("override round trip = series %q, recurrence-id %s", gotChild.SeriesID, gotChild.RecurrenceID)
	}
}
