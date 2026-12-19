package main

import (
	"strings"
	"testing"
	"time"

	"cal-tui/internal/model"
	"cal-tui/internal/store"
)

func testDB() *model.DB {
	base := time.Date(2026, 12, 12, 9, 0, 0, 0, time.Local)
	return &model.DB{
		Calendars: []model.Calendar{{Name: "Personal", Slot: "peach", Visible: true}},
		Events: []model.Event{
			{ID: "ev_dentist", Title: "Dentist", Calendar: "Personal", Start: base},
			{ID: "ev_checkup", Title: "Dentist checkup", Calendar: "Personal", Start: base.AddDate(0, 0, 1)},
			{ID: "ev_pizza", Title: "Pizza night", Calendar: "Personal", Start: base.AddDate(0, 0, 2)},
			{ID: "ev_override", Title: "Dentist", SeriesID: "ev_dentist", RecurrenceID: base},
		},
	}
}

func TestFindEventsSkipsOverrides(t *testing.T) {
	got := findEvents(testDB(), "dentist")
	if len(got) != 2 {
		t.Fatalf("matches = %d, want 2 (overrides skipped)", len(got))
	}
}

func TestFindEventsByID(t *testing.T) {
	got := findEvents(testDB(), "EV_PIZZA")
	if len(got) != 1 || got[0].ID != "ev_pizza" {
		t.Fatalf("id lookup = %v, want ev_pizza", got)
	}
}

func TestFindEventsByIDPrefix(t *testing.T) {
	got := findEvents(testDB(), "ev_piz")
	if len(got) != 1 || got[0].ID != "ev_pizza" {
		t.Fatalf("id prefix lookup = %v, want ev_pizza", got)
	}
}

func TestResolveEventAmbiguous(t *testing.T) {
	_, err := resolveEvent(testDB(), "dentist")
	if err == nil || !strings.Contains(err.Error(), "matches 2 events") {
		t.Fatalf("err = %v, want ambiguity message", err)
	}
}

func TestResolveEventUnique(t *testing.T) {
	ev, err := resolveEvent(testDB(), "pizza")
	if err != nil {
		t.Fatal(err)
	}
	if ev.ID != "ev_pizza" {
		t.Errorf("got %q, want ev_pizza", ev.ID)
	}
}

func TestReminderSeenRoundTrip(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	key := "ev_1@1700000000"
	if store.ReminderSeen(key) {
		t.Fatal("fresh state reported as seen")
	}
	if err := store.MarkReminderSeen(key); err != nil {
		t.Fatal(err)
	}
	if !store.ReminderSeen(key) {
		t.Fatal("marked key not reported as seen")
	}
	if store.ReminderSeen(key + "x") {
		t.Fatal("different key reported as seen")
	}
}

func TestCLIAddRecurrence(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if err := cliAdd("gym every day 6pm"); err != nil {
		t.Fatal(err)
	}
	db, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(db.Events) != 1 || db.Events[0].Recurrence != model.Daily {
		t.Fatalf("events = %+v, want one daily event", db.Events)
	}
	if err := cliEdit("gym", "gym every week 6pm"); err != nil {
		t.Fatal(err)
	}
	db, _ = store.Load()
	if db.Events[0].Recurrence != model.Weekly {
		t.Errorf("recurrence after edit = %q, want weekly", db.Events[0].Recurrence)
	}
}

func TestCLIAddAllDay(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if err := cliAdd("holiday all day"); err != nil {
		t.Fatal(err)
	}
	db, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(db.Events) != 1 || !db.Events[0].AllDay {
		t.Fatalf("events = %+v, want one all-day event", db.Events)
	}
	if d := db.Events[0].End.Sub(db.Events[0].Start); d != 24*time.Hour {
		t.Errorf("all-day span = %s, want 24h", d)
	}
}

func TestCLIAddEditDelete(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if err := cliAdd("dentist tomorrow 3pm @personal"); err != nil {
		t.Fatal(err)
	}
	db, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(db.Events) != 1 {
		t.Fatalf("events after add = %d, want 1", len(db.Events))
	}
	if err := cliEdit("dentist", "dentist tomorrow 4pm @personal"); err != nil {
		t.Fatal(err)
	}
	db, _ = store.Load()
	if len(db.Events) != 1 || db.Events[0].Start.Hour() != 16 {
		t.Fatalf("edit did not set 4pm: %+v", db.Events)
	}
	if err := cliDelete("dentist", time.Time{}, false); err != nil {
		t.Fatal(err)
	}
	db, _ = store.Load()
	if len(db.Events) != 0 {
		t.Fatalf("events after delete = %d, want 0", len(db.Events))
	}
}

func TestCLIDeleteSingleOccurrence(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if err := cliAdd("gym every day 6pm"); err != nil {
		t.Fatal(err)
	}
	db, _ := store.Load()
	if len(db.Events) != 1 || db.Events[0].Recurrence == model.Once {
		t.Fatalf("expected one recurring event: %+v", db.Events)
	}
	when := time.Now().AddDate(0, 0, 7)
	if err := cliDelete("gym", when, true); err != nil {
		t.Fatal(err)
	}
	db, _ = store.Load()
	if len(db.Events) != 1 {
		t.Fatalf("series removed; want it kept: %d", len(db.Events))
	}
	if len(db.Events[0].ExDates) != 1 {
		t.Fatalf("ExDates = %v, want one excluded day", db.Events[0].ExDates)
	}
}

func TestCLIEditClearsRecurrence(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if err := cliAdd("standup every day 9am"); err != nil {
		t.Fatal(err)
	}
	if err := cliEdit("standup", "standup once 9am"); err != nil {
		t.Fatal(err)
	}
	db, _ := store.Load()
	if db.Events[0].Recurrence != model.Once {
		t.Fatalf("recurrence = %q, want once", db.Events[0].Recurrence)
	}
}

func TestParseDeleteDateRejectsTitleWords(t *testing.T) {
	if _, ok := parseDeleteDate("vacation"); ok {
		t.Error("bare title parsed as a date")
	}
	if _, ok := parseDeleteDate("friday meeting"); ok {
		t.Error("title words accepted as a date")
	}
	if _, ok := parseDeleteDate("dec 3"); !ok {
		t.Error("explicit date rejected")
	}
}

func TestCLIEditResetsStaleRecurUntil(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	db := &model.DB{
		Calendars: []model.Calendar{{Name: "Personal", Slot: "peach", Visible: true}},
		Events: []model.Event{{
			ID: "ev_gym", Title: "Gym", Calendar: "Personal",
			Start: time.Now().Add(time.Hour), End: time.Now().Add(2 * time.Hour),
			Recurrence: model.Weekly,
			RecUntil:   time.Now().AddDate(1, 0, 0),
		}},
	}
	if err := store.Save(db); err != nil {
		t.Fatal(err)
	}
	if err := cliEdit("gym", "gym every day 6pm"); err != nil {
		t.Fatal(err)
	}
	db, _ = store.Load()
	if !db.Events[0].RecUntil.IsZero() {
		t.Errorf("RecUntil = %s after switching recurrence, want zero", db.Events[0].RecUntil)
	}
}
