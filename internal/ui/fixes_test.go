package ui

import (
	"testing"
	"time"

	"cal-tui/internal/model"
)

// TestMonthShiftClampsDay guards AddDate day overflow skipping a month.
func TestMonthShiftClampsDay(t *testing.T) {
	m := newTestModel(t)
	m.view = 1
	m.cursor = time.Date(2026, 1, 31, 0, 0, 0, 0, time.Local)
	m = press(m, "]")
	want := time.Date(2026, 2, 28, 0, 0, 0, 0, time.Local)
	if !sameDay(m.cursor, want) {
		t.Errorf("] from Jan 31 = %s, want %s", m.cursor.Format("2006-01-02"), want.Format("2006-01-02"))
	}
	m.cursor = time.Date(2026, 3, 31, 0, 0, 0, 0, time.Local)
	m = press(m, "[")
	if want := time.Date(2026, 2, 28, 0, 0, 0, 0, time.Local); !sameDay(m.cursor, want) {
		t.Errorf("[ from Mar 31 = %s, want %s", m.cursor.Format("2006-01-02"), want.Format("2006-01-02"))
	}
}

// TestPrefillKeepsCrossYear guards quick-add prefills for another year.
func TestPrefillKeepsCrossYear(t *testing.T) {
	m := newTestModel(t)
	m.now = time.Date(2026, 12, 7, 10, 0, 0, 0, time.Local)
	m.cursor = startOfDay(m.now)
	qa := m.quickAddAt(time.Date(2027, 1, 1, 0, 0, 0, 0, time.Local), 10*60)
	if d := qa.quickAdd.Draft(); d.Start.Year() != 2027 {
		t.Errorf("draft year = %d, want 2027 (input %q / %s)", d.Start.Year(), qa.quickAdd.Input.Value(), d.Start)
	}
}

// TestEditKeepsTitleWords guards against the natural-language round-trip
// stripping title tokens such as "1:1".
func TestEditKeepsTitleWords(t *testing.T) {
	m := newTestModel(t)
	ev := model.Event{
		ID: "ev_title", Title: "1:1 with manager", Calendar: "Work",
		Start: time.Date(2026, 12, 7, 11, 0, 0, 0, time.Local),
		End:   time.Date(2026, 12, 7, 11, 30, 0, 0, time.Local),
	}
	m.db.Events = append(m.db.Events, ev)
	m.quickAdd = NewQuickAddForEdit(m.now, m.db.Calendars, ev)
	m.modal = modalQuickAdd
	m = m.saveQuickAdd()
	if got := findEvent(m, ev.ID).Title; got != ev.Title {
		t.Errorf("title after edit = %q, want %q", got, ev.Title)
	}
}

// TestEditKeepsRecurrenceEnd guards RecUntil surviving an edit.
func TestEditKeepsRecurrenceEnd(t *testing.T) {
	m := newTestModel(t)
	ev := model.Event{
		ID: "ev_until", Title: "Weekly sync", Calendar: "Work",
		Start:      time.Date(2026, 12, 7, 11, 0, 0, 0, time.Local),
		End:        time.Date(2026, 12, 7, 11, 30, 0, 0, time.Local),
		Recurrence: model.Weekly,
		RecUntil:   time.Date(2027, 3, 1, 0, 0, 0, 0, time.Local),
	}
	m.db.Events = append(m.db.Events, ev)
	m.quickAdd = NewQuickAddForEdit(m.now, m.db.Calendars, ev)
	m.modal = modalQuickAdd
	m = m.saveQuickAdd()
	got := findEvent(m, ev.ID)
	if !got.RecUntil.Equal(ev.RecUntil) {
		t.Errorf("RecUntil after edit = %s, want %s", got.RecUntil, ev.RecUntil)
	}
	if got.Recurrence != ev.Recurrence {
		t.Errorf("Recurrence after edit = %q, want %q", got.Recurrence, ev.Recurrence)
	}
}

// TestEditKeepsAllDaySpan guards a multi-day all-day event from shrinking to
// one day when the composer only names its start day.
func TestEditKeepsAllDaySpan(t *testing.T) {
	m := newTestModel(t)
	ev := model.Event{
		ID: "ev_trip", Title: "Trip", Calendar: "Personal", AllDay: true,
		Start: time.Date(2026, 12, 5, 0, 0, 0, 0, time.Local),
		End:   time.Date(2026, 12, 8, 0, 0, 0, 0, time.Local),
	}
	m.db.Events = append(m.db.Events, ev)
	m.quickAdd = NewQuickAddForEdit(m.now, m.db.Calendars, ev)
	m.modal = modalQuickAdd
	m = m.saveQuickAdd()
	got := findEvent(m, ev.ID)
	if !got.End.Equal(ev.End) {
		t.Errorf("End after edit = %s, want %s (input %q)", got.End, ev.End, m.quickAdd.Input.Value())
	}
}

func findEvent(m Model, id string) model.Event {
	for _, ev := range m.db.Events {
		if ev.ID == id {
			return ev
		}
	}
	return model.Event{}
}
