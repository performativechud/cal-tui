package ui

import (
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"cal-tui/internal/model"
	"cal-tui/internal/theme"
)

// DetailMode is what the detail modal is currently doing.
type DetailMode int

const (
	DetailView DetailMode = iota
	DetailConfirmDelete
	DetailEditScope
	DetailDeleteScope
)

// Detail shows one occurrence and offers edit/delete actions. Key handling
// lives in app.go's updateModal, so there is no Update method here.
type Detail struct {
	Event model.Event
	Start time.Time // start of the shown occurrence; zero falls back to Event.Start
	Mode  DetailMode
}

// NewDetail opens a detail view for ev at start.
func NewDetail(ev model.Event, start time.Time) Detail {
	return Detail{Event: ev, Start: start}
}

// Hints is the frame footer for the current mode.
func (d Detail) Hints() string {
	switch d.Mode {
	case DetailEditScope:
		return "o this event  a whole series  esc cancel"
	case DetailDeleteScope:
		return "o this event  a whole series  n cancel"
	case DetailConfirmDelete:
		return "y delete  n cancel"
	}
	return "e edit  d delete  esc close"
}

// View renders the detail body.
func (d Detail) View(t theme.Theme, w, h int) string {
	ev := d.Event
	if d.Mode == DetailConfirmDelete {
		lines := []string{
			mxRow(t, w, ""),
			mxRow(t, w, mxSt(t, t.Fg, true).Render("  Delete this event?")),
			mxRow(t, w, mxSt(t, t.Dim, false).Render("  "+ev.Title)),
			mxRow(t, w, ""),
			mxRow(t, w, mxSt(t, t.Dim, false).Render("  y delete   n cancel")),
		}
		return mxBody(lines, w, h)
	}
	if d.Mode == DetailEditScope || d.Mode == DetailDeleteScope {
		verb := "Edit"
		if d.Mode == DetailDeleteScope {
			verb = "Delete"
		}
		lines := []string{
			mxRow(t, w, ""),
			mxRow(t, w, mxSt(t, t.Fg, true).Render("  "+verb+" recurring event")),
			mxRow(t, w, mxSt(t, t.Dim, false).Render("  "+ev.Title+" · "+model.RecurrenceLabel(ev.Recurrence))),
			mxRow(t, w, ""),
			mxRow(t, w, mxSt(t, t.Fg, false).Render("  o  this event only")),
			mxRow(t, w, mxSt(t, t.Fg, false).Render("  a  the whole series")),
			mxRow(t, w, ""),
			mxRow(t, w, mxSt(t, t.Dim, false).Render("  esc cancel")),
		}
		return mxBody(lines, w, h)
	}

	shown := ev
	if !d.Start.IsZero() {
		shown.Start = d.Start
		shown.End = d.Start.Add(ev.End.Sub(ev.Start))
	}
	lines := []string{
		mxRow(t, w, "  "+mxSt(t, t.Fg, true).Render(ev.Title)),
		mxRow(t, w, ""),
		mxRow(t, w, detailRow(t, w, "when", whenLabel(shown))),
		mxRow(t, w, detailRow(t, w, "calendar", ev.Calendar)),
	}
	if ev.Location != "" {
		lines = append(lines, mxRow(t, w, detailRow(t, w, "location", ev.Location)))
	} else {
		lines = append(lines, mxRow(t, w, detailRow(t, w, "location", "—")))
	}
	guests := "—"
	if len(ev.Guests) > 0 {
		guests = strings.Join(ev.Guests, ", ")
	}
	lines = append(lines, mxRow(t, w, detailRow(t, w, "guests", guests)))
	if ev.Notes != "" {
		lines = append(lines, mxRow(t, w, detailRow(t, w, "notes", ev.Notes)))
	}
	rec := "once"
	if l := model.RecurrenceLabel(ev.Recurrence); l != "" {
		rec = l
	}
	if ev.TZID != "" {
		rec += " · " + ev.TZID
	}
	lines = append(lines, mxRow(t, w, detailRow(t, w, "repeat", rec)))
	lines = append(lines, mxRow(t, w, ""))
	lines = append(lines, mxRow(t, w, mxSt(t, t.Dim, false).Render("  "+d.Hints())))
	return mxBody(lines, w, h)
}

func detailRow(t theme.Theme, w int, label, value string) string {
	pad := lipgloss.NewStyle().Background(lipgloss.Color(t.Bg)).Render("  ")
	lbl := mxSt(t, t.Dim, false).Render(padLabel(label))
	val := mxSt(t, t.Fg, false).Render(value)
	return pad + lbl + val
}

func padLabel(s string) string {
	const w = 10
	if len(s) >= w {
		return s + " "
	}
	return s + strings.Repeat(" ", w-len(s))
}

func whenLabel(ev model.Event) string {
	if ev.AllDay {
		if ev.End.After(ev.Start.AddDate(0, 0, 1)) {
			return ev.Start.Format("Mon Jan 2") + " – " + ev.End.AddDate(0, 0, -1).Format("Mon Jan 2") + " · all day"
		}
		return ev.Start.Format("Mon Jan 2") + " · all day"
	}
	day := ev.Start.Format("Mon Jan 2")
	if sameDayLocal(ev.Start, ev.End) {
		return day + ", " + clockLabelLocal(ev.Start) + " – " + clockLabelLocal(ev.End)
	}
	return day + ", " + clockLabelLocal(ev.Start) + " – " + ev.End.Format("Mon Jan 2, ") + clockLabelLocal(ev.End)
}

func sameDayLocal(a, b time.Time) bool {
	y1, m1, d1 := a.Date()
	y2, m2, d2 := b.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}

func clockLabelLocal(t time.Time) string {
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
		return itoaSmall(h) + suffix
	}
	return itoaSmall(h) + ":" + twoDigit(m) + suffix
}

func itoaSmall(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoaSmall(n/10) + string(rune('0'+n%10))
}

func twoDigit(n int) string {
	if n < 10 {
		return "0" + itoaSmall(n)
	}
	return itoaSmall(n)
}
