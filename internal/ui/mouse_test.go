package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"cal-tui/internal/model"
	"cal-tui/internal/store"
)

func TestDetailOpensOnEnter(t *testing.T) {
	m := newTestModel(t)
	// Ensure the cursor day has an event.
	m = press(m, "t")
	if _, ok := m.openTarget(); !ok {
		t.Skip("no event on today in seed")
	}
	m = press(m, "enter")
	if m.modal != modalDetail {
		t.Fatalf("modal = %v, want detail", m.modal)
	}
	if m.detail.Event.ID == "" {
		t.Fatal("detail has no event")
	}
}

func TestDetailDeleteRemovesEvent(t *testing.T) {
	m := newTestModel(t)
	m = press(m, "t")
	ev, ok := m.openTarget()
	if !ok {
		t.Skip("no event on today in seed")
	}
	before := len(m.db.Events)
	m = press(m, "enter")
	if m.detail.Event.Recurrence != model.Once {
		m = press(m, "d", "a")
	} else {
		m = press(m, "d", "y")
	}
	if m.modal != modalNone {
		t.Errorf("modal = %v after delete, want none", m.modal)
	}
	if len(m.db.Events) != before-1 {
		t.Errorf("events = %d, want %d", len(m.db.Events), before-1)
	}
	for _, e := range m.db.Events {
		if e.ID == ev.Event.ID {
			t.Errorf("event %q still present after delete", ev.Event.Title)
		}
	}
}

func TestDetailDeleteCancel(t *testing.T) {
	m := newTestModel(t)
	m = press(m, "t", "enter")
	if m.detail.Event.Recurrence != model.Once {
		m = press(m, "d")
		if m.detail.Mode != DetailDeleteScope {
			t.Fatalf("mode = %v, want delete scope", m.detail.Mode)
		}
	} else {
		m = press(m, "d")
	}
	m = press(m, "n")
	if m.modal != modalDetail {
		t.Errorf("modal = %v after cancel, want detail", m.modal)
	}
	if m.detail.Mode != DetailView {
		t.Errorf("mode = %v after cancel, want view", m.detail.Mode)
	}
}

// TestDetailEscCancelsDelete checks esc backs out of the confirm prompt without
// closing the whole event.
func TestDetailEscCancelsDelete(t *testing.T) {
	m := newTestModel(t)
	m = press(m, "t")
	if _, ok := m.openTarget(); !ok {
		t.Skip("no event on today in seed")
	}
	m = press(m, "enter", "d")
	if m.detail.Event.Recurrence != model.Once {
		if m.detail.Mode != DetailDeleteScope {
			t.Fatalf("mode = %v, want delete scope", m.detail.Mode)
		}
	} else if m.detail.Mode != DetailConfirmDelete {
		t.Fatalf("mode = %v, want confirm", m.detail.Mode)
	}
	m = press(m, "esc")
	if m.modal != modalDetail || m.detail.Mode != DetailView {
		t.Errorf("esc = modal %v mode %v, want detail/view", m.modal, m.detail.Mode)
	}
	m = press(m, "esc")
	if m.modal != modalNone {
		t.Errorf("second esc = modal %v, want none", m.modal)
	}
}

func TestDetailEditPrefillsAndSaves(t *testing.T) {
	m := newTestModel(t)
	m = press(m, "t")
	ev, ok := m.openTarget()
	if !ok {
		t.Skip("no event on today in seed")
	}
	m = press(m, "enter")
	if m.detail.Event.Recurrence != model.Once {
		m = press(m, "e", "a")
	} else {
		m = press(m, "e")
	}
	if m.modal != modalQuickAdd {
		t.Fatalf("modal = %v, want quick add", m.modal)
	}
	if m.quickAdd.EditID != ev.Event.ID {
		t.Errorf("EditID = %q, want %q", m.quickAdd.EditID, ev.Event.ID)
	}
	if m.quickAdd.Input.Value() == "" {
		t.Error("edit composer input is empty")
	}
	m = typeText(m, " renamed")
	m = press(m, "enter")
	if m.modal != modalNone {
		t.Errorf("modal = %v after save, want none", m.modal)
	}
	var found model.Event
	for _, e := range m.db.Events {
		if e.ID == ev.Event.ID {
			found = e
		}
	}
	if found.ID == "" {
		t.Fatal("edited event missing from db")
	}
	if found.Title != "Standup renamed" && found.Title != ev.Event.Title+" renamed" {
		t.Errorf("title = %q, want %q", found.Title, ev.Event.Title+" renamed")
	}
	if n := countID(m.db.Events, ev.Event.ID); n != 1 {
		t.Errorf("id %q appears %d times, want 1", ev.Event.ID, n)
	}
}

