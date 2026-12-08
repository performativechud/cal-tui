package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"cal-tui/internal/store"
	"cal-tui/internal/view"
)

// settingsRow finds a presentation row index by label.
func settingsRow(t *testing.T, m Model, label string) int {
	t.Helper()
	for i, item := range m.settings.Items {
		if item == label {
			return i
		}
	}
	t.Fatalf("settings row %q not found", label)
	return -1
}

func TestSettingsSeedReflectsSavedValues(t *testing.T) {
	m := newTestModel(t)
	m.db.Settings.WeekStart = 1
	m.db.Settings.DefaultView = 2
	m = press(m, "S")
	if got := m.settings.Values[settingsRow(t, m, "Start week on")]; got != "sunday" {
		t.Errorf("week start value = %q, want sunday", got)
	}
	if got := m.settings.Values[settingsRow(t, m, "Default view")]; got != "agenda" {
		t.Errorf("default view value = %q, want agenda", got)
	}
}

func TestSettingsWeekStartPersists(t *testing.T) {
	tempStore(t)
	m := newTestModel(t)
	m = press(m, "S")
	row := settingsRow(t, m, "Start week on")
	m.settings.Row = row
	m = update(m, tea.KeyMsg{Type: tea.KeySpace})
	if m.db.Settings.WeekStart != 1 {
		t.Fatalf("WeekStart = %d after toggle, want 1", m.db.Settings.WeekStart)
	}
	// Toggle back.
	m = update(m, tea.KeyMsg{Type: tea.KeySpace})
	if m.db.Settings.WeekStart != 0 {
		t.Fatalf("WeekStart = %d after second toggle, want 0", m.db.Settings.WeekStart)
	}
}

func TestSundayStartMovesWeekGrid(t *testing.T) {
	m := newTestModel(t)
	from, _ := m.rangeForView()
	monStart := from
	m.db.Settings.WeekStart = 1
	from, _ = m.rangeForView()
	if from.Equal(monStart) {
		t.Fatalf("sunday start did not move the range: %s", from)
	}
	if from.Weekday() != 0 {
		t.Errorf("range start weekday = %s, want Sunday", from.Weekday())
	}
	checkFrame(t, "week sunday", m.View(), m.width, m.height)
}

func TestDefaultViewOnStartup(t *testing.T) {
	for want := 0; want < 3; want++ {
		db := store.Seed(testNow())
		db.Settings.DefaultView = want
		if got := New(db).view; got != want {
			t.Errorf("startup view = %d, want %d", got, want)
		}
	}
}

func TestReminderSettingCyclesAndPersists(t *testing.T) {
	tempStore(t)
	m := newTestModel(t)
	m = press(m, "S")
	m.settings.Row = settingsRow(t, m, "Reminder")
	if got := m.settings.Values[m.settings.Row]; got != "10 min" {
		t.Fatalf("default reminder = %q, want 10 min", got)
	}
	m = update(m, tea.KeyMsg{Type: tea.KeySpace})
	if m.db.Settings.ReminderMinutes == nil || *m.db.Settings.ReminderMinutes != 15 {
		t.Fatalf("ReminderMinutes = %v, want 15", m.db.Settings.ReminderMinutes)
	}
	// Cycle to "off".
	for i := 0; i < 2; i++ {
		m = update(m, tea.KeyMsg{Type: tea.KeySpace})
	}
	if got := m.settings.Values[m.settings.Row]; got != "off" {
		t.Fatalf("reminder = %q, want off", got)
	}
	if m.db.Settings.ReminderMinutes == nil || *m.db.Settings.ReminderMinutes != 0 {
		t.Fatalf("ReminderMinutes = %v, want pointer to 0", m.db.Settings.ReminderMinutes)
	}
	if lead := m.db.Settings.ReminderLead(); lead != 0 {
		t.Errorf("ReminderLead = %s, want 0", lead)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Settings.ReminderMinutes == nil || *loaded.Settings.ReminderMinutes != 0 {
		t.Errorf("reloaded ReminderMinutes = %v, want pointer to 0", loaded.Settings.ReminderMinutes)
	}
}

func TestDoubleClickMonthCellOpensQuickAdd(t *testing.T) {
	m := newTestModel(t)
	m = press(m, "2")
	cx, _ := m.mainOrigin()
	// Find a month cell that maps to a plain day (no event pill under the click).
	var x, y int
	found := false
	for yy := 2; yy < 12 && !found; yy++ {
		for xx := 0; xx < 20; xx++ {
			h := m.hitAt(cx+xx, yy)
			if h.Kind == view.HitMonthDay && h.Day.Month() == m.cursor.Month() && h.Day.Year() == m.cursor.Year() {
				x, y, found = cx+xx, yy, true
				break
			}
		}
	}
	if !found {
		t.Skip("no plain in-month day cell visible")
	}
	m = update(m, mouseAt(tea.MouseActionPress, x, y))
	if m.modal != modalNone {
		t.Fatalf("single click opened modal %v", m.modal)
	}
	m = update(m, mouseAt(tea.MouseActionPress, x, y))
	if m.modal != modalQuickAdd {
		t.Fatalf("double click modal = %v, want quick add", m.modal)
	}
	if m.quickAdd.Input.Value() == "" {
		t.Error("quick add prefill empty")
	}
}

func TestDoubleClickEmptyWeekSlotOpensQuickAdd(t *testing.T) {
	m := newTestModel(t)
	cx, _ := m.mainOrigin()
	x, y := cx+12, 12
	m = update(m, mouseAt(tea.MouseActionPress, x, y))
	m = update(m, mouseAt(tea.MouseActionPress, x, y))
	if m.modal != modalQuickAdd {
		t.Fatalf("modal = %v, want quick add", m.modal)
	}
}
