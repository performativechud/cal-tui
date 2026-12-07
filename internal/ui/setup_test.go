package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"cal-tui/internal/model"
)

func TestSetupWizardOpensOnEmptyDB(t *testing.T) {
	m := New(&model.DB{})
	if m.modal != modalSetup {
		t.Fatalf("expected modalSetup when DB has no calendars, got %v", m.modal)
	}
}

func TestSetupWizardFlow(t *testing.T) {
	w := NewSetupWizard("Match Omarchy (Retro Stripes)")

	// Step 0: Personal is selected by default; toggle Work on too.
	w, _ = w.Update(tea.KeyMsg{Type: tea.KeyDown})
	w, _ = w.Update(tea.KeyMsg{Type: tea.KeySpace})
	// Advance to step 1 (view).
	w, _ = w.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if w.step != 1 {
		t.Fatalf("expected step 1, got %d", w.step)
	}

	// Step 1: pick Month (index 1).
	w, _ = w.Update(tea.KeyMsg{Type: tea.KeyDown})
	w, _ = w.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if w.step != 2 {
		t.Fatalf("expected step 2, got %d", w.step)
	}

	// Step 2: pick Sunday (index 1).
	w, _ = w.Update(tea.KeyMsg{Type: tea.KeyDown})
	w, _ = w.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if w.step != 3 {
		t.Fatalf("expected step 3, got %d", w.step)
	}

	// Step 3: keep theme and advance.
	w, _ = w.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if w.step != 4 {
		t.Fatalf("expected step 4, got %d", w.step)
	}

	// Step 4: finish with clean calendar (index 0).
	_, cmd := w.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("expected finish command, got nil")
	}
	msg := cmd()
	done, ok := msg.(SetupDoneMsg)
	if !ok {
		t.Fatalf("expected SetupDoneMsg, got %T", msg)
	}
	if len(done.Calendars) != 2 || done.Calendars[0].Name != "Personal" || done.Calendars[1].Name != "Work" {
		t.Fatalf("unexpected calendars: %+v", done.Calendars)
	}
	if done.DefaultView != 1 || done.WeekStart != 1 || done.AddSamples {
		t.Fatalf("unexpected settings: %+v", done)
	}
}
