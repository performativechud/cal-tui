package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"cal-tui/internal/theme"
)

// Help is the scrollable key reference.
type Help struct {
	Off int
}

// helpRow is one key/description pair.
type helpRow struct {
	Key  string
	Desc string
}

// helpGroup is a named block of rows.
type helpGroup struct {
	Title string
	Rows  []helpRow
}

// helpGroups is the static key table.
var helpGroups = []helpGroup{
	{"Navigation", []helpRow{
		{"h j k l / arrows", "move cursor"},
		{"[ ]", "previous / next period"},
		{"pgup / pgdn", "scroll hours (week view)"},
		{"t", "jump to today"},
		{"g", "go to a date (dec 25, next monday)"},
		{"enter", "open selected event"},
	}},
	{"Views", []helpRow{
		{"1", "week view"},
		{"2", "month view"},
		{"3", "agenda view"},
		{"T", "theme picker"},
		{"/", "search events"},
	}},
	{"Events", []helpRow{
		{"a", "add event"},
		{"tab", "expand quick add"},
		{"r", "cycle repeat (in expanded add)"},
		{"r + text", "\"every 2 weeks\", \"until dec 1\", \"for 5 times\""},
		{"@name", "pick calendar in input"},
		{"enter", "open selected event"},
		{"e / d", "edit / delete (detail open)"},
		{"o / a", "this event / whole series"},
		{"y / n", "confirm / cancel delete"},
	}},
	{"Mouse", []helpRow{
		{"click", "select day, calendar, upcoming"},
		{"double-click", "open event or add at slot"},
		{"drag (week)", "select a time range, then type a title"},
		{"drag (month)", "select days for an all-day event"},
		{"wheel", "week: hours · month: months · agenda: rows"},
	}},
	{"App", []helpRow{
		{"S", "settings, including reminder lead"},
		{"c", "manage calendars"},
		{"I", "import / export .ics"},
		{"u", "undo last change"},
		{"notify-send", "desktop reminder before events"},
		{"?", "toggle this help"},
		{"esc", "close modal"},
		{"q / ctrl+c", "quit"},
	}},
}

// NewHelp builds the help view.
func NewHelp() Help { return Help{} }

// Update scrolls the help body.
func (h Help) Update(msg tea.Msg) (Help, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return h, nil
	}
	switch k.String() {
	case "up", "k":
		if h.Off > 0 {
			h.Off--
		}
	case "down", "j":
		if h.Off < h.maxOff() {
			h.Off++
		}
	case "pgup":
		h.Off -= 6
		if h.Off < 0 {
			h.Off = 0
		}
	case "pgdown":
		h.Off += 6
		if h.Off > h.maxOff() {
			h.Off = h.maxOff()
		}
	case "home":
		h.Off = 0
	case "end":
		h.Off = h.maxOff()
	}
	return h, nil
}

// lines flattens the groups into renderable lines (used for offsets).
func (h Help) lines(t theme.Theme, w int) []string {
	var out []string
	for _, g := range helpGroups {
		out = append(out, mxRow(t, w, mxSt(t, t.Dim, true).Render(g.Title)))
		for _, r := range g.Rows {
			pad := ansiPad(mxSt(t, t.Accent, false).Render(r.Key), 18)
			out = append(out, mxRow(t, w, pad+mxSt(t, t.Fg, false).Render(r.Desc)))
		}
		out = append(out, mxRow(t, w, ""))
	}
	return out
}

// maxOff bounds the scroll offset for an 8-row window estimate.
func (h Help) maxOff() int {
	n := 0
	for _, g := range helpGroups {
		n += len(g.Rows) + 2
	}
	m := n - 8
	if m < 0 {
		m = 0
	}
	return m
}

// View renders the scrolled help body.
func (h Help) View(t theme.Theme, w, hh int) string {
	all := h.lines(t, w)
	off := h.Off
	if off > len(all) {
		off = len(all)
	}
	view := all[off:]
	return mxBody(view, w, hh)
}
