package view

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"

	"cal-tui/internal/model"
	"cal-tui/internal/theme"
)

// Styles ---------------------------------------------------------------
//
// A row is always assembled from segments that are each padded to their
// final width, so the sum of a row is exactly the requested width.
// Padding is rendered with the row background so no cell is left unpainted.

func fgStyle(t theme.Theme, hex string) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(hex))
}

func bgStyle(hex string) lipgloss.Style {
	return lipgloss.NewStyle().Background(lipgloss.Color(hex))
}

// pad clips s to w cells (ANSI aware, ellipsis on overflow) then pads it with
// spaces painted in base's background.
func pad(s string, w int, base lipgloss.Style) string {
	if w <= 0 {
		return ""
	}
	if lipgloss.Width(s) > w {
		s = clipANSI(s, w)
	}
	d := w - lipgloss.Width(s)
	if d <= 0 {
		return s
	}
	return s + "\x1b[0m" + base.Render(strings.Repeat(" ", d))
}

// clipANSI truncates a styled string to w display cells, appending an ellipsis.
func clipANSI(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= w {
		return s
	}
	limit := w - 1
	var b strings.Builder
	col := 0
	for i := 0; i < len(s); {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) && (s[j] < 0x40 || s[j] > 0x7e) {
				j++
			}
			if j < len(s) {
				j++
			}
			b.WriteString(s[i:j])
			i = j
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		rw := runewidth.RuneWidth(r)
		if col+rw > limit {
			break
		}
		b.WriteString(s[i : i+size])
		col += rw
		i += size
	}
	b.WriteString("…\x1b[0m")
	return b.String()
}

// clipPlain truncates unstyled text to w cells with an ellipsis.
func clipPlain(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= w {
		return s
	}
	if w == 1 {
		return "…"
	}
	var b strings.Builder
	col := 0
	for _, r := range s {
		rw := runewidth.RuneWidth(r)
		if col+rw > w-1 {
			break
		}
		b.WriteRune(r)
		col += rw
	}
	b.WriteString("…")
	return b.String()
}

// fit forces a rendered block to exactly w×h cells with background bg.
func fit(s string, w, h int, bg string) string {
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	base := bgStyle(bg)
	lines := strings.Split(s, "\n")
	out := make([]string, 0, h)
	for i := 0; i < h; i++ {
		var line string
		if i < len(lines) {
			line = lines[i]
		}
		out = append(out, pad(line, w, base))
	}
	return strings.Join(out, "\n")
}

// hline returns a styled horizontal rule of width w.
func hline(w int, ch string, base lipgloss.Style) string {
	if w <= 0 {
		return ""
	}
	u := ch
	if u == "" {
		u = " "
	}
	if lipgloss.Width(u) != 1 {
		u = " "
	}
	return base.Render(strings.Repeat(u, w))
}

// Theme/calendar plumbing ---------------------------------------------

func calSlot(o Options, name string) string {
	for _, c := range o.Cals {
		if c.Name == name {
			return c.Slot
		}
	}
	return ""
}

func eventColor(o Options, oc model.Occurrence) string {
	return o.Theme.Color(calSlot(o, oc.Event.Calendar))
}

// Time helpers --------------------------------------------------------

func clock(t time.Time) string {
	h, m := t.Hour(), t.Minute()
	suffix := "am"
	h12 := h
	if h >= 12 {
		suffix = "pm"
	}
	if h > 12 {
		h12 = h - 12
	}
	if h == 0 {
		h12 = 12
	}
	if m == 0 {
		return itoa(h12) + suffix
	}
	return itoa(h12) + ":" + two(m) + suffix
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [4]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func two(n int) string {
	if n < 10 {
		return "0" + itoa(n)
	}
	return itoa(n)
}

func sameDay(a, b time.Time) bool {
	y1, m1, d1 := a.Date()
	y2, m2, d2 := b.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}

// dayName returns "Today"/"Tomorrow" when applicable, else "".
func dayName(now, d time.Time) string {
	if sameDay(now, d) {
		return "Today"
	}
	if sameDay(now.AddDate(0, 0, 1), d) {
		return "Tomorrow"
	}
	return ""
}

func minutesOfDay(t time.Time) int { return t.Hour()*60 + t.Minute() }

// weekStartFor returns the first day of t's week honouring Options.WeekStart.
func weekStartFor(t time.Time, o Options) time.Time {
	return weekStartOf(t, o.WeekStart)
}

// weekStartOf returns the first day of t's week. start is 0 for Monday (the
// default) or 1 for Sunday, so the zero value of Options.WeekStart is correct.
func weekStartOf(t time.Time, start int) time.Time {
	d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	if start == 1 {
		return d.AddDate(0, 0, -int(d.Weekday()))
	}
	wd := int(d.Weekday())
	if wd == 0 {
		wd = 7
	}
	return d.AddDate(0, 0, -(wd - 1))
}

// weekdayLabels returns the display names in the configured week order.
func weekdayLabels(start int) []string {
	mon := []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	if start == 1 {
		return []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
	}
	return mon
}

// weekdayShort is the two-letter form for the compact mini-month header.
func weekdayShort(start int) string {
	if start == 1 {
		return " Su Mo Tu We Th Fr Sa"
	}
	return " Mo Tu We Th Fr Sa Su"
}

// StatusBar -----------------------------------------------------------

// StatusBar renders a one-line, width-cell status row. Left text is fg colored,
// the leader and right text are dim, and left is truncated first on overflow.
func StatusBar(t theme.Theme, width int, left, right string) string {
	if width <= 0 {
		return ""
	}
	base := bgStyle(t.Bg)
	if width == 1 {
		return hline(1, " ", base)
	}
	right = clipPlain(right, width)
	rw := lipgloss.Width(right)
	room := width - rw
	if room < 0 {
		room = 0
	}
	left = clipPlain(left, room)
	lw := lipgloss.Width(left)
	gap := room - lw

	var mid string
	switch {
	case gap <= 0:
		mid = ""
	case gap < 3:
		mid = strings.Repeat(" ", gap)
	default:
		mid = fgStyle(t, t.Dim).Render(" " + strings.Repeat("·", gap-2) + " ")
	}
	out := pad(fgStyle(t, t.Fg).Render(left), lw, base) +
		pad(mid, gap, base) +
		pad(fgStyle(t, t.Dim).Render(right), rw, base)
	return pad(out, width, base)
}

// finish renders the canvas and re-asserts the exact w×h contract.
func finish(c *canvas, o Options, w, h int) string {
	return fit(c.render(), w, h, o.Theme.Bg)
}
