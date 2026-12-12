package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"cal-tui/internal/model"
	"cal-tui/internal/view"
)

// recurringModel builds a one-event weekly series starting today at 9:00.
func recurringModel(t *testing.T) (Model, model.Event) {
	t.Helper()
	tempStore(t)
	now := testNow()
	start := time.Date(now.Year(), now.Month(), now.Day(), 9, 0, 0, 0, now.Location())
	ev := model.Event{ID: "ev_series", Title: "Standup", Calendar: "Work",
		Start: start, End: start.Add(30 * time.Minute), Recurrence: model.Weekly}
	db := &model.DB{
		Calendars: []model.Calendar{{Name: "Work", Slot: "blue", Visible: true}},
		Events:    []model.Event{ev},
	}
	m := New(db)
	m.width, m.height = 100, 30
	return m, ev
}

func TestDeleteOneOccurrenceKeepsSeries(t *testing.T) {
	m, ev := recurringModel(t)
	m = m.openOccDetail(model.Occurrence{Event: ev, Start: ev.Start})
	m = press(m, "d", "o")
	if m.modal != modalNone {
		t.Fatalf("modal = %v, want none", m.modal)
	}
	if len(m.db.Events) != 1 {
		t.Fatalf("events = %d, want series kept", len(m.db.Events))
	}
	if len(m.db.Events[0].ExDates) != 1 {
		t.Fatalf("ExDates = %v, want one", m.db.Events[0].ExDates)
	}
	got := m.db.Occurrences(ev.Start, ev.Start.AddDate(0, 0, 14))
	if len(got) != 1 {
		t.Errorf("occurrences = %d, want 1 after excluding first", len(got))
	}
}

func TestDeleteWholeSeriesFromScope(t *testing.T) {
	m, ev := recurringModel(t)
	m = m.openOccDetail(model.Occurrence{Event: ev, Start: ev.Start})
	m = press(m, "d", "a")
	if len(m.db.Events) != 0 {
		t.Fatalf("events = %d, want none", len(m.db.Events))
	}
}

func TestEditOneOccurrenceCreatesOverride(t *testing.T) {
	m, ev := recurringModel(t)
	occurrence := ev.Start.AddDate(0, 0, 7)
	m = m.openOccDetail(model.Occurrence{Event: ev, Start: occurrence})
	m = press(m, "e", "o")
	if m.modal != modalQuickAdd {
		t.Fatalf("modal = %v, want quick add", m.modal)
	}
	if m.quickAdd.OverrideParentID != ev.ID {
		t.Errorf("OverrideParentID = %q", m.quickAdd.OverrideParentID)
	}
	if !m.quickAdd.OverrideStart.Equal(occurrence) {
		t.Errorf("OverrideStart = %s, want %s", m.quickAdd.OverrideStart, occurrence)
	}
	m = typeText(m, " moved")
	m = press(m, "enter")
	if m.modal != modalNone {
		t.Fatalf("modal = %v, want none", m.modal)
	}
	if len(m.db.Events) != 2 {
		t.Fatalf("events = %d, want parent+override", len(m.db.Events))
	}
	var override model.Event
	for _, e := range m.db.Events {
		if e.SeriesID == ev.ID {
			override = e
		}
	}
	if override.ID == "" || !override.RecurrenceID.Equal(occurrence) {
		t.Fatalf("override missing or wrong RecurrenceID: %+v", override)
	}
	if override.Recurrence != model.Once {
		t.Errorf("override recurrence = %q, want once", override.Recurrence)
	}
	excluded := false
	for _, e := range m.db.Events {
		if e.ID == ev.ID {
			for _, ex := range e.ExDates {
				if ex.Equal(occurrence) {
					excluded = true
				}
			}
		}
	}
	if !excluded {
		t.Error("original instance was not excluded from the series")
	}
	got := m.db.Occurrences(ev.Start, ev.Start.AddDate(0, 0, 15))
	if len(got) != 3 {
		t.Fatalf("occurrences = %d, want 3", len(got))
	}
	seenMoved := false
	for _, oc := range got {
		if oc.Event.ID == override.ID && strings.Contains(oc.Event.Title, "moved") {
			seenMoved = true
		}
	}
	if !seenMoved {
		t.Error("edited occurrence not visible in expansion")
	}
}

