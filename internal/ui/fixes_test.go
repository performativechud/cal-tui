package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"cal-tui/internal/model"
	"cal-tui/internal/nlp"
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

// TestEditKeepsRawImportedLines guards a TUI edit from stripping properties
// preserved by the store.
func TestEditKeepsRawImportedLines(t *testing.T) {
	m := newTestModel(t)
	ev := model.Event{
		ID: "ev_invite", Title: "Review", Calendar: "Work",
		Start: time.Date(2026, 12, 7, 11, 0, 0, 0, time.Local),
		End:   time.Date(2026, 12, 7, 11, 30, 0, 0, time.Local),
		Raw:   []string{"ORGANIZER:mailto:boss@example.com", "STATUS:CONFIRMED"},
	}
	m.db.Events = append(m.db.Events, ev)
	m.quickAdd = NewQuickAddForEdit(m.now, m.db.Calendars, ev)
	m.modal = modalQuickAdd
	m = m.saveQuickAdd()
	if got := findEvent(m, ev.ID); len(got.Raw) != len(ev.Raw) {
		t.Errorf("Raw after edit = %v, want %v", got.Raw, ev.Raw)
	}
}

// TestSearchFindsOldYearlySeries guards the 5-year expansion cap.
func TestSearchFindsOldYearlySeries(t *testing.T) {
	now := time.Date(2030, 1, 1, 0, 0, 0, 0, time.Local)
	ev := model.Event{
		ID: "ev_annual", Title: "Anniversary", Calendar: "Personal",
		Start:      time.Date(2019, 6, 1, 9, 0, 0, 0, time.Local),
		End:        time.Date(2019, 6, 1, 10, 0, 0, 0, time.Local),
		Recurrence: model.Yearly,
	}
	start := nextOccurrenceStart(ev, now)
	if start.Year() != 2030 {
		t.Errorf("next start = %s, want 2030", start)
	}
	if z := nextOccurrenceStart(model.Event{Recurrence: model.Daily, Start: time.Date(2019, 1, 1, 9, 0, 0, 0, time.Local), End: time.Date(2019, 1, 1, 10, 0, 0, 0, time.Local), RecurCount: 3}, now); !z.IsZero() {
		t.Errorf("ended series start = %s, want zero", z)
	}
}

// TestICSModalTabClampsExportSelection guards importing into the wrong calendar.
func TestICSModalTabClampsExportSelection(t *testing.T) {
	m := newTestModel(t)
	ic := NewICSModal(m.db)
	ic.export = true
	ic.calCur = len(m.db.Calendars) // "All calendars" row
	ic, _ = ic.Update(key("tab"))
	if ic.calCur >= len(m.db.Calendars) {
		t.Errorf("calCur = %d after switching to import, want < %d", ic.calCur, len(m.db.Calendars))
	}
}

// TestEscInSetupKeepsWizard guards against esc leaving a DB with no calendars,
// which would silently hide every event saved afterwards.
func TestEscInSetupKeepsWizard(t *testing.T) {
	tempStore(t)
	m := New(&model.DB{Settings: model.Settings{Theme: "Match Omarchy (Retro Stripes)"}})
	if m.modal != modalSetup {
		t.Fatalf("modal = %v, want setup", m.modal)
	}
	m = update(m, key("esc"))
	if m.modal != modalSetup {
		t.Fatalf("esc closed setup: modal = %v", m.modal)
	}
}

func TestCtrlCQuitsSetup(t *testing.T) {
	tempStore(t)
	m := New(&model.DB{Settings: model.Settings{Theme: "Match Omarchy (Retro Stripes)"}})
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("ctrl+c in setup returned no command")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("ctrl+c in setup returned %T, want tea.QuitMsg", cmd())
	}
}

func TestEditRecurrenceTextUpdatesSchedule(t *testing.T) {
	m := newTestModel(t)
	m.now = time.Date(2026, 12, 7, 10, 0, 0, 0, time.Local)
	ev := model.Event{
		ID: "ev_sched", Title: "Sync", Calendar: "Work",
		Start:      time.Date(2026, 12, 7, 11, 0, 0, 0, time.Local),
		End:        time.Date(2026, 12, 7, 11, 30, 0, 0, time.Local),
		Recurrence: model.Weekly,
		RecUntil:   time.Date(2027, 1, 1, 0, 0, 0, 0, time.Local),
	}
	m.db.Events = append(m.db.Events, ev)
	m.quickAdd = NewQuickAddForEdit(m.now, m.db.Calendars, ev)
	m.quickAdd.Input.SetValue(eventToInput(ev) + " every 2 weeks until 2027-01-31")
	m.quickAdd.reparse()
	m.modal = modalQuickAdd
	m = m.saveQuickAdd()
	got := findEvent(m, ev.ID)
	wantUntil := time.Date(2027, 2, 1, 0, 0, 0, 0, time.Local)
	if got.Recurrence != model.Weekly || got.RecurInterval != 2 || !got.RecUntil.Equal(wantUntil) {
		t.Errorf("schedule = %q interval=%d until=%s, want weekly/2/%s",
			got.Recurrence, got.RecurInterval, got.RecUntil, wantUntil)
	}
}

func TestEditOnceClearsRecurrenceSchedule(t *testing.T) {
	m := newTestModel(t)
	m.now = time.Date(2026, 12, 7, 10, 0, 0, 0, time.Local)
	ev := model.Event{
		ID: "ev_clear", Title: "Sync", Calendar: "Work",
		Start:         time.Date(2026, 12, 7, 11, 0, 0, 0, time.Local),
		End:           time.Date(2026, 12, 7, 11, 30, 0, 0, time.Local),
		Recurrence:    model.Weekly,
		RecurInterval: 2,
		RecurCount:    5,
		RecUntil:      time.Date(2027, 1, 1, 0, 0, 0, 0, time.Local),
	}
	m.db.Events = append(m.db.Events, ev)
	m.quickAdd = NewQuickAddForEdit(m.now, m.db.Calendars, ev)
	m.quickAdd.Input.SetValue(eventToInput(ev) + " once")
	m.quickAdd.reparse()
	m.modal = modalQuickAdd
	m = m.saveQuickAdd()
	got := findEvent(m, ev.ID)
	if got.Recurrence != model.Once || got.RecurInterval != 0 || got.RecurCount != 0 || !got.RecUntil.IsZero() {
		t.Errorf("after once: recurrence=%q interval=%d count=%d until=%s, want all cleared",
			got.Recurrence, got.RecurInterval, got.RecurCount, got.RecUntil)
	}
}

// TestEventToInputKeepsYear guards against editing an old event rolling it
// forward, because a bare "Mar 4" parses as a future date.
func TestEventToInputKeepsYear(t *testing.T) {
	ev := model.Event{
		Title: "Old", Calendar: "Personal",
		Start: time.Date(2025, time.March, 4, 9, 0, 0, 0, time.Local),
		End:   time.Date(2025, time.March, 4, 10, 0, 0, 0, time.Local),
	}
	in := eventToInput(ev)
	if !strings.Contains(in, "2025") {
		t.Fatalf("input = %q, want the year included", in)
	}
	got := nlp.Parse(in, time.Now(), []string{"Personal"})
	if got.Start.Year() != 2025 || got.Start.Month() != time.March || got.Start.Day() != 4 {
		t.Errorf("reparsed start = %s, want 2025-03-04", got.Start)
	}
}
