package view

import (
	"time"

	"github.com/charmbracelet/lipgloss"

	"cal-tui/internal/model"
)

// Sidebar renders the left pane: mini month, calendars, upcoming.
func Sidebar(o Options, width int, upcoming []model.Occurrence) string {
	w := width
	h := o.Height
	c := newCanvas(max(width, 0), max(h, 0), o.Theme.Bg)
	if width <= 0 || h <= 0 {
		return finish(c, o, w, h)
	}
	t := o.Theme
	y := 0

	c.put(0, y, "Calendars", t.Fg, t.Bg)
	y++
	y = drawMiniMonth(c, o, y)

	// Separator + calendar list.
	if y < h {
		c.rule(0, y, w, t.Border)
		y++
	}
	for _, cal := range o.Cals {
		if y >= h {
			break
		}
		dot := "●"
		fg := t.Color(cal.Slot)
		if !cal.Visible {
			dot = "○"
			fg = t.Dim
		}
		c.put(0, y, dot, fg, t.Bg)
		c.put(2, y, clipPlain(cal.Name, max(w-2, 1)), fg, t.Bg)
		y++
	}

	// Separator + upcoming.
	if y < h {
		c.rule(0, y, w, t.Border)
		y++
	}
	if y < h {
		c.put(0, y, "Upcoming", t.Dim, t.Bg)
		y++
	}
	for n, oc := range upcoming {
		if n >= 5 || y >= h {
			break
		}
		drawUpcoming(c, o, oc, y, w)
		y++
	}

	return finish(c, o, w, h)
}

// drawMiniMonth paints the mini calendar starting at row y, returning next row.
func drawMiniMonth(c *canvas, o Options, y int) int {
	t := o.Theme
	h := c.h
	c.put(0, y, o.Cursor.Format("January 2006"), t.Fg, t.Bg)
	y++
	if y >= h {
		return y
	}
	c.put(0, y, weekdayShort(o.WeekStart), t.Dim, t.Bg)
	y++

	first := time.Date(o.Cursor.Year(), o.Cursor.Month(), 1, 0, 0, 0, 0, o.Cursor.Location())
	gridStart := weekStartFor(first, o)
	last := first.AddDate(0, 1, -1)
	days := int(last.Sub(gridStart).Hours()/24) + 1
	weeks := (days + 6) / 7

	for wk := 0; wk < weeks && y < h; wk++ {
		for i := 0; i < 7; i++ {
			day := gridStart.AddDate(0, 0, wk*7+i)
			x := i * 3
			num := itoa(day.Day())
			cell := " " + num + " "
			fg := t.Fg
			bg := t.Bg
			switch {
			case day.Month() != o.Cursor.Month():
				fg = t.Dim
				cell = " " + num + " "
			case sameDay(day, o.Cursor):
				fg = t.AccentFg
				bg = t.Accent
				c.fill(x, y, 3, 1, bg)
			case sameDay(day, o.Now):
				fg = t.Accent
			}
			c.put(x, y, cell, fg, bg)
		}
		y++
	}
	return y
}

func drawUpcoming(c *canvas, o Options, oc model.Occurrence, y, w int) {
	t := o.Theme
	col := eventColor(o, oc)
	day := oc.Start.Format("Mon")
	timeStr := clock(oc.Start)
	if oc.AllDay {
		timeStr = "all day"
	}
	tw := lipgloss.Width(timeStr)
	dw := lipgloss.Width(day)
	x := w - tw - 1 - dw
	if x < 5 {
		x = 5
	}
	c.put(0, y, "●", col, t.Bg)
	c.put(2, y, clipPlain(oc.Event.Title, max(x-3, 1)), t.Fg, t.Bg)
	if x+tw+1+dw <= w {
		c.put(x, y, timeStr, t.Fg, t.Bg)
		c.put(x+tw+1, y, day, t.Dim, t.Bg)
	}
}
