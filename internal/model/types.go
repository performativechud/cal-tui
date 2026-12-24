// Package model holds the calendar data model.
package model

import "time"

// Recurrence is the repeat rule of an event.
type Recurrence string

const (
	Once     Recurrence = ""
	Daily    Recurrence = "daily"
	Weekly   Recurrence = "weekly"
	Monthly  Recurrence = "monthly"
	Yearly   Recurrence = "yearly"
	Weekdays Recurrence = "weekdays"
)

// Calendar is a named, colored category of events.
type Calendar struct {
	Name    string `json:"name"`
	Slot    string `json:"slot"` // theme color slot
	Visible bool   `json:"visible"`
}

// Event is a stored calendar entry.
type Event struct {
	ID         string
	Title      string
	Calendar   string
	Start      time.Time
	End        time.Time
	AllDay     bool
	Location   string
	Guests     []string
	Notes      string
	Recurrence Recurrence
	RecUntil   time.Time // zero = forever
	// RecurInterval is the RRULE INTERVAL: every N days/weeks/months/years.
	// Zero means one.
	RecurInterval int
	// RecurCount limits a series to N occurrences. Zero means forever.
	RecurCount int
	// RecurMonthDay is an RRULE BYMONTHDAY value. Zero uses the start day.
	// Negative values count from the end of the month (-1 = last day).
	RecurMonthDay int

	// TZID is the IANA zone an imported event came from. Start and End hold
	// the same instant in time.Local; the zone is kept for export.
	TZID string

	// SeriesID and RecurrenceID mark an override that replaces one instance
	// of a recurring series. SeriesID is the parent event id and
	// RecurrenceID is the original instance start.
	SeriesID     string
	RecurrenceID time.Time

	// ExDates are instance starts removed from this series.
	ExDates []time.Time

	// Raw keeps VEVENT lines cal-tui does not model (ORGANIZER, STATUS,
	// nested VALARM blocks, X- properties) so an imported event survives
	// being rewritten. It is emitted verbatim before END:VEVENT.
	Raw []string
}

// Occurrence is one materialized instance of an event.
type Occurrence struct {
	Event  Event
	Start  time.Time
	End    time.Time
	AllDay bool
}

// Settings holds presentation state that is not part of the calendar data.
type Settings struct {
	Theme       string `json:"theme"`
	DefaultView int    `json:"default_view"` // 0 week, 1 month, 2 agenda
	WeekStart   int    `json:"week_start"`   // 0 Monday (default), 1 Sunday

	// ReminderMinutes is minutes before an event to notify. nil means the
	// default of 10; zero disables reminders.
	ReminderMinutes *int `json:"reminder_minutes,omitempty"`
}

// ReminderLead returns the configured reminder lead, or the 10 minute default.
func (s Settings) ReminderLead() time.Duration {
	if s.ReminderMinutes == nil {
		return 10 * time.Minute
	}
	return time.Duration(*s.ReminderMinutes) * time.Minute
}

// DB is the whole calendar database.
type DB struct {
	Calendars []Calendar
	Events    []Event
	Settings  Settings
	// Foreign holds complete VEVENT blocks cal-tui cannot model (unsupported
	// RRULE, malformed dates). They are written back verbatim on save so a
	// load/edit cycle never destroys events from another client.
	Foreign []string
}

// VisibleCalendars returns the names of calendars that are currently shown.
func (d *DB) VisibleCalendars() []string {
	var out []string
	for _, c := range d.Calendars {
		if c.Visible {
			out = append(out, c.Name)
		}
	}
	return out
}

// CalendarNames returns every calendar name, visible or not. Parsing uses it
// so an @tag for a hidden calendar still resolves.
func (d *DB) CalendarNames() []string {
	var out []string
	for _, c := range d.Calendars {
		out = append(out, c.Name)
	}
	return out
}
