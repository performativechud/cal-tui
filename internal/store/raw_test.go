package store

import (
	"strings"
	"testing"
	"time"

	"cal-tui/internal/model"
)

func TestImportedEventKeepsUnmodeledPropertiesAcrossRewrite(t *testing.T) {
	src := "BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nUID:g1\r\n" +
		"DTSTART:20260605T090000Z\r\nDTEND:20260605T100000Z\r\n" +
		"SUMMARY:Review\r\nORGANIZER:mailto:boss@example.com\r\n" +
		"BEGIN:VALARM\r\nACTION:DISPLAY\r\nTRIGGER:-PT10M\r\nEND:VALARM\r\n" +
		"END:VEVENT\r\nEND:VCALENDAR\r\n"
	evs, _ := parseICS(src)
	if len(evs) != 1 {
		t.Fatalf("got %d events", len(evs))
	}
	ev := evs[0]
	ev.Calendar = "Personal"
	db := &model.DB{Events: []model.Event{ev}}
	out := renderICS(db)
	for _, want := range []string{"ORGANIZER:mailto:boss@example.com", "BEGIN:VALARM", "END:VALARM"} {
		if !strings.Contains(out, want) {
			t.Errorf("rewritten ICS missing %q:\n%s", want, out)
		}
	}
}

func TestCancelledEventsAreSkipped(t *testing.T) {
	src := "BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nUID:g1\r\n" +
		"DTSTART:20260605T090000Z\r\nSUMMARY:Standup\r\nSTATUS:CANCELLED\r\n" +
		"END:VEVENT\r\nEND:VCALENDAR\r\n"
	evs, _, skipped := parseICSReport(src)
	if len(evs) != 0 || skipped != 1 {
		t.Fatalf("events=%d skipped=%d, want 0 and 1", len(evs), skipped)
	}
}

func TestRenderFoldsLongLinesAndRoundTrips(t *testing.T) {
	long := strings.Repeat("é", 60)
	start := time.Date(2026, 6, 5, 9, 0, 0, 0, time.Local)
	db := &model.DB{Events: []model.Event{{
		ID: "ev_1", Title: long, Calendar: "Personal",
		Start: start, End: start.Add(time.Hour),
	}}}
	out := renderICS(db)
	for _, line := range strings.Split(out, "\r\n") {
		if len(line) > 75 {
			t.Fatalf("unfolded line of %d octets: %q", len(line), line)
		}
	}
	evs, _ := parseICS(out)
	if len(evs) != 1 || evs[0].Title != long {
		t.Fatalf("folded title round trip = %q", evs[0].Title)
	}
}

func TestTimedRecurrenceUntilRoundTripsAsUTC(t *testing.T) {
	start := time.Date(2026, 6, 5, 9, 0, 0, 0, time.Local)
	until := time.Date(2026, 7, 1, 0, 0, 0, 0, time.Local)
	db := &model.DB{Events: []model.Event{{
		ID: "ev_1", Title: "Weekly", Calendar: "Personal",
		Start: start, End: start.Add(time.Hour),
		Recurrence: model.Weekly, RecUntil: until,
	}}}
	out := renderICS(db)
	if !strings.Contains(out, ";UNTIL=") || !strings.Contains(out, "Z\r\n") {
		t.Fatalf("UNTIL not UTC:\n%s", out)
	}
	evs, _ := parseICS(out)
	if len(evs) != 1 || !evs[0].RecUntil.Equal(until) {
		t.Fatalf("RecUntil = %s, want %s", evs[0].RecUntil, until)
	}
}

func TestAttendeeParamsAndStatusSurviveRewrite(t *testing.T) {
	src := "BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nUID:g1\r\n" +
		"DTSTART:20260605T090000Z\r\nDTEND:20260605T100000Z\r\n" +
		"SUMMARY:Review\r\nSTATUS:CONFIRMED\r\n" +
		"ATTENDEE;CN=Alex;PARTSTAT=ACCEPTED:mailto:alex@example.com\r\n" +
		"END:VEVENT\r\nEND:VCALENDAR\r\n"
	evs, _ := parseICS(src)
	evs[0].Calendar = "Personal"
	out := renderICS(&model.DB{Events: evs})
	for _, want := range []string{
		"ATTENDEE;CN=Alex;PARTSTAT=ACCEPTED:mailto:alex@example.com",
		"STATUS:CONFIRMED",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("rewrite lost %q:\n%s", want, out)
		}
	}
	if strings.Count(out, "ATTENDEE") != 1 {
		t.Errorf("attendee duplicated:\n%s", out)
	}
}

