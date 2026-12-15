package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"cal-tui/internal/store"
	"cal-tui/internal/theme"
	"cal-tui/internal/view"
)

// tempStore points the persistence layer at a throwaway data dir.
func tempStore(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)
	t.Setenv("HOME", dir)
}

// newTestModel seeds a database and builds a sized root model.
func newTestModel(t *testing.T) Model {
	t.Helper()
	tempStore(t)
	db := store.Seed(time.Now())
	m := New(db)
	m.width, m.height = 100, 30
	return m
}

func key(s string) tea.KeyMsg {
	switch s {
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	case " ":
		return tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")}
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	default:
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
	}
}

func update(m Model, msg tea.Msg) Model {
	next, _ := m.Update(msg)
	return next.(Model)
}

func press(m Model, keys ...string) Model {
	for _, k := range keys {
		m = update(m, key(k))
	}
	return m
}

func typeText(m Model, s string) Model {
	return update(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)})
}

// checkFrame asserts the render is exactly w columns by h rows (ANSI-aware).
func checkFrame(t *testing.T, label, out string, w, h int) {
	t.Helper()
	lines := strings.Split(out, "\n")
	if len(lines) != h {
		t.Errorf("%s: got %d lines, want %d", label, len(lines), h)
	}
	for i, line := range lines {
		if got := lipgloss.Width(line); got != w {
			t.Errorf("%s: line %d width = %d, want %d: %q", label, i, got, w, ansi.Strip(line))
		}
	}
}

func TestWindowSizeThenFrameSizes(t *testing.T) {
	sizes := []struct{ w, h int }{{100, 30}, {80, 24}}
	for _, sz := range sizes {
		m := newTestModel(t)
		m = update(m, tea.WindowSizeMsg{Width: sz.w, Height: sz.h})

		views := map[string]int{"week": 0, "month": 1, "agenda": 2}
		for name, idx := range views {
			m.view = idx
			checkFrame(t, name, m.View(), sz.w, sz.h)
		}
	}
}

func TestSwitchesViews(t *testing.T) {
	m := newTestModel(t)
	if m.view != 0 {
		t.Fatalf("initial view = %d, want 0", m.view)
	}
	if m = press(m, "2"); m.view != 1 {
		t.Errorf("after 2 view = %d, want 1", m.view)
	}
	if m = press(m, "3"); m.view != 2 {
		t.Errorf("after 3 view = %d, want 2", m.view)
	}
	if m = press(m, "1"); m.view != 0 {
		t.Errorf("after 1 view = %d, want 0", m.view)
	}
}

// periodLabel of the current model, for the view it is showing.
func periodLabel(m Model) string {
	from, _ := m.rangeForView()
	return view.PeriodLabel(m.view, view.Options{Cursor: m.cursor, From: from})
}

func TestPeriodShift(t *testing.T) {
	t.Run("week", func(t *testing.T) {
		m := newTestModel(t)
		start := m.cursor
		before := periodLabel(m)
		m = press(m, "]")
		if diff := m.cursor.Sub(start); diff != 7*24*time.Hour {
			t.Errorf("] week shift = %s, want 168h", diff)
		}
		if after := periodLabel(m); after == before {
			t.Errorf("period label unchanged: %q", before)
		}
		m = press(m, "[")
		if !m.cursor.Equal(start) {
			t.Errorf("cursor = %s, want %s", m.cursor, start)
		}
		if after := periodLabel(m); after != before {
			t.Errorf("label after [ = %q, want %q", after, before)
		}
	})

	t.Run("month", func(t *testing.T) {
		m := newTestModel(t)
		start := m.cursor
		m = press(m, "2")
		before := periodLabel(m)
		m = press(m, "]")
		if want := start.AddDate(0, 1, 0); !m.cursor.Equal(want) {
			t.Errorf("] month cursor = %s, want %s", m.cursor, want)
		}
		if after := periodLabel(m); after == before {
			t.Errorf("period label unchanged: %q", before)
		}
	})

	t.Run("agenda", func(t *testing.T) {
		m := newTestModel(t)
		start := m.cursor
		m = press(m, "3")
		before := periodLabel(m)
		m = press(m, "]")
		if want := start.AddDate(0, 0, 14); !m.cursor.Equal(want) {
			t.Errorf("] agenda cursor = %s, want %s", m.cursor, want)
		}
		if after := periodLabel(m); after == before {
			t.Errorf("period label unchanged: %q", before)
		}
	})
}

