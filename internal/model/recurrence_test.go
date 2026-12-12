package model

import (
	"testing"
	"time"
)

func day(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
}

func at(y int, m time.Month, d, hh, mm int) time.Time {
	return time.Date(y, m, d, hh, mm, 0, 0, time.Local)
}

func ts(occs []Occurrence) []time.Time {
	out := make([]time.Time, len(occs))
	for i, o := range occs {
		out[i] = o.Start
	}
	return out
}

func assertStarts(t *testing.T, got []Occurrence, want []time.Time) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d occurrences %v, want %d %v", len(got), ts(got), len(want), want)
	}
	for i := range want {
		if !got[i].Start.Equal(want[i]) {
			t.Errorf("occurrence[%d].Start = %s, want %s", i, got[i].Start, want[i])
		}
	}
}

func TestExpandEventOnce(t *testing.T) {
	ev := Event{Title: "once", Start: at(2026, time.November, 20, 10, 0), End: at(2026, time.November, 20, 11, 0)}
	got := ExpandEvent(ev, day(2026, time.November, 16), day(2026, time.November, 23))
	assertStarts(t, got, []time.Time{at(2026, time.November, 20, 10, 0)})

	// Outside the range: nothing.
	if got := ExpandEvent(ev, day(2026, time.November, 21), day(2026, time.November, 23)); len(got) != 0 {
		t.Errorf("expected no occurrences outside range, got %v", ts(got))
	}
	// Start exactly at `to` is excluded.
	if got := ExpandEvent(ev, day(2026, time.November, 16), at(2026, time.November, 20, 10, 0)); len(got) != 0 {
		t.Errorf("expected start==to excluded, got %v", ts(got))
	}
	// End exactly at `from` is excluded.
	if got := ExpandEvent(ev, at(2026, time.November, 20, 11, 0), day(2026, time.November, 23)); len(got) != 0 {
		t.Errorf("expected end==from excluded, got %v", ts(got))
	}
	// Start inside, end past `to`: kept with its real end.
	got = ExpandEvent(ev, day(2026, time.November, 20), at(2026, time.November, 20, 10, 30))
	if len(got) != 1 {
		t.Fatalf("expected 1 occurrence, got %v", ts(got))
	}
	if want := at(2026, time.November, 20, 11, 0); !got[0].End.Equal(want) {
		t.Errorf("End = %s, want %s", got[0].End, want)
	}
}

func TestExpandEventDaily(t *testing.T) {
	ev := Event{
		Title: "gym", Start: at(2026, time.November, 18, 18, 0), End: at(2026, time.November, 18, 19, 0),
		Recurrence: Daily,
	}
	got := ExpandEvent(ev, day(2026, time.November, 19), day(2026, time.November, 22))
	assertStarts(t, got, []time.Time{
		at(2026, time.November, 19, 18, 0),
		at(2026, time.November, 20, 18, 0),
		at(2026, time.November, 21, 18, 0),
	})
	for _, o := range got {
		if d := o.End.Sub(o.Start); d != time.Hour {
			t.Errorf("duration = %s, want 1h", d)
		}
	}
}

func TestExpandEventDailyRecUntilInclusive(t *testing.T) {
	ev := Event{
		Title: "gym", Start: at(2026, time.November, 18, 18, 0), End: at(2026, time.November, 18, 19, 0),
		Recurrence: Daily, RecUntil: day(2026, time.November, 21),
	}
	got := ExpandEvent(ev, day(2026, time.November, 18), day(2026, time.November, 26))
	assertStarts(t, got, []time.Time{
		at(2026, time.November, 18, 18, 0),
		at(2026, time.November, 19, 18, 0),
		at(2026, time.November, 20, 18, 0),
		at(2026, time.November, 21, 18, 0),
	})
}

func TestExpandEventWeekly(t *testing.T) {
	ev := Event{
		Title: "soccer", Start: at(2026, time.November, 18, 17, 0), End: at(2026, time.November, 18, 18, 30),
		Recurrence: Weekly,
	}
	got := ExpandEvent(ev, day(2026, time.November, 16), day(2026, time.December, 9))
	assertStarts(t, got, []time.Time{
		at(2026, time.November, 18, 17, 0),
		at(2026, time.November, 25, 17, 0),
		at(2026, time.December, 2, 17, 0),
	})
}

