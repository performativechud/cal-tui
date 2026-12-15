package view

import (
	"time"

	"cal-tui/internal/layout"
	"cal-tui/internal/model"
)

// HitKind classifies what sits under a terminal cell.
type HitKind int

const (
	HitNone        HitKind = iota
	HitWeekDay             // day header cell
	HitWeekSlot            // hour-grid cell (timed slot)
	HitWeekAllDay          // all-day band cell
	HitWeekEvent           // a timed event block
	HitMonthDay            // any point inside a month cell
	HitMonthEvent          // an event pill in a month cell
	HitMonthMore           // the "+N more" row
	HitAgendaEvent         // an agenda event row
	HitCalRow              // sidebar calendar row
	HitMiniDay             // sidebar mini-month day
	HitUpcoming            // sidebar upcoming row
)

// Hit is the result of a hit test. Zero value means nothing actionable.
type Hit struct {
	Kind   HitKind
	Day    time.Time // day the point belongs to
	Minute int       // minutes from midnight (week slots)
	Index  int       // calendar index, pill index, upcoming index, agenda row
	Occ    model.Occurrence
}

// ---- Week ------------------------------------------------------------

// WeekGeom is the week grid layout, shared by the renderer and hit tests.
type WeekGeom struct {
	Start      time.Time
	Gutter     int
	ColW       int
	LastW      int
	GridTop    int
	GridBottom int
	StartHour  int
	EndHour    int
	AllDayRows int
}

// WeekLayout computes the week grid geometry for o.
func WeekLayout(o Options) WeekGeom {
	w, h := o.Width, o.Height
	start := weekStartFor(o.Cursor, o)
	if !o.From.IsZero() {
		start = weekStartFor(o.From, o)
	}
	g := WeekGeom{Start: start, Gutter: 7}
	g.AllDayRows = 1
	if h >= 30 {
		g.AllDayRows = 2
	}
	g.GridTop = 3 + g.AllDayRows
	g.GridBottom = h - 1
	if g.GridBottom < g.GridTop {
		g.GridBottom = g.GridTop
	}
	if w-g.Gutter > 0 {
		g.ColW = (w - g.Gutter) / 7
	}
	if rest := w - g.Gutter - 6*g.ColW; rest > 0 {
		g.LastW = rest
	}
	g.StartHour, g.EndHour = hourSpan(o)
	return g
}

// hourSpan returns the visible hour window: a fixed span of whole hours that
// slides with o.ScrollHour, so scrolling moves the grid instead of growing it.
// The base window starts at the earliest event hour so the day is visible on
// open, but it never grows past 0-24.
func hourSpan(o Options) (int, int) {
	span := 10
	start := 8
	for _, oc := range o.Events {
		if oc.AllDay {
			continue
		}
		if h := oc.Start.Hour(); h < start {
			start = h
		}
		eh := oc.End.Hour()
		if oc.End.Minute() > 0 {
			eh++
		}
		if eh-start > span {
			span = eh - start
		}
	}
	if span > 24 {
		span = 24
	}
	start += o.ScrollHour
	if start > 24-span {
		start = 24 - span
	}
	if start < 0 {
		start = 0
	}
	return start, start + span
}

// ScrollHourFor clamps a desired first visible hour to the scrollable range.
func ScrollHourFor(hour int) int {
	if hour < 0 {
		return 0
	}
	if hour > 14 {
		return 14
	}
	return hour
}

// ColX is the left cell of day column i.
func (g WeekGeom) ColX(i int) int { return g.Gutter + i*g.ColW }

// ColWidth is the width of day column i.
func (g WeekGeom) ColWidth(i int) int {
	if i == 6 && g.LastW > 0 {
		return g.LastW
	}
	return g.ColW
}

// DayIndexAt maps an x coordinate to a day column, or -1.
func (g WeekGeom) DayIndexAt(x int) int {
	if x < g.Gutter || g.ColW <= 0 {
		return -1
	}
	for i := 0; i < 7; i++ {
		if x >= g.ColX(i) && x < g.ColX(i)+g.ColWidth(i) {
			return i
		}
	}
	return -1
}

