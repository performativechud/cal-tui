package view

import (
	"testing"
	"time"

	"cal-tui/internal/model"
	"cal-tui/internal/theme"
)

func testOptions() Options {
	loc := time.UTC
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, loc) // Monday
	ev := model.Event{
		ID:       "e1",
		Title:    "Standup",
		Calendar: "Work",
		Start:    time.Date(2026, 12, 7, 9, 0, 0, 0, loc),
		End:      time.Date(2026, 12, 7, 10, 0, 0, 0, loc),
	}
	allDay := model.Event{
		ID: "e2", Title: "Launch", Calendar: "Work",
		Start: time.Date(2026, 12, 8, 0, 0, 0, 0, loc), AllDay: true,
	}
	return Options{
		Now:    now,
		Cursor: now,
		From:   now,
		Width:  120,
		Height: 40,
		Theme:  theme.Fallback(),
		Cals: []model.Calendar{
			{Name: "Work", Slot: "Blue", Visible: true},
			{Name: "Personal", Slot: "Red", Visible: false},
		},
		Events: []model.Occurrence{
			{Event: ev, Start: ev.Start, End: ev.End},
			{Event: allDay, Start: allDay.Start, End: allDay.Start.AddDate(0, 0, 1), AllDay: true},
		},
	}
}

// TestWeekHitClassifies checks each band of the week grid maps to one hit kind.
func TestWeekHitClassifies(t *testing.T) {
	o := testOptions()
	g := WeekLayout(o)
	x := g.ColX(0) + 1

	if h := WeekHit(o, x, 1); h.Kind != HitWeekDay || !sameDay(h.Day, o.From) {
		t.Errorf("header row: kind=%d day=%s", h.Kind, h.Day)
	}
	if h := WeekHit(o, x, g.GridTop); h.Kind != HitWeekSlot {
		t.Errorf("grid top: kind=%d", h.Kind)
	}
	if h := WeekHit(o, x, g.GridBottom); h.Kind != HitNone {
		t.Errorf("below grid: kind=%d, want none", h.Kind)
	}
	// The gutter is not a cell.
	if h := WeekHit(o, 0, g.GridTop); h.Kind != HitNone {
		t.Errorf("gutter: kind=%d, want none", h.Kind)
	}
}

// TestWeekHitFindsEventBlock checks a click inside a painted block resolves to it.
func TestWeekHitFindsEventBlock(t *testing.T) {
	o := testOptions()
	g := WeekLayout(o)
	rects := g.DayRects(0, dayEvents(o, o.From))
	if len(rects) == 0 {
		t.Fatal("no block rects for the seeded event")
	}
	r := rects[0]
	h := WeekHit(o, r.X, r.Y)
	if h.Kind != HitWeekEvent || h.Occ.Event.ID != "e1" {
		t.Errorf("kind=%d id=%q", h.Kind, h.Occ.Event.ID)
	}
}

// TestWeekHitAllDayBand checks the all-day band resolves to the all-day event.
func TestWeekHitAllDayBand(t *testing.T) {
	o := testOptions()
	g := WeekLayout(o)
	day := o.From.AddDate(0, 0, 1)
	idx := 1
	x := g.ColX(idx) + 1
	h := WeekHit(o, x, 3)
	if h.Kind != HitWeekAllDay {
		t.Fatalf("kind=%d, want all day", h.Kind)
	}
	if h.Day.Day() != day.Day() {
		t.Errorf("day = %s, want %s", h.Day, day)
	}
	if h.Occ.Event.ID != "e2" {
		t.Errorf("occ = %q, want e2", h.Occ.Event.ID)
	}
}

// TestMinuteAtSnaps checks the grid snaps to 15 minutes and stays in range.
func TestMinuteAtSnaps(t *testing.T) {
	o := testOptions()
	g := WeekLayout(o)
	for _, y := range []int{g.GridTop, g.GridTop + 3, g.GridBottom - 1} {
		m := g.MinuteAt(y)
		if m%15 != 0 {
			t.Errorf("y=%d minute=%d not a quarter hour", y, m)
		}
		if m < g.StartHour*60 || m > g.EndHour*60 {
			t.Errorf("y=%d minute=%d outside the window", y, m)
		}
	}
}

// TestHourSpanScrolls checks the window keeps a fixed span and slides.
func TestHourSpanScrolls(t *testing.T) {
	o := testOptions()
	s, e := hourSpan(o)
	if e-s != 10 || s != 8 {
		t.Errorf("default window = %d-%d, want 8-18", s, e)
	}
	o.ScrollHour = 3
	s, e = hourSpan(o)
	if s != 11 || e-s != 10 {
		t.Errorf("scrolled window = %d-%d, want 11-21", s, e)
	}
	o.ScrollHour = 99
	s, e = hourSpan(o)
	if e > 24 || e-s != 10 {
		t.Errorf("over-scrolled window = %d-%d, want span 10 ending at 24", s, e)
	}
}

// TestMonthHitDayCell checks a month cell click resolves to the right day.
func TestMonthHitDayCell(t *testing.T) {
	o := testOptions()
	o.Cursor = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	o.From = o.Cursor
	g := MonthLayout(o)
	h := MonthHit(o, 0, g.GridTop)
	if h.Kind != HitMonthDay && h.Kind != HitMonthEvent && h.Kind != HitMonthMore {
		t.Fatalf("kind=%d", h.Kind)
	}
	if !sameDay(h.Day, g.GridStart) {
		t.Errorf("day = %s, want grid start %s", h.Day, g.GridStart)
	}
}

