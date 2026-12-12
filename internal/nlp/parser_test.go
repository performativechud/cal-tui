package nlp

import (
	"testing"
	"time"
)

// refNow is a fixed reference clock: Friday, November 20, 2026, 10:00 local.
var refNow = time.Date(2026, time.November, 20, 10, 0, 0, 0, time.Local)

var refCalendars = []string{"Personal", "Work", "Family", "Holidays"}

func at(y int, m time.Month, d, hh, mm int) time.Time {
	return time.Date(y, m, d, hh, mm, 0, 0, time.Local)
}

type parseCase struct {
	input     string
	title     string
	calendar  string
	start     time.Time
	end       time.Time
	allDay    bool
	valid     bool
	calendars []string
}

func TestParse(t *testing.T) {
	nov23 := at(2026, time.November, 23, 9, 0)
	cases := []struct {
		name string
		parseCase
	}{
		{
			name: "calendar tag space",
			parseCase: parseCase{
				input:    "coffee tomorrow 10am @personal",
				title:    "coffee",
				calendar: "Personal",
				start:    at(2026, time.November, 21, 10, 0),
				end:      at(2026, time.November, 21, 10, 45),
				valid:    true,
			},
		},
		{
			name: "calendar tag attached",
			parseCase: parseCase{
				input:    "standup 9:30am@work",
				title:    "standup",
				calendar: "Work",
				start:    at(2026, time.November, 21, 9, 30),
				end:      at(2026, time.November, 21, 10, 15),
				valid:    true,
			},
		},
		{
			name: "calendar tag case insensitive",
			parseCase: parseCase{
				input:    "review @WORK 2pm",
				title:    "review",
				calendar: "Work",
				start:    at(2026, time.November, 20, 14, 0),
				end:      at(2026, time.November, 20, 14, 45),
				valid:    true,
			},
		},
		{
			name: "unknown calendar tag stays in title",
			parseCase: parseCase{
				input: "lunch @nope",
				title: "lunch @nope",
				start: at(2026, time.November, 20, 11, 0),
				end:   at(2026, time.November, 20, 11, 45),
				valid: true,
			},
		},
		{
			name: "weekday next monday",
			parseCase: parseCase{
				input: "gym mon",
				title: "gym",
				start: nov23,
				end:   nov23.Add(45 * time.Minute),
				valid: true,
			},
		},
		{
			name: "weekday strict next",
			parseCase: parseCase{
				input: "gym next fri",
				title: "gym",
				start: at(2026, time.November, 27, 9, 0),
				end:   at(2026, time.November, 27, 9, 45),
				valid: true,
			},
		},
		{
			name: "today with future time stays today",
			parseCase: parseCase{
				input: "call fri 2pm",
				title: "call",
				start: at(2026, time.November, 20, 14, 0),
				end:   at(2026, time.November, 20, 14, 45),
				valid: true,
			},
		},
		{
			name: "today default time already passed rolls a week",
			parseCase: parseCase{
				input: "call fri",
				title: "call",
				start: at(2026, time.November, 27, 9, 0),
				end:   at(2026, time.November, 27, 9, 45),
				valid: true,
			},
		},
		{
			name: "today keyword",
			parseCase: parseCase{
				input: "standup today",
				title: "standup",
				start: at(2026, time.November, 20, 9, 0),
				end:   at(2026, time.November, 20, 9, 45),
				valid: true,
			},
		},
		{
			name: "tomorrow keyword",
			parseCase: parseCase{
				input: "dinner tomorrow",
				title: "dinner",
				start: at(2026, time.November, 21, 9, 0),
				end:   at(2026, time.November, 21, 9, 45),
				valid: true,
			},
		},
		{
			name: "tonight is 20:00",
			parseCase: parseCase{
				input: "movie tonight",
				title: "movie",
				start: at(2026, time.November, 20, 20, 0),
				end:   at(2026, time.November, 20, 20, 45),
				valid: true,
			},
		},
		{
			name: "next week",
			parseCase: parseCase{
				input: "trip next week",
				title: "trip",
				start: at(2026, time.November, 27, 9, 0),
				end:   at(2026, time.November, 27, 9, 45),
				valid: true,
			},
		},
		{
			name: "explicit month day",
			parseCase: parseCase{
				input: "meeting nov 20",
				title: "meeting",
				start: at(2026, time.November, 20, 9, 0),
				end:   at(2026, time.November, 20, 9, 45),
				valid: true,
			},
		},
		{
			name: "explicit day month",
			parseCase: parseCase{
				input: "meeting 25 dec",
				title: "meeting",
				start: at(2026, time.December, 25, 9, 0),
				end:   at(2026, time.December, 25, 9, 45),
				valid: true,
			},
		},
		{
			name: "explicit iso date",
			parseCase: parseCase{
				input: "meeting 2026-11-20",
				title: "meeting",
				start: at(2026, time.November, 20, 9, 0),
				end:   at(2026, time.November, 20, 9, 45),
				valid: true,
			},
		},
		{
			name: "explicit slash date",
			parseCase: parseCase{
				input: "meeting 11/20",
				title: "meeting",
				start: at(2026, time.November, 20, 9, 0),
				end:   at(2026, time.November, 20, 9, 45),
				valid: true,
			},
		},
		{
			name: "time 9am",
			parseCase: parseCase{
				input: "tea 9am",
				title: "tea",
				start: at(2026, time.November, 21, 9, 0),
				end:   at(2026, time.November, 21, 9, 45),
				valid: true,
			},
		},
		{
			name: "time 9:30am",
			parseCase: parseCase{
				input: "tea 9:30am",
				title: "tea",
				start: at(2026, time.November, 21, 9, 30),
				end:   at(2026, time.November, 21, 10, 15),
				valid: true,
			},
		},
		{
			name: "time 10 pm separate token",
			parseCase: parseCase{
				input: "tea 10 pm",
				title: "tea",
				start: at(2026, time.November, 20, 22, 0),
				end:   at(2026, time.November, 20, 22, 45),
				valid: true,
			},
		},
		{
			name: "time 14:30",
			parseCase: parseCase{
				input: "tea 14:30",
				title: "tea",
				start: at(2026, time.November, 20, 14, 30),
				end:   at(2026, time.November, 20, 15, 15),
				valid: true,
			},
		},
		{
			name: "noon",
			parseCase: parseCase{
				input: "lunch noon",
				title: "lunch",
				start: at(2026, time.November, 20, 12, 0),
				end:   at(2026, time.November, 20, 12, 45),
				valid: true,
			},
		},
		{
			name: "midnight",
			parseCase: parseCase{
				input: "deploy midnight",
				title: "deploy",
				start: at(2026, time.November, 21, 0, 0),
				end:   at(2026, time.November, 21, 0, 45),
				valid: true,
			},
		},
		{
			name: "range 9-10am",
			parseCase: parseCase{
				input: "sync 9-10am",
				title: "sync",
				start: at(2026, time.November, 21, 9, 0),
				end:   at(2026, time.November, 21, 10, 0),
				valid: true,
			},
		},
		{
			name: "range 9am-10:30am",
			parseCase: parseCase{
				input: "sync 9am-10:30am",
				title: "sync",
				start: at(2026, time.November, 21, 9, 0),
				end:   at(2026, time.November, 21, 10, 30),
				valid: true,
			},
		},
		{
			name: "duration 30m",
			parseCase: parseCase{
				input: "call 3pm 30m",
				title: "call",
				start: at(2026, time.November, 20, 15, 0),
				end:   at(2026, time.November, 20, 15, 30),
				valid: true,
			},
		},
		{
			name: "duration 1h",
			parseCase: parseCase{
				input: "call 3pm 1h",
				title: "call",
				start: at(2026, time.November, 20, 15, 0),
				end:   at(2026, time.November, 20, 16, 0),
				valid: true,
			},
		},
		{
			name: "duration 1.5h",
			parseCase: parseCase{
				input: "call 3pm 1.5h",
				title: "call",
				start: at(2026, time.November, 20, 15, 0),
				end:   at(2026, time.November, 20, 16, 30),
				valid: true,
			},
		},
		{
			name: "all day",
			parseCase: parseCase{
				input:  "offsite all day",
				title:  "offsite",
				start:  at(2026, time.November, 20, 0, 0),
				end:    at(2026, time.November, 21, 0, 0),
				allDay: true,
				valid:  true,
			},
		},
		{
			name: "all day tomorrow",
			parseCase: parseCase{
				input:  "holiday tomorrow all day",
				title:  "holiday",
				start:  at(2026, time.November, 21, 0, 0),
				end:    at(2026, time.November, 22, 0, 0),
				allDay: true,
				valid:  true,
			},
		},
		{
			name: "date only defaults to 09:00 for 45m",
			parseCase: parseCase{
				input: "retro tomorrow",
				title: "retro",
				start: at(2026, time.November, 21, 9, 0),
				end:   at(2026, time.November, 21, 9, 45),
				valid: true,
			},
		},
		{
			name: "nothing defaults to next hour for 45m",
			parseCase: parseCase{
				input: "quick chat",
				title: "quick chat",
				start: at(2026, time.November, 20, 11, 0),
				end:   at(2026, time.November, 20, 11, 45),
				valid: true,
			},
		},
		{
			name: "title whitespace collapsed",
			parseCase: parseCase{
				input: "  coffee   with   Alex  ",
				title: "coffee with Alex",
				start: at(2026, time.November, 20, 11, 0),
				end:   at(2026, time.November, 20, 11, 45),
				valid: true,
			},
		},
		{
			name: "title trailing dash stripped",
			parseCase: parseCase{
				input: "lunch -",
				title: "lunch",
				start: at(2026, time.November, 20, 11, 0),
				end:   at(2026, time.November, 20, 11, 45),
				valid: true,
			},
		},
		{
			name: "invalid empty title",
			parseCase: parseCase{
				input: "",
				title: "",
				valid: false,
			},
		},
		{
			name: "invalid only calendar tag",
			parseCase: parseCase{
				input:    "@work",
				title:    "",
				calendar: "Work",
				valid:    false,
			},
		},
		{
			name: "invalid only date and time",
			parseCase: parseCase{
				input: "tomorrow 9am",
				title: "",
				start: at(2026, time.November, 21, 9, 0),
				end:   at(2026, time.November, 21, 9, 45),
				valid: false,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cals := tc.calendars
			if cals == nil {
				cals = refCalendars
			}
			got := Parse(tc.input, refNow, cals)
			if got.Title != tc.title {
				t.Errorf("Title = %q, want %q", got.Title, tc.title)
			}
			if got.Calendar != tc.calendar {
				t.Errorf("Calendar = %q, want %q", got.Calendar, tc.calendar)
			}
			if got.Valid != tc.valid {
				t.Errorf("Valid = %v, want %v", got.Valid, tc.valid)
			}
			if got.AllDay != tc.allDay {
				t.Errorf("AllDay = %v, want %v", got.AllDay, tc.allDay)
			}
			if !tc.valid {
				return
			}
			if !got.Start.Equal(tc.start) {
				t.Errorf("Start = %s, want %s", got.Start, tc.start)
			}
			if !got.End.Equal(tc.end) {
				t.Errorf("End = %s, want %s", got.End, tc.end)
			}
		})
	}
}