func TestDeletingOverrideRestoresInstance(t *testing.T) {
	m, ev := recurringModel(t)
	m.db.ExcludeOccurrence(ev.ID, ev.Start)
	m.db.Events = append(m.db.Events, model.Event{ID: "ev_child", Title: "Moved",
		Calendar: "Work", Start: ev.Start.Add(2 * time.Hour), End: ev.Start.Add(150 * time.Minute),
		SeriesID: ev.ID, RecurrenceID: ev.Start})
	child := m.db.Events[1]
	m = m.openOccDetail(model.Occurrence{Event: child, Start: child.Start})
	m = press(m, "d", "y")
	if len(m.db.Events) != 1 {
		t.Fatalf("events = %d, want parent only", len(m.db.Events))
	}
	if len(m.db.Events[0].ExDates) != 0 {
		t.Errorf("ExDates = %v, want restored", m.db.Events[0].ExDates)
	}
}

func TestMonthClickSelectsDay(t *testing.T) {
	m := newTestModel(t)
	m.view = 1
	m = update(m, tea.WindowSizeMsg{Width: 100, Height: 30})
	m.cursor = startOfDay(m.cursor)
	from, _ := m.rangeForView()
	opts := m.currentOptions(from)
	opts.From = m.monthGridStart(m.cursor)
	g := view.MonthLayout(opts)
	want := g.GridStart.AddDate(0, 0, 1)
	idx := 1
	x, y := (idx%7)*g.ColW+1, g.RowStart(idx/7)+1
	ox, oy := m.mainOrigin()
	msg := tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: x + ox, Y: y + oy}
	m = update(m, msg)
	m = update(m, tea.MouseMsg{Action: tea.MouseActionRelease, Button: tea.MouseButtonLeft, X: x + ox, Y: y + oy})
	if !m.cursor.Equal(want) {
		t.Errorf("cursor = %s, want %s", m.cursor, want)
	}
	if m.modal != modalNone {
		t.Errorf("single click opened modal %v", m.modal)
	}
}

func TestMonthDragCreatesMultiDayAllDay(t *testing.T) {
	m := newTestModel(t)
	m.view = 1
	m = update(m, tea.WindowSizeMsg{Width: 100, Height: 30})
	from, _ := m.rangeForView()
	opts := m.currentOptions(from)
	grid := m.monthGridStart(m.cursor)
	opts.From = grid
	g := view.MonthLayout(opts)
	cellXY := func(day time.Time) (int, int) {
		idx := int(day.Sub(grid).Hours() / 24)
		col, row := idx%7, idx/7
		return col*g.ColW + 1, g.RowStart(row) + 1
	}
	x1, y1 := cellXY(grid)
	x2, y2 := cellXY(grid.AddDate(0, 0, 2))
	ox, oy := m.mainOrigin()
	press := tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: x1 + ox, Y: y1 + oy}
	motion := tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonLeft, X: x2 + ox, Y: y2 + oy}
	release := tea.MouseMsg{Action: tea.MouseActionRelease, Button: tea.MouseButtonLeft, X: x2 + ox, Y: y2 + oy}
	m = update(m, press)
	if !m.monthDragging {
		t.Fatal("month drag did not start")
	}
	m = update(m, motion)
	m = update(m, release)
	if m.modal != modalQuickAdd {
		t.Fatalf("modal = %v, want quick add", m.modal)
	}
	m = typeText(m, "Offsite ")
	draft := m.quickAdd.Draft()
	if !draft.AllDay || !draft.Valid {
		t.Fatalf("draft = %+v", draft)
	}
	if days := int(draft.End.Sub(draft.Start).Hours() / 24); days != 3 {
		t.Errorf("span = %d days, want 3 (input %q)", days, m.quickAdd.Input.Value())
	}
}

