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
	Recurrence Recurrence
	RecUntil   time.Time // zero = forever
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
}

// DB is the whole calendar database.
type DB struct {
	Calendars []Calendar
	Events    []Event
	Settings  Settings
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
