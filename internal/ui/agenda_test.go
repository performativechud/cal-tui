package ui

import (
	"testing"

	"cal-tui/internal/view"
)

func TestAgendaRowNavigationSelectsCorrectEvent(t *testing.T) {
	m := newTestModel(t)
	m = press(m, "3")
	from, _ := m.rangeForView()
	opts := m.currentOptions(from)
	opts.Events = m.db.Occurrences(from, m.rangeEnd(from))
	if view.AgendaRowCount(opts) < 2 {
		t.Skip("agenda has under 2 events")
	}
	want, _ := opts.AgendaSel()
	m = press(m, "j")
	opts.AgendaRow = m.agendaRow
	got, ok := opts.AgendaSel()
	if !ok {
		t.Fatal("no selection after j")
	}
	if got.Event.ID == want.Event.ID {
		t.Errorf("j did not move selection off %q", want.Event.Title)
	}
}

func TestAgendaEnterOpensSelected(t *testing.T) {
	m := newTestModel(t)
	m = press(m, "3", "j", "enter")
	if m.modal != modalDetail {
		t.Fatalf("modal = %v, want detail", m.modal)
	}
}

func TestAgendaRowClamps(t *testing.T) {
	m := newTestModel(t)
	m = press(m, "3")
	for i := 0; i < 200; i++ {
		m = press(m, "j")
	}
	from, _ := m.rangeForView()
	opts := m.currentOptions(from)
	opts.Events = m.db.Occurrences(from, m.rangeEnd(from))
	n := view.AgendaRowCount(opts)
	if m.agendaRow != n-1 {
		t.Errorf("agendaRow = %d, want %d", m.agendaRow, n-1)
	}
	for i := 0; i < 200; i++ {
		m = press(m, "k")
	}
	if m.agendaRow != 0 {
		t.Errorf("agendaRow = %d after k spam, want 0", m.agendaRow)
	}
	checkFrame(t, "agenda", m.View(), m.width, m.height)
}