func TestReminderFiresOnce(t *testing.T) {
	tempStore(t)
	fakeNotifySend(t)
	now := testNow()
	start := now.Add(5 * time.Minute)
	db := &model.DB{
		Calendars: []model.Calendar{{Name: "Work", Slot: "blue", Visible: true}},
		Events: []model.Event{{ID: "ev_1", Title: "Standup", Calendar: "Work",
			Start: start, End: start.Add(30 * time.Minute)}},
	}
	m := New(db)
	m.now = now
	if cmd := m.maybeNotify(); cmd == nil {
		t.Fatal("expected a reminder command")
	}
	if cmd := m.maybeNotify(); cmd != nil {
		t.Error("reminder fired twice")
	}

	db.Events = append(db.Events, model.Event{ID: "ev_2", Title: "Review", Calendar: "Work",
		Start: now.Add(8 * time.Minute), End: now.Add(38 * time.Minute)})
	if cmd := m.maybeNotify(); cmd == nil {
		t.Error("second event in window got no reminder")
	}

	// A shorter lead hides the remaining events.
	one := 1
	m.db.Settings.ReminderMinutes = &one
	db.Events = append(db.Events, model.Event{ID: "ev_3", Title: "Late", Calendar: "Work",
		Start: now.Add(5 * time.Minute), End: now.Add(35 * time.Minute)})
	if cmd := m.maybeNotify(); cmd != nil {
		t.Error("reminder fired outside the configured lead")
	}
	off := 0
	m.db.Settings.ReminderMinutes = &off
	if cmd := m.maybeNotify(); cmd != nil {
		t.Error("reminder fired while disabled")
	}
}

// fakeNotifySend puts a no-op notify-send on PATH.
func fakeNotifySend(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notify-send"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestUndoRestoresAddedEvent(t *testing.T) {
	m, _ := recurringModel(t)
	before := len(m.db.Events)
	m = press(m, "a")
	m = typeText(m, "Coffee tomorrow 10am ")
	m = press(m, "enter")
	if len(m.db.Events) != before+1 {
		t.Fatalf("events = %d, want %d", len(m.db.Events), before+1)
	}
	m = press(m, "u")
	if len(m.db.Events) != before {
		t.Errorf("events after undo = %d, want %d", len(m.db.Events), before)
	}
}

func TestUndoRestoresCalendarDelete(t *testing.T) {
	m := newTestModel(t)
	cals := len(m.db.Calendars)
	m = press(m, "c", "d", "y", "esc", "u")
	if len(m.db.Calendars) != cals {
		t.Errorf("calendars after undo = %d, want %d", len(m.db.Calendars), cals)
	}
}

func TestUndoRestoresDeletedOccurrence(t *testing.T) {
	m, ev := recurringModel(t)
	start := ev.Start.AddDate(0, 0, 7)
	m = m.openOccDetail(model.Occurrence{Event: ev, Start: start})
	m = press(m, "d", "o")
	if len(m.db.Events[0].ExDates) != 1 {
		t.Fatalf("ExDates = %v, want one", m.db.Events[0].ExDates)
	}
	m = press(m, "u")
	if len(m.db.Events[0].ExDates) != 0 {
		t.Errorf("ExDates after undo = %v, want none", m.db.Events[0].ExDates)
	}
}

func TestConflictSuffix(t *testing.T) {
	db := &model.DB{
		Calendars: []model.Calendar{{Name: "Work", Slot: "blue", Visible: true}},
		Events: []model.Event{
			{ID: "a", Title: "Design review", Calendar: "Work",
				Start: time.Date(2026, 3, 2, 10, 30, 0, 0, time.Local),
				End:   time.Date(2026, 3, 2, 11, 30, 0, 0, time.Local)},
		},
	}
	ev := model.Event{ID: "b", Title: "Coffee", Calendar: "Work",
		Start: time.Date(2026, 3, 2, 11, 0, 0, 0, time.Local),
		End:   time.Date(2026, 3, 2, 12, 0, 0, 0, time.Local)}
	if got := conflictSuffix(db, ev); !strings.Contains(got, "Design review") {
		t.Errorf("conflictSuffix = %q, want overlapping title", got)
	}
	ev.Start = ev.Start.Add(3 * time.Hour)
	ev.End = ev.End.Add(3 * time.Hour)
	if got := conflictSuffix(db, ev); got != "" {
		t.Errorf("conflictSuffix = %q, want empty", got)
	}
}
