package nlp

import (
	"testing"
	"time"

	"cal-tui/internal/model"
)

func TestParseRecurrence(t *testing.T) {
	cases := []struct {
		name   string
		input  string
		title  string
		rec    model.Recurrence
		start  time.Time
		allDay bool
	}{
		{"every day", "gym every day 6pm", "gym", model.Daily, at(2026, time.November, 20, 18, 0), false},
		{"everyday one word", "weights everyday 7am", "weights", model.Daily, at(2026, time.November, 21, 7, 0), false},
		{"every week", "planning every week 2pm", "planning", model.Weekly, at(2026, time.November, 20, 14, 0), false},
		{"every weekday", "standup every weekday 9am", "standup", model.Weekdays, at(2026, time.November, 23, 9, 0), false},
		{"every week day", "sync every week day 10am", "sync", model.Weekdays, at(2026, time.November, 20, 10, 0), false},
		{"weekday aligns off weekend", "standup every weekday tomorrow 9am", "standup", model.Weekdays, at(2026, time.November, 23, 9, 0), false},
		{"every monday", "sync every monday 11am", "sync", model.Weekly, at(2026, time.November, 23, 11, 0), false},
		{"every month", "rent every month 5pm", "rent", model.Monthly, at(2026, time.November, 20, 17, 0), false},
		{"every year", "review every year 9am", "review", model.Yearly, at(2026, time.November, 21, 9, 0), false},
		{"all day weekly", "bin day every tuesday all day", "bin day", model.Weekly, at(2026, time.November, 24, 0, 0), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Parse(tc.input, refNow, refCalendars)
			if !got.Valid {
				t.Fatalf("invalid: %q", tc.input)
			}
			if got.Title != tc.title {
				t.Errorf("title = %q, want %q", got.Title, tc.title)
			}
			if got.Recurrence != tc.rec {
				t.Errorf("recurrence = %q, want %q", got.Recurrence, tc.rec)
			}
			if !got.Start.Equal(tc.start) {
				t.Errorf("start = %s, want %s", got.Start, tc.start)
			}
			if got.AllDay != tc.allDay {
				t.Errorf("allDay = %v, want %v", got.AllDay, tc.allDay)
			}
		})
	}
}

func TestPreviewShowsRecurrence(t *testing.T) {
	got := Preview("gym every day 6pm", refNow, refCalendars)
	want := `"gym" · Fri Nov 20 · 6pm · ↻ every day`
	if got != want {
		t.Errorf("Preview = %q, want %q", got, want)
	}
}

func TestParseRecurrenceEnd(t *testing.T) {
	// "until <date>" sets an inclusive last day.
	got := Parse("gym every day 6pm until dec 1", refNow, refCalendars)
	if got.Recurrence != model.Daily {
		t.Fatalf("recurrence = %q, want daily", got.Recurrence)
	}
	want := time.Date(2026, time.December, 2, 0, 0, 0, 0, time.Local)
	if !got.RecurUntil.Equal(want) {
		t.Errorf("RecurUntil = %s, want %s (day after dec 1)", got.RecurUntil, want)
	}
	// A past bare "until" date snaps to the recent same year, not next year.
	got = Parse("payroll every 2 weeks until nov 1", refNow, refCalendars)
	if got.RecurUntil.Year() != 2026 {
		t.Errorf("until nov 1 recollected year = %d, want 2026 (nearest)", got.RecurUntil.Year())
	}
	// "for N times" sets a count.
	got = Parse("standup every weekday 9am for 5 times", refNow, refCalendars)
	if got.RecurCount != 5 {
		t.Errorf("RecurCount = %d, want 5", got.RecurCount)
	}
	// "every N weeks" sets an interval.
	got = Parse("review every 2 weeks 3pm", refNow, refCalendars)
	if got.Recurrence != model.Weekly || got.RecurInterval != 2 {
		t.Errorf("recurrence = %q interval = %d, want weekly/2", got.Recurrence, got.RecurInterval)
	}
}

func TestTimeBeforeWeekdayUsesThatDay(t *testing.T) {
	// refNow is Friday 10:00; the weekday must win over the parse order.
	got := Parse("design review 2-3pm fri", refNow, refCalendars)
	if got.Start.Weekday() != time.Friday || got.Start.Hour() != 14 {
		t.Fatalf("start = %s, want Friday 14:00", got.Start)
	}
	if got.End.Hour() != 15 {
		t.Errorf("end = %s, want 15:00", got.End)
	}
}

func TestPastWeekdayRangeKeepsDuration(t *testing.T) {
	// Friday 11:00 with a 9-10am range on Friday: both ends move a week.
	now := time.Date(2026, time.December, 25, 11, 0, 0, 0, time.Local)
	got := Parse("x fri 9-10am", now, refCalendars)
	if got.Start.Hour() != 9 || got.End.Hour() != 10 {
		t.Errorf("range = %s - %s, want 09:00 - 10:00", got.Start, got.End)
	}
	if dur := got.End.Sub(got.Start); dur != time.Hour {
		t.Errorf("duration = %s, want 1h", dur)
	}
}