func TestParseMatched(t *testing.T) {
	got := Parse("coffee tomorrow 10am @personal", refNow, refCalendars)
	want := []string{"tomorrow", "10am", "@personal"}
	if len(got.Matched) != len(want) {
		t.Fatalf("Matched = %v, want %v", got.Matched, want)
	}
	for i := range want {
		if got.Matched[i] != want[i] {
			t.Errorf("Matched[%d] = %q, want %q", i, got.Matched[i], want[i])
		}
	}
}

func TestPreview(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"time and calendar", "tea 9am @work", `"tea" · Sat Nov 21 · 9am · Work`},
		{"all day", "offsite all day", `"offsite" · Fri Nov 20 · all day`},
		{"minutes", "call 2:30pm", `"call" · Fri Nov 20 · 2:30pm`},
		{"midnight", "deploy midnight", `"deploy" · Sat Nov 21 · 12am`},
		{"tomorrow", "lunch tomorrow noon", `"lunch" · Sat Nov 21 · 12pm`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Preview(tc.input, refNow, refCalendars); got != tc.want {
				t.Errorf("Preview(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseDurationDefaultsAppliedToExplicitStart(t *testing.T) {
	got := Parse("focus 9am 90m", refNow, refCalendars)
	if want := at(2026, time.November, 21, 10, 30); !got.End.Equal(want) {
		t.Errorf("End = %s, want %s", got.End, want)
	}
	if want := 90 * time.Minute; got.End.Sub(got.Start) != want {
		t.Errorf("duration = %s, want %s", got.End.Sub(got.Start), want)
	}
}
