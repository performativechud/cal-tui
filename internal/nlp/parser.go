// Package nlp parses free-text event drafts.
package nlp

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"cal-tui/internal/model"
)

// Result is a parsed event draft.
type Result struct {
	Title      string
	Calendar   string
	Start      time.Time
	End        time.Time
	AllDay     bool
	Recurrence model.Recurrence
	// RecurInterval is "every N <unit>"; zero means one.
	RecurInterval int
	// RecurCount limits the series to N occurrences; zero means forever.
	RecurCount int
	// RecurUntil is an optional last day of the series; zero means forever.
	RecurUntil time.Time
	Matched    []string
	Valid      bool
}

var monthNames = map[string]time.Month{
	"jan": time.January, "january": time.January,
	"feb": time.February, "february": time.February,
	"mar": time.March, "march": time.March,
	"apr": time.April, "april": time.April,
	"may": time.May,
	"jun": time.June, "june": time.June,
	"jul": time.July, "july": time.July,
	"aug": time.August, "august": time.August,
	"sep": time.September, "sept": time.September, "september": time.September,
	"oct": time.October, "october": time.October,
	"nov": time.November, "november": time.November,
	"dec": time.December, "december": time.December,
}

var weekdayNames = map[string]time.Weekday{
	"sun": time.Sunday, "sunday": time.Sunday,
	"mon": time.Monday, "monday": time.Monday,
	"tue": time.Tuesday, "tues": time.Tuesday, "tuesday": time.Tuesday,
	"wed": time.Wednesday, "wednesday": time.Wednesday,
	"thu": time.Thursday, "thur": time.Thursday, "thurs": time.Thursday, "thursday": time.Thursday,
	"fri": time.Friday, "friday": time.Friday,
	"sat": time.Saturday, "saturday": time.Saturday,
}

