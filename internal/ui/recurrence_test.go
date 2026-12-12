package ui

import (
	"testing"
	"time"

	"cal-tui/internal/model"
)

func TestRecurrenceKeyCycles(t *testing.T) {
	q := NewQuickAdd(time.Now(), nil)
	q.Expanded = true
	want := []model.Recurrence{
		model.Daily, model.Weekly, model.Weekdays, model.Monthly, model.Yearly, model.Once,
	}
	for i, w := range want {
		q, _ = q.Update(key("r"))
		if got := q.effectiveRecurrence(); got != w {
			t.Fatalf("press %d: recurrence = %q, want %q", i+1, got, w)
		}
	}
}

func TestRecurrenceKeyIgnoredWhenCollapsed(t *testing.T) {
	q := NewQuickAdd(time.Now(), nil)
	q.Input.SetValue("")
	q, _ = q.Update(key("r"))
	if q.effectiveRecurrence() != model.Once {
		t.Fatal("r changed recurrence while composer was collapsed")
	}
	if q.Input.Value() != "r" {
		t.Errorf("input = %q, want literal r typo-safe", q.Input.Value())
	}
}

func TestSaveRecurrenceFromKey(t *testing.T) {
	m := newTestModel(t)
	m.quickAdd = NewQuickAdd(m.now, m.db.Calendars)
	m.quickAdd.Input.SetValue("gym 6pm")
	m.quickAdd.reparse()
	m.quickAdd.Expanded = true
	m.modal = modalQuickAdd
	m = press(m, "r", "r") // once -> daily -> weekly
	m = m.saveQuickAdd()
	if len(m.db.Events) == 0 {
		t.Fatal("event not saved")
	}
	ev := m.db.Events[len(m.db.Events)-1]
	if ev.Recurrence != model.Weekly {
		t.Errorf("recurrence = %q, want weekly", ev.Recurrence)
	}
	if ev.Title != "gym" {
		t.Errorf("title = %q, want gym", ev.Title)
	}
}

func TestSaveRecurrenceFromText(t *testing.T) {
	m := newTestModel(t)
	m.quickAdd = NewQuickAdd(m.now, m.db.Calendars)
	m.quickAdd.Input.SetValue("standup every weekday 9am")
	m.quickAdd.reparse()
	m.modal = modalQuickAdd
	m = m.saveQuickAdd()
	ev := m.db.Events[len(m.db.Events)-1]
	if ev.Recurrence != model.Weekdays {
		t.Errorf("recurrence = %q, want weekdays", ev.Recurrence)
	}
}

func TestEditKeepsRecurrence(t *testing.T) {
	m := newTestModel(t)
	ev := model.Event{
		ID: "ev_1", Title: "gym", Calendar: "Personal",
		Start: m.now, End: m.now.Add(time.Hour), Recurrence: model.Weekly,
	}
	q := NewQuickAddForEdit(m.now, m.db.Calendars, ev)
	if q.effectiveRecurrence() != model.Weekly {
		t.Errorf("effective recurrence = %q, want weekly", q.effectiveRecurrence())
	}
}
