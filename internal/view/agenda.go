package view

import (
	"time"

	"github.com/charmbracelet/lipgloss"

	"cal-tui/internal/model"
)

const agendaTimeCol = 17

// Agenda renders the agenda list view.
func Agenda(o Options) string {
	w, h := o.Width, o.Height
	c := newCanvas(max(w, 0), max(h, 0), o.Theme.Bg)
	if w <= 0 || h <= 0 {
		return finish(c, o, w, h)
	}
	t := o.Theme

	left := PeriodLabel(2, o)
	right := "a add  enter open  / search"
	c.put(0, 0, left, t.Fg, t.Bg)
	rx := w - lipgloss.Width(right)
	if rx > lipgloss.Width(left)+1 {
		c.put(rx, 0, right, t.Dim, t.Bg)
	}

	start := time.Date(o.Cursor.Year(), o.Cursor.Month(), o.Cursor.Day(), 0, 0, 0, 0, o.Cursor.Location())
	y := 1
	rowIdx := 0
	for d := 0; d < 14; d++ {
		day := start.AddDate(0, 0, d)
		occs := dayEvents(o, day)
		if len(occs) == 0 {
			continue
		}
		sep := 0
		if y > 1 {
			sep = 1
		}
		// Keep a section header with at least one row, never orphaned.
		if y+sep+2 > h {
			break
		}
		y += sep
		c.put(0, y, sectionLabel(o.Now, day), t.Fg, t.Bg)
		y++
		for _, oc := range occs {
			if y >= h {
				break
			}
			selected := rowIdx == o.AgendaRow
			drawAgendaRow(c, o, oc, y, selected)
			rowIdx++
			y++
		}
	}

	return finish(c, o, w, h)
}

func sectionLabel(now, day time.Time) string {
	date := day.Format("Monday, January 2")
	if head := dayName(now, day); head != "" {
		return head + " · " + date
	}
	return date
}

func drawAgendaRow(c *canvas, o Options, oc model.Occurrence, y int, selected bool) {
	t := o.Theme
	rowBg := t.Bg
	titleFg := t.Fg
	timeFg := t.Dim
	if selected {
		rowBg = t.Surface
		titleFg = t.Accent
		timeFg = t.Accent
		c.fill(0, y, o.Width, 1, rowBg)
	}
	timeCol := "all day"
	if !oc.AllDay {
		timeCol = clock(oc.Start) + " - " + clock(oc.End)
	}
	c.put(0, y, clipPlain(timeCol, agendaTimeCol), timeFg, rowBg)

	x := agendaTimeCol + 1 // one space between time and dot
	col := eventColor(o, oc)
	c.put(x, y, "●", col, rowBg)
	x += 2

	title := oc.Event.Title
	if oc.Event.Recurrence != model.Once {
		title += " ↻"
	}
	loc := ""
	if oc.Event.Location != "" {
		loc = "  · " + oc.Event.Location
	}
	avail := o.Width - x
	if avail <= 0 {
		return
	}
	tw := lipgloss.Width(title)
	full := lipgloss.Width(title + loc)
	if full <= avail {
		c.put(x, y, title, titleFg, rowBg)
		if loc != "" {
			c.put(x+tw, y, loc, t.Dim, rowBg)
		}
		return
	}
	if lipgloss.Width(loc) >= avail {
		c.put(x, y, clipPlain(title, avail), titleFg, rowBg)
		return
	}
	room := avail - lipgloss.Width(loc)
	c.put(x, y, clipPlain(title, room), titleFg, rowBg)
	c.put(x+lipgloss.Width(clipPlain(title, room)), y, loc, t.Dim, rowBg)
}
