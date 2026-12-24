package view

import (
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"

	"cal-tui/internal/model"
	"cal-tui/internal/theme"
)

// Options is the data a view needs to render.
type Options struct {
	Now    time.Time
	Cursor time.Time
	From   time.Time
	Width  int
	Height int
	Events []model.Occurrence
	Cals   []model.Calendar
	Theme  theme.Theme

	// Drag-selection overlay for the week view.
	Selecting bool
	SelDay    time.Time
	SelFrom   int // minutes from midnight
	SelTo     int

	// MonthSel highlights a whole-day span selected by dragging the month grid.
	MonthSel  bool
	MonthFrom time.Time
	MonthTo   time.Time

	// AgendaRow is the keyboard-selected agenda event row (headers excluded).
	AgendaRow int

	// WeekStart is 0 for Monday (default) or 1 for Sunday.
	WeekStart int

	// ScrollHour shifts the visible hour window in the week view. Positive
	// values show later hours; the window always stays inside 0-24.
	ScrollHour int
}

// PeriodLabel returns the header title for a view kind (0 week, 1 month, 2 agenda).
func PeriodLabel(kind int, o Options) string {
	switch kind {
	case 1:
		return o.Cursor.Format("January 2006")
	case 2:
		end := o.Cursor.AddDate(0, 0, 13)
		return "Agenda · " + spanLabel(o.Cursor, end, o.Cursor.Year())
	default:
		from := o.From
		if from.IsZero() {
			from = o.Cursor
		}
		start := weekStartFor(from, o)
		end := start.AddDate(0, 0, 6)
		return "Week " + itoa(weekNumber(start)) + " · " + spanLabel(start, end, start.Year())
	}
}

func weekNumber(d time.Time) int {
	_, w := d.ISOWeek()
	return w
}

// spanLabel formats a date range compactly, collapsing the month/year once.
func spanLabel(start, end time.Time, year int) string {
	m1 := start.Format("Jan")
	m2 := end.Format("Jan")
	switch {
	case m1 == m2:
		return m1 + " " + itoa(start.Day()) + " - " + itoa(end.Day()) + ", " + itoa(year)
	default:
		return m1 + " " + itoa(start.Day()) + " - " + m2 + " " + itoa(end.Day()) + ", " + itoa(year)
	}
}

// canvas is a fixed-size cell buffer painted with lipgloss colors.
type canvas struct {
	w, h  int
	cells [][]cell
}

type cell struct {
	fg, bg string
	text   string // exactly one display cell
	cont   bool   // part of a wide glyph; paint as space
}

// styleFor builds a lipgloss style for one colour pair. Renders are cheap, so
// no global cache: keeps the views free of shared mutable state.
func styleFor(fg, bg string) lipgloss.Style {
	s := lipgloss.NewStyle()
	if fg != "" {
		s = s.Foreground(lipgloss.Color(fg))
	}
	if bg != "" {
		s = s.Background(lipgloss.Color(bg))
	}
	return s
}

func newCanvas(w, h int, bg string) *canvas {
	c := &canvas{w: w, h: h}
	c.cells = make([][]cell, h)
	for y := 0; y < h; y++ {
		c.cells[y] = make([]cell, w)
		for x := 0; x < w; x++ {
			c.cells[y][x] = cell{bg: bg, text: " "}
		}
	}
	return c
}

// put writes plain runes at (x,y), clipping at the canvas edges.
func (c *canvas) put(x, y int, s, fg, bg string) {
	if y < 0 || y >= c.h {
		return
	}
	col := x
	for _, r := range s {
		rw := runewidth.RuneWidth(r)
		if rw == 0 {
			continue
		}
		if col >= 0 && col < c.w {
			c.clearWide(y, col)
			c.cells[y][col] = cell{fg: fg, bg: bg, text: string(r)}
			for k := 1; k < rw && col+k < c.w; k++ {
				c.clearWide(y, col+k)
				c.cells[y][col+k] = cell{fg: fg, bg: bg, text: " ", cont: true}
			}
		}
		col += rw
	}
}

// clearWide blanks the wide glyph that covers cell x, so a partial overwrite
// cannot leave a 2-cell rune behind (that would break the width contract).
func (c *canvas) clearWide(y, x int) {
	if x < 0 || x >= c.w || !c.cells[y][x].cont {
		return
	}
	start := x
	for start > 0 && c.cells[y][start].cont {
		start--
	}
	c.cells[y][start] = cell{bg: c.cells[y][start].bg, text: " "}
	c.cells[y][x].cont = false
	c.cells[y][x].text = " "
}

// rule paints a horizontal separator of width w with color hex.
func (c *canvas) rule(x, y, w int, hex string) {
	if y < 0 || y >= c.h {
		return
	}
	for i := 0; i < w; i++ {
		xx := x + i
		if xx < 0 || xx >= c.w {
			continue
		}
		c.cells[y][xx] = cell{fg: hex, bg: c.cells[y][xx].bg, text: "─"}
	}
}