// MinuteAt maps a y coordinate to minutes-from-midnight, snapped to 15m.
func (g WeekGeom) MinuteAt(y int) int {
	rows := g.GridBottom - g.GridTop
	if rows <= 0 {
		return g.StartHour * 60
	}
	span := (g.EndHour - g.StartHour) * 60
	m := g.StartHour*60 + (y-g.GridTop)*span/rows
	m = (m / 15) * 15
	if m < g.StartHour*60 {
		m = g.StartHour * 60
	}
	if m > g.EndHour*60-15 {
		m = g.EndHour*60 - 15
	}
	return m
}

// YAtMinute maps minutes-from-midnight to a grid row.
func (g WeekGeom) YAtMinute(m int) int {
	rows := g.GridBottom - g.GridTop
	span := (g.EndHour - g.StartHour) * 60
	if span <= 0 {
		return g.GridTop
	}
	return g.GridTop + (m-g.StartHour*60)*rows/span
}

// ---- Month -----------------------------------------------------------

// BlockRect is one painted timed event rectangle in the week grid.
type BlockRect struct {
	X, Y, W, H int
	Occ        model.Occurrence
}

// DayRects returns the painted rectangles for one day's timed events. The
// renderer and hit tests both use this so they cannot drift.
func (g WeekGeom) DayRects(dayIdx int, occs []model.Occurrence) []BlockRect {
	var timed []model.Occurrence
	for _, oc := range occs {
		if !oc.AllDay {
			timed = append(timed, oc)
		}
	}
	blocks := layout.Columns(timed)
	x0 := g.ColX(dayIdx)
	cw := g.ColWidth(dayIdx)
	if dayIdx < 6 {
		cw--
	}
	if cw < 1 {
		cw = 1
	}
	var out []BlockRect
	for _, b := range blocks {
		oc := b.Occ
		cols := max(b.Cols, 1)
		subW := cw / cols
		if subW < 1 {
			subW = 1
		}
		bw := subW
		if b.Col == cols-1 {
			bw = cw - (cols-1)*subW
			if bw < 1 {
				bw = 1
			}
		}
		bx := x0 + b.Col*subW
		s := max(minutesOfDay(oc.Start), g.StartHour*60)
		e := min(minutesOfDay(oc.End), g.EndHour*60)
		if minutesOfDay(oc.End) <= minutesOfDay(oc.Start) {
			e = min(s+30, g.EndHour*60)
		}
		if e <= s {
			continue
		}
		top := g.YAtMinute(s)
		bot := g.YAtMinute(e)
		bh := bot - top
		if bh < 1 {
			bh = 1
		}
		if top+bh > g.GridBottom {
			bh = g.GridBottom - top
		}
		if bh < 1 || top < g.GridTop {
			continue
		}
		out = append(out, BlockRect{X: bx, Y: top, W: bw, H: bh, Occ: oc})
	}
	return out
}

// ---- Month -----------------------------------------------------------

// MonthGeom is the month grid layout, shared by renderer and hit tests.
type MonthGeom struct {
	GridStart time.Time
	Width     int
	ColW      int
	GridTop   int
	Avail     int
	Rows      int
}

// MonthLayout computes month geometry for o.
func MonthLayout(o Options) MonthGeom {
	w, h := o.Width, o.Height
	g := MonthGeom{GridTop: 2, Width: w, ColW: w / 7}
	first := time.Date(o.Cursor.Year(), o.Cursor.Month(), 1, 0, 0, 0, 0, o.Cursor.Location())
	g.GridStart = weekStartFor(first, o)
	if !o.From.IsZero() {
		if cand := weekStartFor(o.From, o); !cand.After(first) && cand.AddDate(0, 0, 7).After(first) {
			g.GridStart = cand
		}
	}
	g.Avail = h - g.GridTop
	if g.Avail < 0 {
		g.Avail = 0
	}
	g.Rows = 6
	if g.Avail < g.Rows {
		g.Rows = max(g.Avail, 1)
	}
	return g
}

// CellW is the width of month column i. The last column takes the remainder
// so the seven columns fill g.Width exactly.
func (g MonthGeom) CellW(i int) int {
	if i == 6 {
		return g.Width - 6*g.ColW
	}
	return g.ColW
}

// RowStart is the top row of grid row r.
func (g MonthGeom) RowStart(r int) int {
	if g.Rows <= 0 {
		return g.GridTop
	}
	return g.GridTop + g.Avail*r/g.Rows
}