// Parse turns free text into an event draft. now is the reference clock.
func Parse(input string, now time.Time, calendars []string) Result {
	words := strings.Fields(input)
	used := make([]bool, len(words))
	var matched []string

	res := Result{}
	day := truncDay(now)
	daySet := false
	weekdaySet := false
	var start time.Time
	startSet := false
	var end time.Time
	endSet := false
	var dur time.Duration
	durSet := false
	allDay := false
	var endDay time.Time
	rangeSet := false
	var rec model.Recurrence
	recurInterval := 0
	recurCount := 0
	var recurUntil time.Time

	consume := func(i int, n int) {
		for k := i; k < i+n && k < len(words); k++ {
			used[k] = true
			matched = append(matched, words[k])
		}
	}

	for i := 0; i < len(words); i++ {
		if used[i] {
			continue
		}
		w := strings.ToLower(words[i])
		next := ""
		if i+1 < len(words) {
			next = strings.ToLower(words[i+1])
		}

		// Calendar tag, alone (@work) or attached to the preceding token
		// (10am@personal). When attached, strip the tag and keep parsing the
		// prefix as a time or number.
		if at := strings.IndexByte(w, '@'); at >= 0 {
			if name, ok := matchCalendar(w[at+1:], calendars); ok {
				res.Calendar = name
				matched = append(matched, words[i][at:])
				if at == 0 {
					used[i] = true
					continue
				}
				words[i] = words[i][:at]
				w = strings.ToLower(words[i])
			}
		}

		// all day
		if w == "all" && next == "day" {
			allDay = true
			consume(i, 2)
			continue
		}

		// Recurrence: every day / every weekday / every week / every monday.
		if w == "everyday" {
			rec = model.Daily
			consume(i, 1)
			continue
		}
		if w == "every" && next != "" {
			// "every 2 weeks" -> interval form.
			if n, err := strconv.Atoi(next); err == nil && n > 0 && i+2 < len(words) {
				unit := strings.ToLower(words[i+2])
				if r, ok := unitRecurrence(unit); ok {
					rec = r
					recurInterval = n
					consume(i, 3)
					continue
				}
			}
			switch next {
			case "day":
				rec = model.Daily
				consume(i, 2)
				continue
			case "weekday", "weekdays":
				rec = model.Weekdays
				consume(i, 2)
				continue
			case "week":
				if i+2 < len(words) && strings.ToLower(words[i+2]) == "day" {
					rec = model.Weekdays
					consume(i, 3)
				} else {
					rec = model.Weekly
					consume(i, 2)
				}
				continue
			case "month":
				rec = model.Monthly
				consume(i, 2)
				continue
			case "year":
				rec = model.Yearly
				consume(i, 2)
				continue
			}
			if wd, ok := weekdayNames[next]; ok {
				rec = model.Weekly
				day = weekdayFrom(now, wd, false)
				daySet, weekdaySet = true, true
				consume(i, 2)
				continue
			}
		}

		// Series end: "until <date>" or "for <n> times".
		if w == "until" && i+1 < len(words) {
			if d, n, ok := parseDateWith(words, i+1, now, nearestYear); ok {
				recurUntil = d.AddDate(0, 0, 1) // inclusive day
				consume(i, 1+n)
				continue
			}
		}
		if w == "for" && next != "" {
			if n, err := strconv.Atoi(next); err == nil && n > 0 &&
				i+2 < len(words) && strings.HasPrefix(strings.ToLower(words[i+2]), "time") {
				recurCount = n
				consume(i, 3)
				continue
			}
		}
		if w == "times" && i > 0 && !used[i-1] {
			if n, err := strconv.Atoi(strings.ToLower(words[i-1])); err == nil && n > 0 {
				recurCount = n
				consume(i-1, 2)
				continue
			}
		}

		// next week => +7 days from today
		if w == "next" && next == "week" {
			day = truncDay(now).AddDate(0, 0, 7)
			daySet = true
			consume(i, 2)
			continue
		}

		// next <weekday>
		if w == "next" && next != "" {
			if wd, ok := weekdayNames[next]; ok {
				day = weekdayFrom(now, wd, true)
				daySet, weekdaySet = true, true
				consume(i, 2)
				continue
			}
		}

		// Relative words.
		switch w {
		case "today":
			day = truncDay(now)
			daySet = true
			consume(i, 1)
			continue
		case "tomorrow":
			day = truncDay(now).AddDate(0, 0, 1)
			daySet = true
			consume(i, 1)
			continue
		case "yesterday":
			day = truncDay(now).AddDate(0, 0, -1)
			daySet = true
			consume(i, 1)
			continue
		case "tonight":
			day = truncDay(now)
			daySet = true
			start = time.Date(day.Year(), day.Month(), day.Day(), 20, 0, 0, 0, day.Location())
			startSet = true
			consume(i, 1)
			continue
		}

		// Weekday name.
		if wd, ok := weekdayNames[w]; ok {
			day = weekdayFrom(now, wd, false)
			daySet, weekdaySet = true, true
			consume(i, 1)
			continue
		}

		// Explicit date range: "Jan 5 - 7" or "Jan 30 - Feb 2".
		if d1, d2, n, ok := parseDateRange(words, i, now); ok {
			day = d1
			endDay = d2
			daySet, rangeSet = true, true
			consume(i, n)
			continue
		}

		// Explicit date: ISO, slash, month/day or day+month across tokens.
		if d, n, ok := parseDate(words, i, now); ok {
			day = d
			daySet = true
			consume(i, n)
			continue
		}

		// Time range (single token like 9-10am or 9am-10:30am).
		if sh, sm, eh, em, ok := parseRange(w); ok {
			start = time.Date(day.Year(), day.Month(), day.Day(), sh, sm, 0, 0, day.Location())
			end = time.Date(day.Year(), day.Month(), day.Day(), eh, em, 0, 0, day.Location())
			startSet, endSet = true, true
			consume(i, 1)
			continue
		}

		// Time range spread over tokens: 9:30am - 10:30am.
		if sh, sm, eh, em, n, ok := parseRangeSpread(words, i); ok {
			start = time.Date(day.Year(), day.Month(), day.Day(), sh, sm, 0, 0, day.Location())
			end = time.Date(day.Year(), day.Month(), day.Day(), eh, em, 0, 0, day.Location())
			startSet, endSet = true, true
			consume(i, n)
			continue
		}

		// Time: number followed by a separate am/pm, or a single token.
		if n, err := strconv.Atoi(w); err == nil && (next == "am" || next == "pm") {
			h := n % 12
			if next == "pm" {
				h += 12
			}
			start = time.Date(day.Year(), day.Month(), day.Day(), h, 0, 0, 0, day.Location())
			startSet = true
			consume(i, 2)
			continue
		}
		if h, m, ok := parseClock(w); ok {
			start = time.Date(day.Year(), day.Month(), day.Day(), h, m, 0, 0, day.Location())
			startSet = true
			consume(i, 1)
			continue
		}

		// Duration: 30m, 1h, 1.5h.
		if d, ok := parseDuration(w); ok {
			dur = d
			durSet = true
			consume(i, 1)
			continue
		}

		// Explicit "no repeat" / "once" clears any recurrence, for edit.
		if (w == "once" || w == "never") && next == "repeat" {
			rec = model.Once
			recurInterval, recurCount, recurUntil = 0, 0, time.Time{}
			consume(i, 2)
			continue
		}
		if w == "once" {
			rec = model.Once
			recurInterval, recurCount, recurUntil = 0, 0, time.Time{}
			consume(i, 1)
			continue
		}
	}

	// Title.
	var titleParts []string
	for i, w := range words {
		if !used[i] {
			titleParts = append(titleParts, w)
		}
	}
	title := strings.Join(titleParts, " ")
	title = strings.TrimRight(title, " \u00b7-")
	title = strings.TrimSpace(title)
	res.Title = title
	res.Matched = matched
	res.Valid = title != ""

	// Resolve date/time defaults.
	if !daySet {
		day = truncDay(now)
	}
	// A date may appear after its time ("design review 2-3pm fri"). Move the
	// parsed clock times onto the resolved day.
	if daySet && startSet {
		start = time.Date(day.Year(), day.Month(), day.Day(), start.Hour(), start.Minute(), 0, 0, day.Location())
		if endSet {
			end = time.Date(day.Year(), day.Month(), day.Day(), end.Hour(), end.Minute(), 0, 0, day.Location())
		}
	}

	res.Recurrence = rec
	res.RecurInterval = recurInterval
	res.RecurCount = recurCount
	res.RecurUntil = recurUntil
	// A weekday series always begins on a weekday.
	if rec == model.Weekdays {
		for day.Weekday() == time.Saturday || day.Weekday() == time.Sunday {
			day = day.AddDate(0, 0, 1)
		}
	}

	if allDay || rangeSet {
		res.AllDay = true
		res.Start = day
		res.End = day.AddDate(0, 0, 1)
		if rangeSet && endDay.After(day) {
			res.End = endDay.AddDate(0, 0, 1)
		}
		return res
	}

	if !startSet {
		if daySet {
			start = time.Date(day.Year(), day.Month(), day.Day(), 9, 0, 0, 0, day.Location())
		} else {
			start = now.Truncate(time.Hour).Add(time.Hour)
		}
		startSet = true
	}

	// A bare time already past today means tomorrow.
	if !daySet && start.Before(now) {
		start = start.AddDate(0, 0, 1)
		if endSet {
			end = end.AddDate(0, 0, 1)
		}
	}

	if weekdaySet && start.Before(now) && sameDay(start, now) {
		start = start.AddDate(0, 0, 7)
		if endSet {
			end = end.AddDate(0, 0, 7)
		}
	}
	if rec == model.Weekdays {
		for start.Weekday() == time.Saturday || start.Weekday() == time.Sunday {
			start = start.AddDate(0, 0, 1)
		}
	}

	switch {
	case endSet:
		res.End = end
	case durSet:
		res.End = start.Add(dur)
	default:
		res.End = start.Add(45 * time.Minute)
	}
	res.Start = start
	if !res.End.After(res.Start) {
		res.End = res.Start.Add(45 * time.Minute)
	}
	return res
}