// fill paints a rectangle (clipped) with a background color.
func (c *canvas) fill(x, y, w, h int, bg string) {
	for yy := y; yy < y+h; yy++ {
		if yy < 0 || yy >= c.h {
			continue
		}
		for xx := x; xx < x+w; xx++ {
			if xx < 0 || xx >= c.w {
				continue
			}
			c.cells[yy][xx].bg = bg
			c.cells[yy][xx].text = " "
			c.cells[yy][xx].cont = false
		}
	}
}

func (c *canvas) render() string {
	var b strings.Builder
	for y := 0; y < c.h; y++ {
		var line strings.Builder
		x := 0
		for x < c.w {
			st := c.cells[y][x]
			start := x
			x++
			for x < c.w && c.cells[y][x].fg == st.fg && c.cells[y][x].bg == st.bg {
				x++
			}
			var txt strings.Builder
			for k := start; k < x; k++ {
				if !c.cells[y][k].cont {
					txt.WriteString(c.cells[y][k].text)
				}
			}
			line.WriteString(styleFor(st.fg, st.bg).Render(txt.String()))
		}
		if y > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(line.String())
	}
	return b.String()
}

// dayEvents returns this day's occurrences sorted by start.
func dayEvents(o Options, day time.Time) []model.Occurrence {
	var out []model.Occurrence
	for _, oc := range o.Events {
		if oc.AllDay {
			if !oc.Start.After(endOfDay(day)) && oc.End.After(day) {
				out = append(out, oc)
			}
			continue
		}
		if sameDay(oc.Start, day) {
			out = append(out, oc)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Start.Before(out[j].Start) })
	return out
}

func endOfDay(d time.Time) time.Time {
	return time.Date(d.Year(), d.Month(), d.Day(), 23, 59, 59, 0, d.Location())
}

