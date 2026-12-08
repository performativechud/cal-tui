package model

import (
	"sort"
	"time"
)

// Occurrences expands every event on a visible calendar into [from, to).
func (d *DB) Occurrences(from, to time.Time) []Occurrence {
	visible := make(map[string]bool, len(d.Calendars))
	for _, c := range d.Calendars {
		if c.Visible {
			visible[c.Name] = true
		}
	}
	var out []Occurrence
	for _, ev := range d.Events {
		if !visible[ev.Calendar] {
			continue
		}
		out = append(out, ExpandEvent(ev, from, to)...)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].Start.Equal(out[j].Start) {
			return out[i].Start.Before(out[j].Start)
		}
		if !out[i].End.Equal(out[j].End) {
			return out[i].End.Before(out[j].End)
		}
		return out[i].Event.Title < out[j].Event.Title
	})
	return out
}

// ExpandEvent expands one event into [from, to). RecUntil is inclusive by day.
// An occurrence that starts inside the range keeps its real End even past to.
func ExpandEvent(ev Event, from, to time.Time) []Occurrence {
	if !to.After(from) {
		return nil
	}
	dur := ev.End.Sub(ev.Start)
	if dur <= 0 {
		dur = 45 * time.Minute
	}
	if ev.AllDay {
		dur = 24 * time.Hour
	}

	var out []Occurrence
	emit := func(start time.Time) bool {
		if !ev.RecUntil.IsZero() && truncDay(start).After(truncDay(ev.RecUntil)) {
			return false
		}
		for _, ex := range ev.ExDates {
			if start.Equal(ex) {
				return true // excluded instance, keep expanding
			}
		}
		var end time.Time
		if ev.AllDay {
			end = start.AddDate(0, 0, 1)
		} else {
			end = start.Add(dur)
		}
		if start.Before(to) && end.After(from) {
			out = append(out, Occurrence{Event: ev, Start: start, End: end, AllDay: ev.AllDay})
		}
		return true
	}

	loc := ev.Start.Location()
	base := time.Date(ev.Start.Year(), ev.Start.Month(), ev.Start.Day(), 0, 0, 0, 0, loc)
	fromDay := truncDay(from)
	dayDiff := int(fromDay.Sub(base).Hours() / 24)

	switch ev.Recurrence {
	case Daily:
		cur := ev.Start
		if dayDiff > 2 {
			cur = cur.AddDate(0, 0, dayDiff-2)
		}
		for i := 0; i < 100000 && cur.Before(to); i++ {
			if !emit(cur) {
				return out
			}
			cur = cur.AddDate(0, 0, 1)
		}
	case Weekdays:
		cur := ev.Start
		if dayDiff > 2 {
			cur = cur.AddDate(0, 0, dayDiff-2)
		}
		for i := 0; i < 100000 && cur.Before(to); i++ {
			if wd := cur.Weekday(); wd != time.Saturday && wd != time.Sunday {
				if !emit(cur) {
					return out
				}
			}
			cur = cur.AddDate(0, 0, 1)
		}
	case Weekly:
		cur := ev.Start
		if weekDiff := dayDiff / 7; weekDiff > 1 {
			cur = cur.AddDate(0, 0, (weekDiff-1)*7)
		}
		for i := 0; i < 100000 && cur.Before(to); i++ {
			if !emit(cur) {
				return out
			}
			cur = cur.AddDate(0, 0, 7)
		}
	case Monthly:
		if !emit(ev.Start) {
			return out
		}
		day := ev.Start.Day()
		hour, min, sec := ev.Start.Clock()
		y, m := ev.Start.Year(), ev.Start.Month()
		if step := (from.Year()-y)*12 + int(from.Month()-m); step > 1 {
			total := (y*12 + int(m-1)) + step - 1
			y, m = total/12, time.Month(total%12+1)
		}
		for i := 0; i < 100000; i++ {
			cur := time.Date(y, m, day, hour, min, sec, 0, loc)
			if cur.Month() != m {
				// Month has no such day: skip it.
				m++
				if m > 12 {
					m, y = 1, y+1
				}
				continue
			}
			if !cur.Before(to) {
				break
			}
			if cur.After(ev.Start) && !emit(cur) {
				break
			}
			m++
			if m > 12 {
				m, y = 1, y+1
			}
		}
	case Yearly:
		if !emit(ev.Start) {
			return out
		}
		hour, min, sec := ev.Start.Clock()
		for y := ev.Start.Year(); ; y++ {
			if y > to.Year()+1 || y-ev.Start.Year() > 100000 {
				break
			}
			cur := time.Date(y, ev.Start.Month(), ev.Start.Day(), hour, min, sec, 0, loc)
			if cur.Month() != ev.Start.Month() {
				continue
			}
			if !cur.Before(to) {
				break
			}
			if cur.After(ev.Start) && !emit(cur) {
				break
			}
		}
	default: // Once
		emit(ev.Start)
	}
	return out
}

// RecurrenceLabel returns a human label for a repeat rule.
func RecurrenceLabel(r Recurrence) string {
	switch r {
	case Daily:
		return "every day"
	case Weekly:
		return "every week"
	case Monthly:
		return "every month"
	case Yearly:
		return "every year"
	case Weekdays:
		return "every weekday"
	default:
		return ""
	}
}

// ExcludeOccurrence removes one instance start from a recurring parent.
func (d *DB) ExcludeOccurrence(parentID string, start time.Time) {
	for i := range d.Events {
		if d.Events[i].ID != parentID {
			continue
		}
		for _, ex := range d.Events[i].ExDates {
			if ex.Equal(start) {
				return
			}
		}
		d.Events[i].ExDates = append(d.Events[i].ExDates, start)
		return
	}
}

// RestoreOccurrence undoes ExcludeOccurrence.
func (d *DB) RestoreOccurrence(parentID string, start time.Time) {
	for i := range d.Events {
		if d.Events[i].ID != parentID {
			continue
		}
		kept := d.Events[i].ExDates[:0]
		for _, ex := range d.Events[i].ExDates {
			if !ex.Equal(start) {
				kept = append(kept, ex)
			}
		}
		d.Events[i].ExDates = kept
		return
	}
}

// RemoveSeries deletes a recurring parent and every override that belongs to
// it. A plain event is removed by id alone.
func (d *DB) RemoveSeries(id string) {
	kept := d.Events[:0]
	for _, ev := range d.Events {
		if ev.ID == id || ev.SeriesID == id {
			continue
		}
		kept = append(kept, ev)
	}
	d.Events = kept
}

func truncDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}