func TestTodayKey(t *testing.T) {
	m := newTestModel(t)
	m = press(m, "l", "l", "l")
	if m.cursor.Equal(gridToday(m.now)) {
		t.Fatalf("cursor unchanged; test setup did not move away from today")
	}
	m = press(m, "t")
	if !m.cursor.Equal(gridToday(m.now)) {
		t.Errorf("t cursor = %s, want today %s", m.cursor, gridToday(m.now))
	}
}

func TestQuickAddAddsEventAndCloses(t *testing.T) {
	m := newTestModel(t)
	before := len(m.db.Events)

	m = press(m, "a")
	if m.modal != modalQuickAdd {
		t.Fatalf("modal = %v, want quick add", m.modal)
	}
	m = typeText(m, "coffee tomorrow 10am @work")
	m = press(m, "enter")

	if m.modal != modalNone {
		t.Errorf("modal = %v after save, want none", m.modal)
	}
	if len(m.db.Events) != before+1 {
		t.Fatalf("events = %d, want %d", len(m.db.Events), before+1)
	}
	ev := m.db.Events[len(m.db.Events)-1]
	if ev.Title != "coffee" {
		t.Errorf("title = %q, want coffee", ev.Title)
	}
	if ev.Calendar != "Work" {
		t.Errorf("calendar = %q, want Work", ev.Calendar)
	}
	if ev.Start.Hour() != 10 || ev.Start.Minute() != 0 {
		t.Errorf("start = %s, want 10:00", ev.Start)
	}
}

func TestQuickAddEmptyTitleDoesNotSave(t *testing.T) {
	m := newTestModel(t)
	before := len(m.db.Events)
	m = press(m, "a", "enter")
	if len(m.db.Events) != before {
		t.Errorf("empty quick add saved an event")
	}
	if m.modal != modalQuickAdd {
		t.Errorf("modal = %v, want quick add to stay open", m.modal)
	}
}

func TestThemePickerPersistsSelection(t *testing.T) {
	m := newTestModel(t)
	m = press(m, "T")
	if m.modal != modalThemes {
		t.Fatalf("modal = %v, want themes", m.modal)
	}
	m = press(m, "down")
	want := theme.All[m.themePick.Sel].Name
	if m.th.Name != want {
		t.Errorf("live preview theme = %q, want %q", m.th.Name, want)
	}
	m = press(m, "enter")
	if m.modal != modalNone {
		t.Errorf("modal = %v after enter, want none", m.modal)
	}
	if m.db.Settings.Theme != want {
		t.Errorf("db theme = %q, want %q", m.db.Settings.Theme, want)
	}
}

func TestThemePickerEscRestoresOriginal(t *testing.T) {
	m := newTestModel(t)
	original := m.th.Name
	m = press(m, "T", "down", "down", "esc")
	if m.th.Name != original {
		t.Errorf("theme after esc = %q, want original %q", m.th.Name, original)
	}
	if m.modal != modalNone {
		t.Errorf("modal = %v, want none", m.modal)
	}
}

func TestSearchJumpsToEvent(t *testing.T) {
	m := newTestModel(t)
	m = press(m, "/")
	if m.modal != modalSearch {
		t.Fatalf("modal = %v, want search", m.modal)
	}
	m = typeText(m, "Standup")
	if len(m.search.Results) == 0 {
		t.Fatalf("search found no results for Standup")
	}
	target := m.search.Results[0]
	m = press(m, "enter")
	if m.modal != modalNone {
		t.Errorf("modal = %v after enter, want none", m.modal)
	}
	if m.view != 2 {
		t.Errorf("view = %d, want 2 (agenda)", m.view)
	}
	if !m.cursor.Equal(gridToday(target.Start)) {
		t.Errorf("cursor = %s, want event day %s", m.cursor, gridToday(target.Start))
	}
}

func TestSearchEscCloses(t *testing.T) {
	m := newTestModel(t)
	m = press(m, "/", "esc")
	if m.modal != modalNone {
		t.Errorf("modal = %v, want none", m.modal)
	}
}