func TestExpandEventWeeklyRecUntilDayInclusive(t *testing.T) {
	// RecUntil at 00:00 on the same day as an occurrence must still include it.
	ev := Event{
		Title: "soccer", Start: at(2026, time.November, 18, 17, 0), End: at(2026, time.November, 18, 18, 0),
		Recurrence: Weekly, RecUntil: day(2026, time.November, 25),
	}
	got := ExpandEvent(ev, day(2026, time.November, 16), day(2026, time.December, 9))
	assertStarts(t, got, []time.Time{
		at(2026, time.November, 18, 17, 0),
		at(2026, time.November, 25, 17, 0),
	})
}

func TestExpandEventMonthlySkipsMissingDays(t *testing.T) {
	ev := Event{
		Title: "billing", Start: at(2026, time.January, 31, 10, 0), End: at(2026, time.January, 31, 11, 0),
		Recurrence: Monthly,
	}
	got := ExpandEvent(ev, day(2026, time.January, 1), day(2026, time.May, 1))
	// February, April have no 31st: skipped.
	assertStarts(t, got, []time.Time{
		at(2026, time.January, 31, 10, 0),
		at(2026, time.March, 31, 10, 0),
	})
}

func TestExpandEventMonthly(t *testing.T) {
	ev := Event{
		Title: "planning", Start: at(2026, time.November, 12, 10, 0), End: at(2026, time.November, 12, 12, 0),
		Recurrence: Monthly,
	}
	got := ExpandEvent(ev, day(2026, time.November, 1), day(2027, time.February, 1))
	assertStarts(t, got, []time.Time{
		at(2026, time.November, 12, 10, 0),
		at(2026, time.December, 12, 10, 0),
		at(2027, time.January, 12, 10, 0),
	})
}

func TestExpandEventYearly(t *testing.T) {
	ev := Event{
		Title: "anniversary", Start: at(2024, time.November, 20, 12, 0), End: at(2024, time.November, 20, 13, 0),
		Recurrence: Yearly,
	}
	got := ExpandEvent(ev, day(2026, time.January, 1), day(2029, time.January, 1))
	assertStarts(t, got, []time.Time{
		at(2026, time.November, 20, 12, 0),
		at(2027, time.November, 20, 12, 0),
		at(2028, time.November, 20, 12, 0),
	})
}

func TestExpandEventWeekdays(t *testing.T) {
	ev := Event{
		Title: "standup", Start: at(2026, time.November, 20, 9, 30), End: at(2026, time.November, 20, 9, 45),
		Recurrence: Weekdays,
	}
	// Fri 20, Sat 21, Sun 22, Mon 23, Tue 24; to=Wed 25 exclusive.
	got := ExpandEvent(ev, day(2026, time.November, 20), day(2026, time.November, 25))
	assertStarts(t, got, []time.Time{
		at(2026, time.November, 20, 9, 30),
		at(2026, time.November, 23, 9, 30),
		at(2026, time.November, 24, 9, 30),
	})
}

func TestExpandEventAllDayWholeDay(t *testing.T) {
	ev := Event{
		Title: "holiday", Start: day(2026, time.November, 21), End: day(2026, time.November, 22),
		AllDay: true, Recurrence: Daily, RecUntil: day(2026, time.November, 23),
	}
	got := ExpandEvent(ev, day(2026, time.November, 20), day(2026, time.November, 25))
	assertStarts(t, got, []time.Time{
		day(2026, time.November, 21),
		day(2026, time.November, 22),
		day(2026, time.November, 23),
	})
	for i, o := range got {
		if !o.AllDay {
			t.Errorf("occurrence[%d].AllDay = false, want true", i)
		}
		if d := o.End.Sub(o.Start); d != 24*time.Hour {
			t.Errorf("occurrence[%d] duration = %s, want 24h", i, d)
		}
	}
}

func TestExpandEventAllDayMultiDay(t *testing.T) {
	ev := Event{
		Title: "trip", Start: day(2026, time.June, 5), End: day(2026, time.June, 8), AllDay: true,
	}
	got := ExpandEvent(ev, day(2026, time.June, 1), day(2026, time.June, 10))
	if len(got) != 1 {
		t.Fatalf("occurrences = %d, want 1", len(got))
	}
	if want := day(2026, time.June, 8); !got[0].End.Equal(want) {
		t.Errorf("End = %s, want %s", got[0].End, want)
	}
	// A recurring multi-day all-day event keeps the span on every occurrence.
	ev.Recurrence = Weekly
	got = ExpandEvent(ev, day(2026, time.June, 1), day(2026, time.June, 20))
	if len(got) != 3 {
		t.Fatalf("occurrences = %d, want 3", len(got))
	}
	for i, oc := range got {
		if d := daysBetween(truncDay(oc.Start), truncDay(oc.End)); d != 3 {
			t.Errorf("occurrence[%d] span = %d, want 3", i, d)
		}
	}
}

