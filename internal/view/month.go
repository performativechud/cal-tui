package view

import (
	"time"

	"github.com/charmbracelet/lipgloss"
)

// Month renders the month grid view.
func Month(o Options) string {
	w, h := o.Width, o.Height
	c := newCanvas(max(w, 0), max(h, 0), o.Theme.Bg)
	if w <= 0 || h <= 0 {
		return finish(c, o, w, h)
	}
	t := o.Theme

	// Header.
	left := PeriodLabel(1, o)
	right := "a add  enter open  [ prev  ] next  t today"
	c.put(0, 0, left, t.Fg, t.Bg)
	rx := w - lipgloss.Width(right)
	if rx > lipgloss.Width(left)+1 {
		c.put(rx, 0, right, t.Dim, t.Bg)
	}

	colW := w / 7
	cellW := func(i int) int {
		if i == 6 {
			return w - 6*colW
		}
		return colW
	}
	colX := func(i int) int { return i * colW }

	// Weekday row.
	if h > 1 {
		names := weekdayLabels(o.WeekStart)
		for i, n := range names {
			x := colX(i)
			cw := cellW(i)
			lx := x + (cw-lipgloss.Width(n))/2
			if lx < x {
				lx = x
			}
			c.put(lx, 1, n, t.Dim, t.Bg)
		}
	}

	g := MonthLayout(o)
	gridStart := g.GridStart
	gridTop := g.GridTop
	rows := g.Rows
	rowStart := g.RowStart
	_ = gridTop
	for r := 0; r < rows; r++ {
		y := rowStart(r)
		rh := rowStart(r+1) - y
		if y >= h || rh < 1 {
			continue
		}
		for i := 0; i < 7; i++ {
			day := gridStart.AddDate(0, 0, r*7+i)
			x := colX(i)
			cw := cellW(i)
			drawMonthCell(c, o, day, x, y, cw, rh)
		}
	}

	return finish(c, o, w, h)
}

func drawMonthCell(c *canvas, o Options, day time.Time, x, y, cw, ch int) {
	t := o.Theme
	inMonth := day.Month() == o.Cursor.Month() && day.Year() == o.Cursor.Year()
	cursor := sameDay(day, o.Cursor)
	today := sameDay(day, o.Now)

	bg := t.Bg
	sel := o.MonthSel && inDaySpan(day, o.MonthFrom, o.MonthTo)
	if cursor || sel {
		bg = t.Surface
	}
	c.fill(x, y, cw, ch, bg)
	if cw <= 0 || ch <= 0 {
		return
	}

	// Cursor cell: vertical rails mark the selection without eating a row.
	// Drawn below the day number so the digits stay readable.
	if (cursor || sel) && cw >= 3 && ch > 1 {
		for yy := y + 1; yy < y+ch; yy++ {
			c.put(x, yy, "▏", t.Border, bg)
			c.put(x+cw-1, yy, "▕", t.Border, bg)
		}
	}

	num := itoa(day.Day())
	numFg := t.Fg
	if !inMonth {
		numFg = t.Dim
	}
	if today {
		sq := " " + num + " "
		c.fill(x, y, lipgloss.Width(sq), 1, t.Accent)
		c.put(x, y, sq, t.AccentFg, t.Accent)
	} else if cursor {
		c.put(x, y, num, t.Accent, bg)
	} else {
		c.put(x, y, num, numFg, bg)
	}

	if ch < 2 || cw < 4 {
		return
	}
	occs := dayEvents(o, day)
	line := y + 1
	room := ch - 1 // rows below the day number
	if room < 1 {
		return
	}
	shown := monthShownPills(len(occs), ch)
	for i := 0; i < shown; i++ {
		oc := occs[i]
		col := eventColor(o, oc)
		txt := "● " + clipPlain(oc.Event.Title, max(cw-5, 1))
		c.put(x+1, line, txt, col, bg)
		line++
	}
	if shown < len(occs) && line < y+ch {
		c.put(x+1, line, clipPlain("+"+itoa(len(occs)-shown)+" more", max(cw-4, 1)), t.Dim, bg)
	}
}

// inDaySpan reports whether day falls inside the inclusive day range.
func inDaySpan(day, from, to time.Time) bool {
	d := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
	f := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, from.Location())
	t := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, to.Location())
	if t.Before(f) {
		f, t = t, f
	}
	return !d.Before(f) && !d.After(t)
}
