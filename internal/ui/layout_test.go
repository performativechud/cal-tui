package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestNarrowTerminalFits checks the frame never exceeds the terminal width,
// including sizes below the sidebar+main minimum.
func TestNarrowTerminalFits(t *testing.T) {
	for _, sz := range []struct{ w, h int }{
		{140, 40}, {120, 34}, {100, 30}, {80, 24}, {70, 22}, {60, 20}, {50, 22}, {40, 18},
	} {
		m := newTestModel(t)
		m = update(m, tea.WindowSizeMsg{Width: sz.w, Height: sz.h})
		for name, idx := range map[string]int{"week": 0, "month": 1, "agenda": 2} {
			m.view = idx
			checkFrame(t, name, m.View(), sz.w, sz.h)
		}
	}
}

// TestNarrowModalsFit checks modals clamp to tiny terminals.
func TestNarrowModalsFit(t *testing.T) {
	for _, sz := range []struct{ w, h int }{{80, 24}, {60, 20}, {44, 16}} {
		for name, open := range map[string]func(Model) Model{
			"quickadd": func(m Model) Model { return press(m, "a") },
			"themes":   func(m Model) Model { return press(m, "T") },
			"search":   func(m Model) Model { return press(m, "/") },
			"settings": func(m Model) Model { return press(m, "S") },
			"help":     func(m Model) Model { return press(m, "?") },
		} {
			m := newTestModel(t)
			m = update(m, tea.WindowSizeMsg{Width: sz.w, Height: sz.h})
			m = open(m)
			checkFrame(t, name+" modal", m.View(), sz.w, sz.h)
		}
	}
}

// TestDetailModalFits checks the detail frame at small sizes.
func TestDetailModalFits(t *testing.T) {
	for _, sz := range []struct{ w, h int }{{100, 30}, {80, 24}, {60, 20}} {
		m := newTestModel(t)
		m = update(m, tea.WindowSizeMsg{Width: sz.w, Height: sz.h})
		m = press(m, "t", "enter")
		if m.modal != modalDetail {
			t.Skip("no event today")
		}
		checkFrame(t, "detail", m.View(), sz.w, sz.h)
	}
}
