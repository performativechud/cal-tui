package store

import (
	"testing"
	"time"

	"cal-tui/internal/model"
)

func TestParseICSAllDayValueDate(t *testing.T) {
	text := `BEGIN:VCALENDAR
BEGIN:VEVENT
UID:g1
SUMMARY:Conference
DTSTART;VALUE=DATE:20260605
DTEND;VALUE=DATE:20260608
DESCRIPTION:Room 4, bring badge
ATTENDEE:mailto:a@example.com
END:VEVENT
END:VCALENDAR`
	evs, _ := parseICS(text)
	if len(evs) != 1 {
		t.Fatalf("events = %d, want 1", len(evs))
	}
	ev := evs[0]
	wantStart := time.Date(2026, 6, 5, 0, 0, 0, 0, time.Local)
	wantEnd := time.Date(2026, 6, 8, 0, 0, 0, 0, time.Local)
	if !ev.AllDay || !ev.Start.Equal(wantStart) || !ev.End.Equal(wantEnd) {
		t.Errorf("event = %+v, want all-day %s – %s", ev, wantStart, wantEnd)
	}
	if ev.Notes != "Room 4, bring badge" {
		t.Errorf("Notes = %q", ev.Notes)
	}
	if len(ev.Guests) != 1 || ev.Guests[0] != "a@example.com" {
		t.Errorf("Guests = %v", ev.Guests)
	}
}

func TestCalendarNameWithSemicolonRoundTrips(t *testing.T) {
	db := &model.DB{
		Calendars: []model.Calendar{{Name: "Work;Admin", Slot: "blue", Visible: true}},
		Events: []model.Event{{ID: "ev_1", Title: "Review", Calendar: "Work;Admin",
			Start: time.Date(2026, 6, 5, 9, 0, 0, 0, time.Local),
			End:   time.Date(2026, 6, 5, 10, 0, 0, 0, time.Local)}},
	}
	evs, cals := parseICS(renderICS(db))
	if len(cals) != 1 || cals[0].Name != "Work;Admin" || !cals[0].Visible {
		t.Fatalf("calendars = %+v", cals)
	}
	if len(evs) != 1 || evs[0].Calendar != "Work;Admin" {
		t.Fatalf("events = %+v", evs)
	}
}

func TestMergeImportedDeduplicatesByID(t *testing.T) {
	base := time.Date(2026, 6, 5, 9, 0, 0, 0, time.Local)
	db := &model.DB{Events: []model.Event{{ID: "ev_1", Title: "Old", Start: base}}}
	evs := []model.Event{
		{ID: "ev_1", Title: "New", Start: base},
		{ID: "ev_2", Title: "Added", Start: base},
	}
	added, updated := MergeImported(db, evs)
	if added != 1 || updated != 1 {
		t.Fatalf("added=%d updated=%d", added, updated)
	}
	if len(db.Events) != 2 || db.Events[0].Title != "New" {
		t.Fatalf("events = %+v", db.Events)
	}
}

func TestUnsupportedRecurrenceIsSkipped(t *testing.T) {
	text := `BEGIN:VCALENDAR
BEGIN:VEVENT
UID:x
SUMMARY:Every other Monday and Wednesday
DTSTART:20260601T090000
DTEND:20260601T093000
RRULE:FREQ=WEEKLY;BYDAY=MO,WE
END:VEVENT
END:VCALENDAR`
	evs, _, skipped := parseICSReport(text)
	if len(evs) != 0 || skipped != 1 {
		t.Errorf("events=%d skipped=%d, want 0 and 1", len(evs), skipped)
	}
}

func TestParseRuleIntervalCountMonthDay(t *testing.T) {
	rec, until, interval, count, monthDay, bad := parseRule("FREQ=MONTHLY;INTERVAL=2;COUNT=5;BYMONTHDAY=-1")
	if bad {
		t.Fatal("rule reported unsupported")
	}
	if rec != model.Monthly || interval != 2 || count != 5 || monthDay != -1 || !until.IsZero() {
		t.Errorf("parsed = %q %s %d %d %d", rec, until, interval, count, monthDay)
	}
}
