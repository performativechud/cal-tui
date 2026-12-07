package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func mouseAt(action tea.MouseAction, x, y int) tea.MouseMsg {
	return tea.MouseMsg{Action: action, Button: tea.MouseButtonLeft, X: x, Y: y}
}

func TestDragSelectOpensPrefilledRange(t *testing.T) {
	m := newTestModel(t)
	cx, _ := m.mainOrigin()
	x := cx + 12
	// Press in the week grid, drag down, release.
	m = update(m, mouseAt(tea.MouseActionPress, x, 10))
	if !m.dragging {
		t.Fatalf("dragging not set on press")
	}
	m = update(m, mouseAt(tea.MouseActionMotion, x, 16))
	m = update(m, mouseAt(tea.MouseActionRelease, x, 16))
	if m.dragging {
		t.Error("dragging still set after release")
	}
	if m.modal != modalQuickAdd {
		t.Fatalf("modal = %v after drag, want quick add", m.modal)
	}
	val := m.quickAdd.Input.Value()
	if val == "" {
		t.Fatal("drag prefill is empty")
	}
	if !containsDash(val) {
		t.Errorf("prefill %q is not a range", val)
	}
}

func containsDash(s string) bool {
	for i := 0; i+1 < len(s); i++ {
		if s[i] == '-' && s[i+1] >= '0' && s[i+1] <= '9' {
			return true
		}
	}
	return false
}

func TestDragShortRangeDoesNotOpen(t *testing.T) {
	m := newTestModel(t)
	cx, _ := m.mainOrigin()
	x := cx + 12
	m = update(m, mouseAt(tea.MouseActionPress, x, 10))
	m = update(m, mouseAt(tea.MouseActionRelease, x, 10))
	if m.modal != modalNone {
		t.Errorf("modal = %v for a zero-length drag, want none", m.modal)
	}
}

func TestDragLeavesDayCancels(t *testing.T) {
	m := newTestModel(t)
	cx, cy := m.mainOrigin()
	m = update(m, mouseAt(tea.MouseActionPress, cx+12, cy+12))
	if !m.dragging {
		t.Fatal("drag not armed")
	}
	// Motion into the neighbouring day column cancels rather than spanning days.
	m = update(m, mouseAt(tea.MouseActionMotion, cx+30, cy+16))
	if m.dragging || m.dragMoved {
		t.Error("drag survived a move to another day")
	}
	m = update(m, mouseAt(tea.MouseActionRelease, cx+30, cy+16))
	if m.modal != modalNone {
		t.Errorf("modal = %v after cross-day drag, want none", m.modal)
	}
}

func TestDoubleClickLeavesNoDragState(t *testing.T) {
	m := newTestModel(t)
	cx, cy := m.mainOrigin()
	x, y := cx+12, cy+12
	m = update(m, mouseAt(tea.MouseActionPress, x, y))
	m = update(m, mouseAt(tea.MouseActionPress, x, y))
	if m.modal != modalQuickAdd {
		t.Fatalf("modal = %v, want quick add", m.modal)
	}
	if m.dragging {
		t.Error("drag state left armed under the composer")
	}
	if m.View() == "" {
		t.Error("empty view")
	}
}

func TestDragOverlayChangesRender(t *testing.T) {
	m := newTestModel(t)
	cx, _ := m.mainOrigin()
	base := m.View()
	m = update(m, mouseAt(tea.MouseActionPress, cx+12, 10))
	m = update(m, mouseAt(tea.MouseActionMotion, cx+12, 18))
	if m.View() == base {
		t.Error("drag selection did not change the render")
	}
	if m.modal != modalNone {
		t.Errorf("modal = %v during drag, want none", m.modal)
	}
}