// Preview is the one-line live preview under the input.
func Preview(input string, now time.Time, calendars []string) string {
	r := Parse(input, now, calendars)
	var b strings.Builder
	b.WriteString("\"")
	b.WriteString(r.Title)
	b.WriteString("\" \u00b7 ")
	b.WriteString(r.Start.Format("Mon Jan 2"))
	b.WriteString(" \u00b7 ")
	if r.AllDay {
		b.WriteString("all day")
	} else {
		b.WriteString(clockLabel(r.Start))
	}
	if r.Calendar != "" {
		b.WriteString(" \u00b7 ")
		b.WriteString(r.Calendar)
	}
	if r.Recurrence != model.Once {
		b.WriteString(" \u00b7 \u21bb ")
		b.WriteString(model.RecurrenceLabel(r.Recurrence))
	}
	return b.String()
}

// clockLabel formats a time as lowercase am/pm without a leading zero.
func clockLabel(t time.Time) string {
	h, m := t.Hour(), t.Minute()
	suffix := "am"
	if h >= 12 {
		suffix = "pm"
	}
	h %= 12
	if h == 0 {
		h = 12
	}
	if m == 0 {
		return fmt.Sprintf("%d%s", h, suffix)
	}
	return fmt.Sprintf("%d:%02d%s", h, m, suffix)
}

func truncDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func sameDay(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
}

// unitRecurrence maps a recurrence unit word to its rule.
func unitRecurrence(unit string) (model.Recurrence, bool) {
	switch unit {
	case "day", "days":
		return model.Daily, true
	case "week", "weeks":
		return model.Weekly, true
	case "month", "months":
		return model.Monthly, true
	case "year", "years":
		return model.Yearly, true
	}
	return model.Once, false
}

// matchCalendar maps a @tag (case-insensitive) to the stored calendars.
func matchCalendar(name string, calendars []string) (string, bool) {
	for _, c := range calendars {
		if strings.EqualFold(c, name) {
			return c, true
		}
	}
	return "", false
}

// weekdayFrom resolves the next occurrence of wd. When strict is true and the
// candidate is today, it moves a full week ahead.
func weekdayFrom(now time.Time, wd time.Weekday, strict bool) time.Time {
	d := (int(wd) - int(now.Weekday()) + 7) % 7
	if strict && d == 0 {
		d = 7
	}
	return truncDay(now).AddDate(0, 0, d)
}

// parseDate handles ISO dates, slash dates, and month/day or day+month pairs.
func parseDate(words []string, i int, now time.Time) (time.Time, int, bool) {
	return parseDateWith(words, i, now, futureYear)
}

// parseDateWith is parseDate with a pluggable year picker for bare dates that
// omit the year (e.g. "dec 1"): futureYear rolls forward, nearestYear snaps.
func parseDateWith(words []string, i int, now time.Time, pickYear func(time.Month, int, time.Time) int) (time.Time, int, bool) {
	w := strings.ToLower(words[i])

	if parts := strings.Split(w, "-"); len(parts) == 3 {
		if y, err1 := strconv.Atoi(parts[0]); err1 == nil && len(parts[0]) == 4 {
			if m, err2 := strconv.Atoi(parts[1]); err2 == nil {
				if d, err3 := strconv.Atoi(parts[2]); err3 == nil && validDay(y, time.Month(m), d) {
					return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.Local), 1, true
				}
			}
		}
	}
	if parts := strings.Split(w, "/"); len(parts) == 2 {
		if m, err1 := strconv.Atoi(parts[0]); err1 == nil {
			if d, err2 := strconv.Atoi(parts[1]); err2 == nil {
				y := pickYear(time.Month(m), d, now)
				if validDay(y, time.Month(m), d) {
					return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.Local), 1, true
				}
			}
		}
	}

	// month name then day, or day then month name. An optional trailing year
	// is consumed and used; without one, a past date rolls to next year.
	if m, ok := monthNames[w]; ok && i+1 < len(words) {
		if d, err := strconv.Atoi(words[i+1]); err == nil {
			n, y, explicit := 2, now.Year(), false
			if i+2 < len(words) {
				if yy, err := strconv.Atoi(words[i+2]); err == nil && len(words[i+2]) == 4 {
					y, n, explicit = yy, 3, true
				}
			}
			if !explicit {
				y = pickYear(m, d, now)
			}
			if validDay(y, m, d) {
				return time.Date(y, m, d, 0, 0, 0, 0, time.Local), n, true
			}
		}
	}
	if d, err := strconv.Atoi(w); err == nil && i+1 < len(words) {
		if m, ok := monthNames[strings.ToLower(words[i+1])]; ok {
			n, y, explicit := 2, now.Year(), false
			if i+2 < len(words) {
				if yy, err := strconv.Atoi(words[i+2]); err == nil && len(words[i+2]) == 4 {
					y, n, explicit = yy, 3, true
				}
			}
			if !explicit {
				y = pickYear(m, d, now)
			}
			if validDay(y, m, d) {
				return time.Date(y, m, d, 0, 0, 0, 0, time.Local), n, true
			}
		}
	}
	return time.Time{}, 0, false
}