// CellAt maps a point to (day, rowIndexWithinCell) where row 0 is the day
// number row. ok is false outside the grid.
func (g MonthGeom) CellAt(x, y int) (day time.Time, row int, ok bool) {
	if g.ColW <= 0 || y < g.GridTop {
		return time.Time{}, 0, false
	}
	col := -1
	colX := 0
	for i := 0; i < 7; i++ {
		w := g.CellW(i)
		if x >= colX && x < colX+w {
			col = i
			break
		}
		colX += w
	}
	if col < 0 {
		return time.Time{}, 0, false
	}
	for r := 0; r < g.Rows; r++ {
		top := g.RowStart(r)
		bottom := g.RowStart(r + 1)
		if r == g.Rows-1 {
			bottom = g.GridTop + g.Avail
		}
		if y >= top && y < bottom {
			return g.GridStart.AddDate(0, 0, r*7+col), y - top, true
		}
	}
	return time.Time{}, 0, false
}

// ---- Agenda ----------------------------------------------------------

// AgendaItem is one painted agenda line.
type AgendaItem struct {
	Y      int
	Header bool
	Day    time.Time
	Occ    model.Occurrence
}

// AgendaLayout lays out the agenda lines exactly as Agenda paints them.
func AgendaLayout(o Options) []AgendaItem {
	start := time.Date(o.Cursor.Year(), o.Cursor.Month(), o.Cursor.Day(), 0, 0, 0, 0, o.Cursor.Location())
	y := 1
	var items []AgendaItem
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
		if y+sep+2 > o.Height {
			break
		}
		y += sep
		items = append(items, AgendaItem{Y: y, Header: true, Day: day})
		y++
		for _, oc := range occs {
			if y >= o.Height {
				break
			}
			items = append(items, AgendaItem{Y: y, Day: day, Occ: oc})
			y++
		}
	}
	return items
}

// ---- Sidebar ---------------------------------------------------------

// SidebarGeom describes the sidebar block positions.
type SidebarGeom struct {
	MiniTop     int
	MiniStart   time.Time
	MiniWeeks   int
	CalStart    int
	UpcomingTop int
}

// SidebarLayout computes sidebar geometry for o and upcoming.
func SidebarLayout(o Options, _ []model.Occurrence) SidebarGeom {
	g := SidebarGeom{MiniTop: 3}
	first := time.Date(o.Cursor.Year(), o.Cursor.Month(), 1, 0, 0, 0, 0, o.Cursor.Location())
	g.MiniStart = weekStartFor(first, o)
	last := first.AddDate(0, 1, -1)
	days := int(last.Sub(g.MiniStart).Hours()/24) + 1
	g.MiniWeeks = (days + 6) / 7

	y := g.MiniTop + g.MiniWeeks
	if y < o.Height {
		y++ // separator
	}
	g.CalStart = y
	y += len(o.Cals)
	if y < o.Height {
		y++ // separator
	}
	if y < o.Height {
		y++ // "Upcoming" header
	}
	g.UpcomingTop = y
	return g
}

// DayAt maps a sidebar point inside the mini month to a day.
func (g SidebarGeom) DayAt(x, y int) (time.Time, bool) {
	row := y - g.MiniTop
	if row < 0 || row >= g.MiniWeeks {
		return time.Time{}, false
	}
	col := x / 3
	if col < 0 || col > 6 {
		return time.Time{}, false
	}
	return g.MiniStart.AddDate(0, 0, row*7+col), true
}

// ---- Hit tests -------------------------------------------------------

// WeekHit classifies the cell at (x,y) in the week view.
func WeekHit(o Options, x, y int) Hit {
	g := WeekLayout(o)
	dayIdx := g.DayIndexAt(x)
	if dayIdx < 0 {
		return Hit{}
	}
	day := g.Start.AddDate(0, 0, dayIdx)
	if y >= 1 && y <= 2 {
		return Hit{Kind: HitWeekDay, Day: day}
	}
	if y >= 3 && y < g.GridTop {
		// Each band row paints one all-day event; hit the same row.
		row := y - 3
		for _, oc := range dayEvents(o, day) {
			if !oc.AllDay {
				continue
			}
			if row == 0 {
				return Hit{Kind: HitWeekAllDay, Day: day, Occ: oc}
			}
			row--
		}
		return Hit{Kind: HitWeekAllDay, Day: day}
	}
	if y < g.GridTop || y >= g.GridBottom {
		return Hit{}
	}
	for _, r := range g.DayRects(dayIdx, dayEvents(o, day)) {
		if x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H {
			return Hit{Kind: HitWeekEvent, Day: day, Occ: r.Occ}
		}
	}
	return Hit{Kind: HitWeekSlot, Day: day, Minute: g.MinuteAt(y)}
}