// Week renders the week view.
func Week(o Options) string {
	w, h := o.Width, o.Height
	c := newCanvas(max(w, 0), max(h, 0), o.Theme.Bg)
	if w <= 0 || h <= 0 {
		return finish(c, o, w, h)
	}
	t := o.Theme
	g := WeekLayout(o)
	start := g.Start

	// Layout regions.
	yHeader := 0
	yDay := 1
	yDayNum := 2
	yAllDay := 3
	gridTop := g.GridTop
	gridBottom := g.GridBottom
	hourRows := gridBottom - gridTop
	if hourRows < 1 {
		hourRows = 1
	}
	gutter := g.Gutter
	colX := g.ColX
	colWidth := g.ColWidth

	// Header.
	left := PeriodLabel(0, o)
	right := "1 week  2 month  3 agenda"
	c.put(0, yHeader, left, t.Fg, t.Bg)
	rx := w - lipgloss.Width(right)
	if rx > lipgloss.Width(left)+1 {
		c.put(rx, yHeader, right, t.Dim, t.Bg)
	}

	// Day header.
	for i := 0; i < 7; i++ {
		day := start.AddDate(0, 0, i)
		x := colX(i)
		cw := colWidth(i)
		label := day.Format("Mon")
		num := itoa(day.Day())
		hdrBg := t.Bg
		if sameDay(day, o.Cursor) {
			hdrBg = t.Surface
		}
		c.fill(x, yDay, cw, 2, hdrBg)
		if sameDay(day, o.Now) {
			c.fill(x, yDayNum, cw, 1, hdrBg)
			// accent square behind the number
			sq := " " + num + " "
			sx := x + (cw-lipgloss.Width(sq))/2
			if sx < x {
				sx = x
			}
			c.fill(sx, yDayNum, lipgloss.Width(sq), 1, t.Accent)
			c.put(sx, yDayNum, sq, t.AccentFg, t.Accent)
		} else {
			sx := x + (cw-lipgloss.Width(num))/2
			if sx < x {
				sx = x
			}
			c.put(sx, yDayNum, num, t.Fg, hdrBg)
		}
		lx := x + (cw-lipgloss.Width(label))/2
		if lx < x {
			lx = x
		}
		c.put(lx, yDay, label, t.Dim, hdrBg)
	}

	// All-day band: one pill per row, up to g.AllDayRows rows per column.
	for r := 0; r < g.AllDayRows; r++ {
		c.fill(0, yAllDay+r, w, 1, t.Bg)
		for i := 0; i < 7; i++ {
			if i > 0 {
				c.put(colX(i)-1, yAllDay+r, "│", t.Border, t.Bg)
			}
		}
	}
	c.put(0, yAllDay, "all day", t.Dim, t.Bg)
	for i := 0; i < 7; i++ {
		day := start.AddDate(0, 0, i)
		x := colX(i) + 1
		cw := colWidth(i) - 1
		var allDay []model.Occurrence
		for _, oc := range dayEvents(o, day) {
			if oc.AllDay {
				allDay = append(allDay, oc)
			}
		}
		for r, oc := range allDay {
			if r >= g.AllDayRows {
				break
			}
			// The last row reports how many all-day events did not fit.
			if r == g.AllDayRows-1 && len(allDay) > g.AllDayRows {
				more := len(allDay) - g.AllDayRows + 1
				c.put(x, yAllDay+r, clipPlain("+"+itoa(more)+" more", max(cw-2, 1)), t.Dim, t.Bg)
				break
			}
			col := eventColor(o, oc)
			txt := "● " + clipPlain(oc.Event.Title, max(cw-2, 1))
			c.put(x, yAllDay+r, txt, col, t.Bg)
		}
	}

	// Grid: dim hour lines + border verticals.
	for i := 1; i < 7; i++ {
		for y := gridTop; y < gridBottom; y++ {
			c.put(colX(i)-1, y, "│", t.Border, t.Bg)
		}
	}
	startHour := g.StartHour
	endHour := g.EndHour
	for hr := startHour; hr <= endHour; hr++ {
		y := gridTop + (hr-startHour)*hourRows/(endHour-startHour)
		if hr == endHour {
			y = gridBottom
		}
		if y >= c.h {
			continue
		}
		if y > gridBottom {
			continue
		}
		label := hourLabel(hr)
		c.put(0, y, label, t.Dim, t.Bg)
		for x := gutter; x < w; x++ {
			if y < c.h && y >= 0 && c.cells[y][x].text == "│" && c.cells[y][x].fg == t.Border {
				continue
			}
			c.put(x, y, "─", t.Dim, t.Bg)
		}
	}

	// Event blocks per day (geometry comes from DayRects, shared with hit tests).
	for i := 0; i < 7; i++ {
		day := start.AddDate(0, 0, i)
		textFg := t.Bg
		if !t.Dark {
			textFg = t.Fg
		}
		for _, r := range g.DayRects(i, dayEvents(o, day)) {
			oc := r.Occ
			col := eventColor(o, oc)
			c.fill(r.X, r.Y, r.W, r.H, col)
			title := " " + clipPlain(oc.Event.Title, max(r.W-2, 1))
			c.put(r.X, r.Y, title, textFg, col)
			if r.H >= 2 && r.W >= 8 {
				tm := " " + clipPlain(clock(oc.Start), max(r.W-2, 1))
				c.put(r.X, r.Y+1, tm, textFg, col)
			}
		}
	}

	// Drag-selection overlay, painted over the blocks so the range is visible
	// even when it starts on top of an existing event.
	if o.Selecting {
		for i := 0; i < 7; i++ {
			day := start.AddDate(0, 0, i)
			if !sameDay(day, o.SelDay) {
				continue
			}
			x := colX(i)
			cw := colWidth(i)
			if i < 6 {
				cw--
			}
			lo, hi := o.SelFrom, o.SelTo
			if lo > hi {
				lo, hi = hi, lo
			}
			top := g.YAtMinute(lo)
			bot := g.YAtMinute(hi)
			if bot-top < 1 {
				bot = top + 1
			}
			for yy := top; yy < bot && yy < gridBottom && yy < c.h; yy++ {
				for xx := x; xx < x+cw && xx < c.w; xx++ {
					c.cells[yy][xx].bg = t.Surface
				}
			}
			if top < c.h {
				c.put(x, top, " "+clipPlain(dragRangeLabel(lo, hi), max(cw-2, 1)), t.Accent, t.Surface)
			}
		}
	}

	// Current time line: only paints empty cells so event blocks stay readable.
	if withinWeek(o.Now, start) {
		idx := 0
		for d := 0; d < 7; d++ {
			if sameDay(start.AddDate(0, 0, d), o.Now) {
				idx = d
				break
			}
		}
		y := timeToY(minutesOfDay(o.Now), gridTop, gridBottom, startHour, endHour)
		if y >= gridTop && y < gridBottom && y < c.h {
			x := colX(idx)
			cw := colWidth(idx)
			if idx < 6 {
				cw--
			}
			for xx := x; xx < x+cw && xx < c.w; xx++ {
				if c.cells[y][xx].bg != t.Bg {
					continue
				}
				c.put(xx, y, "─", t.Accent, t.Bg)
			}
			if x < c.w {
				c.put(x, y, "●", t.Accent, t.Bg)
			}
		}
	}

	return finish(c, o, w, h)
}

// dragRangeLabel formats a drag selection like "10:00 – 11:30".
func dragRangeLabel(from, to int) string {
	if from > to {
		from, to = to, from
	}
	hm := func(m int) string {
		h := m / 60
		mm := m % 60
		suffix := "am"
		if h >= 12 {
			suffix = "pm"
		}
		if h > 12 {
			h -= 12
		}
		if h == 0 {
			h = 12
		}
		if mm == 0 {
			return itoa(h) + suffix
		}
		return itoa(h) + ":" + two(mm) + suffix
	}
	return hm(from) + " – " + hm(to)
}

func withinWeek(d, start time.Time) bool {
	return !d.Before(start) && d.Before(start.AddDate(0, 0, 7))
}

func hourLabel(hr int) string {
	switch {
	case hr == 0:
		return "12am"
	case hr < 12:
		return itoa(hr) + "am"
	case hr == 12:
		return "12pm"
	default:
		return itoa(hr-12) + "pm"
	}
}

func timeToY(min, top, bottom, startHour, endHour int) int {
	span := (endHour - startHour) * 60
	rows := bottom - top
	pos := (min - startHour*60) * rows / max(span, 1)
	return top + pos
}