// futureYear picks this year, or the next valid year when the date is past.
func futureYear(m time.Month, d int, now time.Time) int {
	today := truncDay(now)
	y := now.Year()
	for i := 0; i < 8; i++ {
		if validDay(y, m, d) {
			if !time.Date(y, m, d, 0, 0, 0, 0, time.Local).Before(today) {
				return y
			}
		}
		y++
	}
	return y
}

// nearestYear picks the year that puts m/d closest to now. Used for "until"
// dates so "until dec 1" on Dec 15 means the recent Dec 1, not next year.
func nearestYear(m time.Month, d int, now time.Time) int {
	today := truncDay(now)
	best, bestGap := now.Year(), time.Duration(1<<62)
	for _, y := range []int{now.Year() - 1, now.Year(), now.Year() + 1} {
		if !validDay(y, m, d) {
			continue
		}
		t := time.Date(y, m, d, 0, 0, 0, 0, time.Local)
		gap := t.Sub(today)
		if gap < 0 {
			gap = -gap
		}
		if gap < bestGap {
			best, bestGap = y, gap
		}
	}
	return best
}

// parseDateRange parses "Jan 5 - 7", "Jan 30 - Feb 2" or two ISO dates joined
// by a dash or "to". The end date is inclusive.
func parseDateRange(words []string, i int, now time.Time) (time.Time, time.Time, int, bool) {
	// Same-month compact form: "Jan 5-7" or "Jan 5–7".
	if m, ok := monthNames[strings.ToLower(words[i])]; ok && i+1 < len(words) {
		if a, b, ok := parseDayRangeToken(words[i+1]); ok {
			y := futureYear(m, a, now)
			if validDay(y, m, a) && validDay(y, m, b) && b >= a {
				return time.Date(y, m, a, 0, 0, 0, 0, time.Local),
					time.Date(y, m, b, 0, 0, 0, 0, time.Local), 2, true
			}
		}
	}
	d1, n1, ok := parseDate(words, i, now)
	if !ok || i+n1 >= len(words) {
		return time.Time{}, time.Time{}, 0, false
	}
	sep := strings.ToLower(words[i+n1])
	if sep != "-" && sep != "\u2013" && sep != "to" {
		return time.Time{}, time.Time{}, 0, false
	}
	j := i + n1 + 1
	if j >= len(words) {
		return time.Time{}, time.Time{}, 0, false
	}
	if d2, n2, ok := parseDate(words, j, now); ok {
		if !d2.After(d1) {
			d2 = d2.AddDate(1, 0, 0)
		}
		return d1, d2, n1 + 1 + n2, true
	}
	if day, err := strconv.Atoi(words[j]); err == nil && validDay(d1.Year(), d1.Month(), day) {
		d2 := time.Date(d1.Year(), d1.Month(), day, 0, 0, 0, 0, d1.Location())
		if day < d1.Day() {
			return time.Time{}, time.Time{}, 0, false
		}
		return d1, d2, n1 + 2, true
	}
	return time.Time{}, time.Time{}, 0, false
}

// parseDayRangeToken parses "5-7" or "5–7" into day numbers.
func parseDayRangeToken(s string) (int, int, bool) {
	idx := strings.IndexAny(s, "-\u2013")
	if idx <= 0 || idx >= len(s)-1 {
		return 0, 0, false
	}
	a, err1 := strconv.Atoi(s[:idx])
	b, err2 := strconv.Atoi(s[idx+1:])
	if err1 != nil || err2 != nil {
		return 0, 0, false
	}
	return a, b, true
}