// MonthHit classifies the cell at (x,y) in the month view.
func MonthHit(o Options, x, y int) Hit {
	g := MonthLayout(o)
	day, row, ok := g.CellAt(x, y)
	if !ok {
		return Hit{}
	}
	occs := dayEvents(o, day)
	// Row 0 is the day number; pills follow; a trailing "+N more" row is the
	// overflow indicator.
	shown := monthShownPills(len(occs), monthCellRows(g, y))
	if row >= 1 && row-1 < shown {
		return Hit{Kind: HitMonthEvent, Day: day, Index: row - 1, Occ: occs[row-1]}
	}
	if shown < len(occs) && row-1 == shown {
		return Hit{Kind: HitMonthMore, Day: day}
	}
	return Hit{Kind: HitMonthDay, Day: day}
}

// monthCellRows is the number of rows in the month cell containing y.
func monthCellRows(g MonthGeom, y int) int {
	for r := 0; r < g.Rows; r++ {
		top := g.RowStart(r)
		bottom := g.RowStart(r + 1)
		if r == g.Rows-1 {
			bottom = g.GridTop + g.Avail
		}
		if y >= top && y < bottom {
			return bottom - top
		}
	}
	return 0
}

// monthShownPills mirrors the pill count drawMonthCell paints in a cell.
func monthShownPills(total, rows int) int {
	room := rows - 1
	if room < 2 || total == 0 {
		return 0
	}
	capacity := room
	if total > room {
		capacity = room - 1
	}
	if capacity == 0 && room >= 2 {
		capacity = 1
	}
	if capacity > total {
		capacity = total
	}
	return capacity
}

// AgendaSel returns the occurrence the agenda cursor points at. selOrder is
// the flat index of event rows (headers excluded).
func (o Options) AgendaSel() (model.Occurrence, bool) {
	items := AgendaLayout(o)
	var rows []AgendaItem
	for _, it := range items {
		if !it.Header {
			rows = append(rows, it)
		}
	}
	if len(rows) == 0 {
		return model.Occurrence{}, false
	}
	idx := o.AgendaRow
	if idx < 0 {
		idx = 0
	}
	if idx >= len(rows) {
		idx = len(rows) - 1
	}
	return rows[idx].Occ, true
}

// AgendaRowOf returns the flat event-row index of oc in the agenda layout, or
// -1 when it is not rendered.
func AgendaRowOf(o Options, oc model.Occurrence) int {
	idx := 0
	for _, it := range AgendaLayout(o) {
		if it.Header {
			continue
		}
		if it.Occ.Event.ID == oc.Event.ID && it.Occ.Start.Equal(oc.Start) {
			return idx
		}
		idx++
	}
	return -1
}

// AgendaRowCount is the number of selectable event rows.
func AgendaRowCount(o Options) int {
	n := 0
	for _, it := range AgendaLayout(o) {
		if !it.Header {
			n++
		}
	}
	return n
}
func AgendaHit(o Options, y int) Hit {
	for _, it := range AgendaLayout(o) {
		if it.Y != y || it.Header {
			continue
		}
		return Hit{Kind: HitAgendaEvent, Day: it.Day, Occ: it.Occ}
	}
	return Hit{}
}

// SidebarHit classifies the sidebar cell at (x,y).
func SidebarHit(o Options, upcoming []model.Occurrence, x, y int) Hit {
	g := SidebarLayout(o, upcoming)
	if day, ok := g.DayAt(x, y); ok {
		return Hit{Kind: HitMiniDay, Day: day}
	}
	if y >= g.CalStart && y < g.CalStart+len(o.Cals) {
		return Hit{Kind: HitCalRow, Index: y - g.CalStart}
	}
	if y >= g.UpcomingTop && y < g.UpcomingTop+min(len(upcoming), 5) {
		idx := y - g.UpcomingTop
		return Hit{Kind: HitUpcoming, Index: idx, Day: upcoming[idx].Start, Occ: upcoming[idx]}
	}
	return Hit{}
}