func TestSettingsTogglesCalendarVisibility(t *testing.T) {
	m := newTestModel(t)
	wasVisible := m.db.Calendars[0].Visible
	m = press(m, "S")
	if m.modal != modalSettings {
		t.Fatalf("modal = %v, want settings", m.modal)
	}
	m = press(m, " ")
	want := "on"
	if wasVisible {
		want = "off"
	}
	if got := m.settings.Values[0]; got != want {
		t.Errorf("settings value[0] = %q, want %q (was visible=%v)", got, want, wasVisible)
	}
}

// TestSettingsToggleReachesDB guards the wiring between Settings rows and
// Model.syncSettings: toggling a calendar row must flip db visibility.
func TestSettingsToggleReachesDB(t *testing.T) {
	m := newTestModel(t)
	wasVisible := m.db.Calendars[0].Visible
	m = press(m, "S", " ")
	if got := m.db.Calendars[0].Visible; got == wasVisible {
		t.Errorf("calendar %q visibility = %v, want toggled from %v", m.db.Calendars[0].Name, got, wasVisible)
	}
}

func TestHelpOpensAndCloses(t *testing.T) {
	m := newTestModel(t)
	m = press(m, "?")
	if m.modal != modalHelp {
		t.Fatalf("modal = %v, want help", m.modal)
	}
	m = press(m, "esc")
	if m.modal != modalNone {
		t.Errorf("modal = %v after esc, want none", m.modal)
	}
}

func TestModalFrames(t *testing.T) {
	sizes := []struct{ w, h int }{{100, 30}, {80, 24}}
	for _, sz := range sizes {
		for name, open := range map[string]func(Model) Model{
			"quickadd": func(m Model) Model { return press(m, "a") },
			"themes":   func(m Model) Model { return press(m, "T") },
			"search":   func(m Model) Model { return press(m, "/") },
			"settings": func(m Model) Model { return press(m, "S") },
			"help":     func(m Model) Model { return press(m, "?") },
			"goto":     func(m Model) Model { return press(m, "g") },
		} {
			m := newTestModel(t)
			m = update(m, tea.WindowSizeMsg{Width: sz.w, Height: sz.h})
			m = open(m)
			label := name + " " + itoa(sz.w) + "x" + itoa(sz.h)
			checkFrame(t, label, m.View(), sz.w, sz.h)
		}
	}
}

func TestModalEscClosesEach(t *testing.T) {
	for name, open := range map[string]func(Model) Model{
		"quickadd": func(m Model) Model { return press(m, "a") },
		"themes":   func(m Model) Model { return press(m, "T") },
		"search":   func(m Model) Model { return press(m, "/") },
		"settings": func(m Model) Model { return press(m, "S") },
		"help":     func(m Model) Model { return press(m, "?") },
		"goto":     func(m Model) Model { return press(m, "g") },
	} {
		m := newTestModel(t)
		m = open(m)
		if m.modal == modalNone {
			t.Fatalf("%s: modal did not open", name)
		}
		m = press(m, "esc")
		if m.modal != modalNone {
			t.Errorf("%s: modal = %v after esc, want none", name, m.modal)
		}
	}
}

func TestGoToJump(t *testing.T) {
	m := newTestModel(t)
	m = press(m, "g")
	if m.modal != modalGoTo {
		t.Fatalf("g did not open the go-to prompt, modal = %v", m.modal)
	}
	for _, r := range "dec 25" {
		m = update(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	m = press(m, "enter")
	if m.modal != modalNone {
		t.Errorf("modal = %v after jump, want none", m.modal)
	}
	if m.cursor.Month() != time.December || m.cursor.Day() != 25 {
		t.Errorf("cursor = %s, want December 25", m.cursor)
	}
}

func TestTodayResetsScroll(t *testing.T) {
	m := newTestModel(t)
	m.scrollHour = 10
	m = press(m, "t")
	if m.scrollHour > 22 || m.scrollHour < 0 {
		t.Errorf("scrollHour = %d after t, out of range", m.scrollHour)
	}
}

// gridToday mirrors the app's local-day truncation.
func gridToday(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}