func validDay(year int, m time.Month, d int) bool {
	if m < 1 || m > 12 || d < 1 {
		return false
	}
	return d <= time.Date(year, m+1, 0, 0, 0, 0, 0, time.Local).Day()
}

// parseClock parses 9am, 9:30am, 10pm, 14:30, noon, midnight.
func parseClock(s string) (int, int, bool) {
	if s == "noon" {
		return 12, 0, true
	}
	if s == "midnight" {
		return 0, 0, true
	}
	mer := ""
	if strings.HasSuffix(s, "am") || strings.HasSuffix(s, "pm") {
		mer = s[len(s)-2:]
		s = s[:len(s)-2]
	}
	if s == "" {
		return 0, 0, false
	}
	var h, m int
	if idx := strings.IndexByte(s, ':'); idx >= 0 {
		hh, err1 := strconv.Atoi(s[:idx])
		mm, err2 := strconv.Atoi(s[idx+1:])
		if err1 != nil || err2 != nil {
			return 0, 0, false
		}
		h, m = hh, mm
	} else {
		hh, err := strconv.Atoi(s)
		if err != nil {
			return 0, 0, false
		}
		h = hh
	}
	if mer == "am" {
		h %= 12
	} else if mer == "pm" {
		h = h%12 + 12
	}
	if h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, 0, false
	}
	return h, m, true
}

// parseRange parses 9-10am or 9am-10:30am.
func parseRange(s string) (int, int, int, int, bool) {
	idx := strings.IndexByte(s, '-')
	if idx <= 0 || idx >= len(s)-1 {
		return 0, 0, 0, 0, false
	}
	left, right := s[:idx], s[idx+1:]
	sh, sm, ok := parseClock(left)
	if !ok {
		return 0, 0, 0, 0, false
	}
	eh, em, ok := parseClock(right)
	if !ok {
		return 0, 0, 0, 0, false
	}
	// If the right side carries meridiem and the left does not, mirror it.
	if !hasMeridiem(left) && hasMeridiem(right) {
		if strings.HasSuffix(right, "pm") && sh < 12 {
			sh = sh%12 + 12
		} else if strings.HasSuffix(right, "am") && sh == 12 {
			sh = 0
		}
	}
	return sh, sm, eh, em, true
}

func hasMeridiem(s string) bool {
	return strings.HasSuffix(s, "am") || strings.HasSuffix(s, "pm")
}

// parseRangeSpread parses ranges split across tokens: "9:30am - 10:30am",
// "9 - 10am", or "9am to 10am".
func parseRangeSpread(words []string, i int) (int, int, int, int, int, bool) {
	if i+2 >= len(words) {
		return 0, 0, 0, 0, 0, false
	}
	sep := strings.ToLower(words[i+1])
	if sep != "-" && sep != "\u2013" && sep != "to" {
		return 0, 0, 0, 0, 0, false
	}
	if i+2 >= len(words) {
		return 0, 0, 0, 0, 0, false
	}
	left := strings.ToLower(words[i])
	right := strings.ToLower(words[i+2])
	sh, sm, ok := parseClock(left)
	if !ok {
		return 0, 0, 0, 0, 0, false
	}
	eh, em, ok := parseClock(right)
	if !ok {
		return 0, 0, 0, 0, 0, false
	}
	if !hasMeridiem(left) && hasMeridiem(right) {
		if strings.HasSuffix(right, "pm") && sh < 12 {
			sh = sh%12 + 12
		} else if strings.HasSuffix(right, "am") && sh == 12 {
			sh = 0
		}
	}
	return sh, sm, eh, em, 3, true
}

// parseDuration parses 30m, 1h, 1.5h.
func parseDuration(s string) (time.Duration, bool) {
	if len(s) < 2 {
		return 0, false
	}
	unit := s[len(s)-1]
	num := s[:len(s)-1]
	var mult time.Duration
	switch unit {
	case 'm':
		mult = time.Minute
	case 'h':
		mult = time.Hour
	default:
		return 0, false
	}
	f, err := strconv.ParseFloat(num, 64)
	if err != nil || f <= 0 {
		return 0, false
	}
	return time.Duration(f * float64(mult)), true
}