// TestAgendaHitAndSelection checks agenda rows hit-test and select consistently.
func TestAgendaHitAndSelection(t *testing.T) {
	o := testOptions()
	items := AgendaLayout(o)
	var rows []AgendaItem
	for _, it := range items {
		if !it.Header {
			rows = append(rows, it)
		}
	}
	if len(rows) == 0 {
		t.Fatal("agenda has no rows")
	}
	h := AgendaHit(o, rows[0].Y)
	if h.Kind != HitAgendaEvent {
		t.Fatalf("kind=%d", h.Kind)
	}
	o.AgendaRow = 0
	sel, ok := o.AgendaSel()
	if !ok || sel.Event.ID != rows[0].Occ.Event.ID {
		t.Errorf("selection = %q, want %q", sel.Event.ID, rows[0].Occ.Event.ID)
	}
	if got := AgendaRowOf(o, rows[0].Occ); got != 0 {
		t.Errorf("AgendaRowOf = %d, want 0", got)
	}
	if AgendaRowCount(o) != len(rows) {
		t.Errorf("row count = %d, want %d", AgendaRowCount(o), len(rows))
	}
}

// TestSidebarHitRows checks mini-month, calendar and upcoming rows.
func TestSidebarHitRows(t *testing.T) {
	o := testOptions()
	upcoming := o.Events
	g := SidebarLayout(o, upcoming)
	if day, ok := g.DayAt(0, g.MiniTop); !ok || !sameDay(day, g.MiniStart) {
		t.Errorf("mini cell day = %s ok=%v", day, ok)
	}
	if h := SidebarHit(o, upcoming, 0, g.MiniTop); h.Kind != HitMiniDay {
		t.Errorf("mini kind=%d", h.Kind)
	}
	if h := SidebarHit(o, upcoming, 0, g.CalStart); h.Kind != HitCalRow || h.Index != 0 {
		t.Errorf("cal kind=%d index=%d", h.Kind, h.Index)
	}
	if h := SidebarHit(o, upcoming, 0, g.UpcomingTop); h.Kind != HitUpcoming {
		t.Errorf("upcoming kind=%d", h.Kind)
	}
}

// TestSundayStart checks WeekStart=1 shifts the grid start back a day for a
// Monday cursor, and that the two encodings differ.
func TestSundayStart(t *testing.T) {
	o := testOptions() // cursor is a Monday
	mon := WeekLayout(o).Start
	if mon.Weekday() != time.Monday {
		t.Fatalf("default start = %s, want Monday", mon.Weekday())
	}
	o.WeekStart = 1
	sun := WeekLayout(o).Start
	if sun.Weekday() != time.Sunday {
		t.Fatalf("sunday start = %s, want Sunday", sun.Weekday())
	}
	if !sun.Equal(mon.AddDate(0, 0, -1)) {
		t.Errorf("sunday start = %s, want %s", sun, mon.AddDate(0, 0, -1))
	}
}

// TestSidebarMiniTopMatchesRender guards the row the sidebar paints the first
// mini-month week on ("Calendars", month title, weekday header, then days).
func TestSidebarMiniTopMatchesRender(t *testing.T) {
	o := testOptions()
	g := SidebarLayout(o, nil)
	if g.MiniTop != 3 {
		t.Errorf("MiniTop = %d, want 3 (first mini-week row)", g.MiniTop)
	}
	if h := SidebarHit(o, nil, 0, g.MiniTop); h.Kind != HitMiniDay || !sameDay(h.Day, g.MiniStart) {
		t.Errorf("hit at MiniTop = kind %d day %s, want %s", h.Kind, h.Day, g.MiniStart)
	}
}

// TestAllDayBandRowPicksMatchingEvent checks the second all-day row hits the
// second painted event, not the first one.
func TestAllDayBandRowPicksMatchingEvent(t *testing.T) {
	o := testOptions()
	day := o.From.AddDate(0, 0, 1)
	second := model.Event{
		ID: "e3", Title: "Second", Calendar: "Work",
		Start: day, AllDay: true,
	}
	o.Events = append(o.Events, model.Occurrence{
		Event: second, Start: second.Start, End: second.Start.AddDate(0, 0, 1), AllDay: true,
	})
	g := WeekLayout(o)
	if g.AllDayRows < 2 {
		t.Skip("height too small for two all-day rows")
	}
	x := g.ColX(1) + 1
	if h := WeekHit(o, x, 4); h.Kind != HitWeekAllDay || h.Occ.Event.ID != "e3" {
		t.Errorf("second row hit = kind %d id %q, want all-day e3", h.Kind, h.Occ.Event.ID)
	}
}

// TestMonthHitLastColumnRemainder checks the extra cells of the wide last
// column are clickable.
func TestMonthHitLastColumnRemainder(t *testing.T) {
	o := testOptions()
	o.Width = 50 // 50/7 leaves a remainder on the last column
	o.Cursor = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	o.From = o.Cursor
	g := MonthLayout(o)
	day, _, ok := g.CellAt(49, g.GridTop)
	if !ok {
		t.Fatal("last column remainder cell is not hittable")
	}
	if want := g.GridStart.AddDate(0, 0, 6); !sameDay(day, want) {
		t.Errorf("day = %s, want %s", day, want)
	}
}