func TestRemovedGuestDropsRawAttendee(t *testing.T) {
	src := "BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nUID:g1\r\n" +
		"DTSTART:20260605T090000Z\r\nSUMMARY:Review\r\n" +
		"ATTENDEE;CN=Alex:mailto:alex@example.com\r\n" +
		"END:VEVENT\r\nEND:VCALENDAR\r\n"
	evs, _ := parseICS(src)
	evs[0].Calendar = "Personal"
	evs[0].Guests = nil // user removed the guest in the TUI
	out := renderICS(&model.DB{Events: evs})
	if strings.Contains(out, "ATTENDEE") {
		t.Errorf("removed guest still emitted:\n%s", out)
	}
}

func TestNotesWithSpacesAreNotGuests(t *testing.T) {
	src := "BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nUID:g1\r\n" +
		"DTSTART:20260605T090000Z\r\nSUMMARY:Review\r\n" +
		"DESCRIPTION:a@example.com, b@example.com\r\n" +
		"END:VEVENT\r\nEND:VCALENDAR\r\n"
	evs, _ := parseICS(src)
	if len(evs[0].Guests) != 0 {
		t.Errorf("prose note became guests: %v", evs[0].Guests)
	}
	if evs[0].Notes != "a@example.com, b@example.com" {
		t.Errorf("notes = %q", evs[0].Notes)
	}
}

func TestUnsupportedEventSurvivesLoadAndRewrite(t *testing.T) {
	src := "BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nUID:g1\r\n" +
		"DTSTART:20260605T090000Z\r\nDTEND:20260605T100000Z\r\n" +
		"SUMMARY:Keep\r\nEND:VEVENT\r\n" +
		"BEGIN:VEVENT\r\nUID:g2\r\nSUMMARY:Hourly\r\n" +
		"DTSTART:20260605T090000Z\r\nRRULE:FREQ=HOURLY\r\nEND:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
	evs, _, _, foreign := parseICSFull(src)
	if len(evs) != 1 || len(foreign) != 1 {
		t.Fatalf("events=%d foreign=%d, want 1 and 1", len(evs), len(foreign))
	}
	out := renderICS(&model.DB{Events: evs, Foreign: foreign})
	if !strings.Contains(out, "RRULE:FREQ=HOURLY") || !strings.Contains(out, "SUMMARY:Hourly") {
		t.Errorf("rewrite dropped the unsupported event:\n%s", out)
	}
}

func TestImportedTextDropsControlBytes(t *testing.T) {
	src := "BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nUID:g1\r\n" +
		"DTSTART:20260605T090000Z\r\nSUMMARY:hi \x1b]52;c;bWFs\x07 there\r\n" +
		"LOCATION:\x1b[31mred\x1b[0m\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
	evs, _ := parseICS(src)
	if len(evs) != 1 {
		t.Fatalf("got %d events", len(evs))
	}
	for _, s := range []string{evs[0].Title, evs[0].Location} {
		if strings.ContainsFunc(s, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
			t.Errorf("control bytes survived: %q", s)
		}
	}
}

func TestRenderNeverWritesZeroCalendars(t *testing.T) {
	out := renderICS(&model.DB{})
	if !strings.Contains(out, "X-CAL-TUI-CALENDAR:") {
		t.Fatal("empty DB rendered no calendar; app would reopen setup")
	}
}

func TestImportedCalendarNamesDropControlBytes(t *testing.T) {
	src := "BEGIN:VCALENDAR\r\n" +
		"X-CAL-TUI-CALENDAR:Wo\x1b[31mrk;bl\x1bue;1\r\n" +
		"BEGIN:VEVENT\r\nUID:c1\r\nDTSTART:20260605T090000Z\r\nSUMMARY:Hi\r\n" +
		"X-CAL-TUI-CALENDAR:Ev\x1b]52;c\x07il\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
	evs, cals := parseICS(src)
	if len(cals) != 1 || len(evs) != 1 {
		t.Fatalf("calendars=%d events=%d, want 1 and 1", len(cals), len(evs))
	}
	for _, s := range []string{cals[0].Name, cals[0].Slot, evs[0].Calendar} {
		if strings.ContainsFunc(s, func(r rune) bool { return r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) }) {
			t.Errorf("control bytes survived in %q", s)
		}
	}
}