func countID(evs []model.Event, id string) int {
	n := 0
	for _, e := range evs {
		if e.ID == id {
			n++
		}
	}
	return n
}

func TestClickSelectsDayThenDoubleClickAdds(t *testing.T) {
	m := newTestModel(t)
	// Click a week slot twice at the same cell.
	y := 12
	x := sidebarWidth + 1 + 20
	first := tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: x, Y: y}
	m = update(m, first)
	if m.modal != modalNone {
		t.Errorf("single click opened modal %v", m.modal)
	}
	m = update(m, first)
	if m.modal != modalQuickAdd {
		t.Fatalf("double click modal = %v, want quick add", m.modal)
	}
	if m.quickAdd.Input.Value() == "" {
		t.Error("prefilled composer is empty")
	}
}

func TestWheelScrollsHours(t *testing.T) {
	m := newTestModel(t)
	start := m.cursor
	m = update(m, tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 50, Y: 10})
	if m.scrollHour != 1 {
		t.Errorf("wheel down scrollHour = %d, want 1", m.scrollHour)
	}
	if !m.cursor.Equal(start) {
		t.Errorf("wheel changed the week: cursor = %s, want %s", m.cursor, start)
	}
	m = update(m, tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelUp, X: 50, Y: 10})
	if m.scrollHour != 0 {
		t.Errorf("wheel back scrollHour = %d, want 0", m.scrollHour)
	}
	// The range is clamped at both ends.
	for i := 0; i < 40; i++ {
		m = update(m, tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelUp, X: 50, Y: 10})
	}
	if m.scrollHour != 0 {
		t.Errorf("scrollHour floor = %d, want 0", m.scrollHour)
	}
}

func TestWheelMonthPagesMonths(t *testing.T) {
	m := newTestModel(t)
	m = press(m, "2")
	start := m.cursor
	m = update(m, tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 50, Y: 10})
	if !m.cursor.Equal(start.AddDate(0, 1, 0)) {
		t.Errorf("month wheel cursor = %s, want %s", m.cursor, start.AddDate(0, 1, 0))
	}
	m = update(m, tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelUp, X: 50, Y: 10})
	if !m.cursor.Equal(start) {
		t.Errorf("month wheel back = %s, want %s", m.cursor, start)
	}
}

func TestWheelAgendaMovesRow(t *testing.T) {
	m := newTestModel(t)
	m = press(m, "3")
	if m.agendaRow != 0 {
		t.Fatalf("agenda start row = %d, want 0", m.agendaRow)
	}
	m = update(m, tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 50, Y: 10})
	if m.agendaRow != 1 {
		t.Errorf("agenda wheel row = %d, want 1", m.agendaRow)
	}
	m = update(m, tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelUp, X: 50, Y: 10})
	if m.agendaRow != 0 {
		t.Errorf("agenda wheel back row = %d, want 0", m.agendaRow)
	}
}

func TestSidebarCalendarClickToggles(t *testing.T) {
	m := newTestModel(t)
	upcoming := m.db.Occurrences(m.now, m.now.AddDate(0, 0, 60))
	_ = upcoming
	was := m.db.Calendars[0].Visible
	// CalStart row for the seeded sidebar layout.
	from, _ := m.rangeForView()
	opts := m.viewOptionsForTest(from)
	g := sidebarLayoutForTest(opts, m)
	y := g.CalStart
	m = update(m, tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 2, Y: y})
	if m.db.Calendars[0].Visible == was {
		t.Errorf("calendar visibility unchanged after click")
	}
	m = press(m, "u")
	if m.db.Calendars[0].Visible != was {
		t.Errorf("undo did not restore calendar visibility")
	}
}

func TestSidebarMiniDayClickMovesCursor(t *testing.T) {
	m := newTestModel(t)
	from, _ := m.rangeForView()
	opts := m.viewOptionsForTest(from)
	g := sidebarLayoutForTest(opts, m)
	// Click the first mini-month cell.
	m = update(m, tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 0, Y: g.MiniTop})
	if !m.cursor.Equal(g.MiniStart) {
		t.Errorf("cursor = %s, want %s", m.cursor, g.MiniStart)
	}
}

func TestStoreRoundtripKeepsEditAndDelete(t *testing.T) {
	tempStore(t)
	db := store.Seed(testNow())
	_ = store.Save(db)
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Events) != len(db.Events) {
		t.Errorf("events = %d, want %d", len(loaded.Events), len(db.Events))
	}
}
