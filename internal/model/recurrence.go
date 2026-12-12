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
	allDayDays := 1
	if ev.AllDay {
		allDayDays = AllDaySpanDays(ev)
	}
	interval := ev.RecurInterval
	if interval < 1 {
		interval = 1
	}
	limit := ev.RecurCount
	generated := 0

	var out []Occurrence
	emit := func(start time.Time) bool {
		if !ev.RecUntil.IsZero() && truncDay(start).After(truncDay(ev.RecUntil)) {
			return false
		}
		generated++
		if limit > 0 && generated > limit {
			return false
		}
		for _, ex := range ev.ExDates {
			if start.Equal(ex) {
				return limit <= 0 || generated < limit // excluded instance still counts
			}
		}
		var end time.Time
		if ev.AllDay {
			end = start.AddDate(0, 0, allDayDays)
		} else {
			end = start.Add(dur)
		}
		if start.Before(to) && end.After(from) {
			out = append(out, Occurrence{Event: ev, Start: start, End: end, AllDay: ev.AllDay})
		}
		return limit <= 0 || generated < limit
	}

	loc := ev.Start.Location()
	base := truncDay(ev.Start)
	fromDay := truncDay(from)
	dayDiff := daysBetween(base, fromDay)

	switch ev.Recurrence {
	case Daily:
		cur := ev.Start
		if limit == 0 && dayDiff > 2 {
			steps := (dayDiff - 2) / interval
			cur = cur.AddDate(0, 0, steps*interval)
		}
		for i := 0; i < 100000 && cur.Before(to); i++ {
			if !emit(cur) {
				return out
			}
			cur = cur.AddDate(0, 0, interval)
		}
	case Weekdays:
		cur := ev.Start
		if limit == 0 && dayDiff > 2 {
			cur = cur.AddDate(0, 0, dayDiff-2)
		}
		for i := 0; i < 100000 && cur.Before(to); i++ {
			if wd := cur.Weekday(); wd != time.Saturday && wd != time.Sunday {
				week := daysBetween(base, truncDay(cur)) / 7
				if week%interval == 0 && !emit(cur) {
					return out
				}
			}
			cur = cur.AddDate(0, 0, 1)
		}
	case Weekly:
		cur := ev.Start
		if limit == 0 {
			if weekDiff := dayDiff / 7; weekDiff > 1 {
				steps := (weekDiff - 1) / interval
				cur = cur.AddDate(0, 0, steps*interval*7)
			}
		}
		for i := 0; i < 100000 && cur.Before(to); i++ {
			if !emit(cur) {
				return out
			}
			cur = cur.AddDate(0, 0, 7*interval)
		}
	case Monthly:
		if !emit(ev.Start) {
			return out
		}
		hour, min, sec := ev.Start.Clock()
		y, m := ev.Start.Year(), int(ev.Start.Month())
		if limit == 0 {
			step := (from.Year()-y)*12 + int(from.Month()) - m
			if step > 1 {
				offset := ((step - 1) / interval) * interval
				total := (y * 12) + m - 1 + offset
				y, m = total/12, total%12+1
			}
		}
		for i := 0; i < 100000; i++ {
			day := monthDay(y, m, ev)
			if day == 0 {
				// Month has no such day: skip it.
				m += interval
				for m > 12 {
					m -= 12
					y++
				}
				continue
			}
			cur := time.Date(y, time.Month(m), day, hour, min, sec, 0, loc)
			if !cur.Before(to) {
				break
			}
			if cur.After(ev.Start) && !emit(cur) {
				break
			}
			m += interval
			for m > 12 {
				m -= 12
				y++
			}
		}
	case Yearly:
		if !emit(ev.Start) {
			return out
		}
		hour, min, sec := ev.Start.Clock()
		startY := ev.Start.Year()
		y := startY
		if limit == 0 {
			first := from.Year()
			if first > startY+1 {
				y = startY + ((first - 1 - startY) / interval * interval)
			}
		}
		for i := 0; i < 100000; i++ {
			cur := time.Date(y, ev.Start.Month(), ev.Start.Day(), hour, min, sec, 0, loc)
			if cur.Month() != ev.Start.Month() {
				y += interval
				continue
			}
			if !cur.Before(to) {
				break
			}
			if cur.After(ev.Start) && !emit(cur) {
				break
			}
			y += interval
		}
	default: // Once
		emit(ev.Start)
	}
	return out
}

// AllDaySpanDays is the exclusive day span of an all-day event, at least one.
func AllDaySpanDays(ev Event) int {
	if !ev.End.After(ev.Start) {
		return 1
	}
	n := daysBetween(truncDay(ev.Start), truncDay(ev.End))
	if n < 1 {
		return 1
	}
	return n
}

// monthDay resolves a monthly occurrence day, including negative BYMONTHDAY.
func monthDay(year, month int, ev Event) int {
	last := time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.Local).Day()
	if ev.RecurMonthDay == 0 {
		if ev.Start.Day() > last {
			return 0
		}
		return ev.Start.Day()
	}
	if ev.RecurMonthDay > 0 {
		if ev.RecurMonthDay > last {
			return 0
		}
		return ev.RecurMonthDay
	}
	day := last + 1 + ev.RecurMonthDay
	if day < 1 {
		return 0
	}
	return day
}

// daysBetween counts calendar days from a to b, ignoring DST shifts.
func daysBetween(a, b time.Time) int {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	start := time.Date(ay, am, ad, 0, 0, 0, 0, time.UTC)
	end := time.Date(by, bm, bd, 0, 0, 0, 0, time.UTC)
	return int(end.Sub(start).Hours() / 24)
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