func TestExpandEventIntervalAndCount(t *testing.T) {
	ev := Event{
		Title: "biweekly", Start: at(2026, time.November, 2, 9, 0), End: at(2026, time.November, 2, 10, 0),
		Recurrence: Weekly, RecurInterval: 2, RecurCount: 3,
	}
	got := ExpandEvent(ev, day(2026, time.November, 1), day(2027, time.January, 1))
	assertStarts(t, got, []time.Time{
		at(2026, time.November, 2, 9, 0),
		at(2026, time.November, 16, 9, 0),
		at(2026, time.November, 30, 9, 0),
	})
}

func TestExpandEventMonthlyLastDay(t *testing.T) {
	ev := Event{
		Title: "report", Start: at(2026, time.January, 31, 9, 0), End: at(2026, time.January, 31, 10, 0),
		Recurrence: Monthly, RecurMonthDay: -1,
	}
	got := ExpandEvent(ev, day(2026, time.January, 1), day(2026, time.March, 2))
	assertStarts(t, got, []time.Time{
		at(2026, time.January, 31, 9, 0),
		at(2026, time.February, 28, 9, 0),
	})
}

func TestOccurrencesOnlyVisibleCalendars(t *testing.T) {
	db := &DB{
		Calendars: []Calendar{
			{Name: "Work", Slot: "blue", Visible: true},
			{Name: "Personal", Slot: "peach", Visible: false},
		},
		Events: []Event{
			{Title: "visible", Calendar: "Work", Start: at(2026, time.November, 20, 10, 0), End: at(2026, time.November, 20, 11, 0)},
			{Title: "hidden", Calendar: "Personal", Start: at(2026, time.November, 20, 9, 0), End: at(2026, time.November, 20, 9, 30)},
		},
	}
	got := db.Occurrences(day(2026, time.November, 20), day(2026, time.November, 21))
	if len(got) != 1 || got[0].Event.Title != "visible" {
		t.Fatalf("got %+v, want only the visible calendar event", got)
	}
}

func TestOccurrencesSorted(t *testing.T) {
	db := &DB{
		Calendars: []Calendar{{Name: "Work", Slot: "blue", Visible: true}},
		Events: []Event{
			{Title: "late", Calendar: "Work", Start: at(2026, time.November, 20, 15, 0), End: at(2026, time.November, 20, 16, 0)},
			{Title: "early", Calendar: "Work", Start: at(2026, time.November, 20, 9, 0), End: at(2026, time.November, 20, 10, 0)},
			{Title: "middle", Calendar: "Work", Start: at(2026, time.November, 20, 11, 0), End: at(2026, time.November, 20, 12, 0)},
		},
	}
	got := db.Occurrences(day(2026, time.November, 20), day(2026, time.November, 21))
	want := []string{"early", "middle", "late"}
	if len(got) != len(want) {
		t.Fatalf("got %d occurrences, want %d", len(got), len(want))
	}
	for i, title := range want {
		if got[i].Event.Title != title {
			t.Errorf("got[%d] = %q, want %q", i, got[i].Event.Title, title)
		}
	}
}

func TestOccurrencesIntersectingRange(t *testing.T) {
	// An event spanning midnight should appear in both days' ranges.
	db := &DB{
		Calendars: []Calendar{{Name: "Work", Slot: "blue", Visible: true}},
		Events: []Event{
			{Title: "overnight", Calendar: "Work", Start: at(2026, time.November, 20, 23, 0), End: at(2026, time.November, 21, 1, 0)},
		},
	}
	got := db.Occurrences(day(2026, time.November, 21), day(2026, time.November, 22))
	if len(got) != 1 {
		t.Fatalf("expected overnight event on second day, got %v", ts(got))
	}
}

func TestRecurrenceLabel(t *testing.T) {
	cases := map[Recurrence]string{
		Once:     "",
		Daily:    "every day",
		Weekly:   "every week",
		Monthly:  "every month",
		Yearly:   "every year",
		Weekdays: "every weekday",
	}
	for r, want := range cases {
		if got := RecurrenceLabel(r); got != want {
			t.Errorf("RecurrenceLabel(%q) = %q, want %q", r, got, want)
		}
	}
}
