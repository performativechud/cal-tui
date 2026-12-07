package ui

import (
	"time"

	"cal-tui/internal/view"
)

// testNow is a fixed clock for tests.
func testNow() time.Time { return time.Now() }

func (m Model) viewOptionsForTest(from time.Time) view.Options {
	return view.Options{
		Now:    m.now,
		Cursor: m.cursor,
		From:   from,
		Width:  m.mainWidth(),
		Height: m.bodyHeight(),
		Cals:   m.db.Calendars,
		Theme:  m.th,
	}
}

func sidebarLayoutForTest(o view.Options, m Model) view.SidebarGeom {
	upcoming := m.db.Occurrences(m.now, m.now.AddDate(0, 0, 60))
	return view.SidebarLayout(o, upcoming)
}
