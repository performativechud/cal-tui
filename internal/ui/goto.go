package ui

import (
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"cal-tui/internal/nlp"
	"cal-tui/internal/theme"
)

// GoTo is a tiny date prompt that moves the cursor to a typed date.
type GoTo struct {
	Input textinput.Model
	Now   time.Time
	Date  time.Time // last resolved date, zero if none yet
}

// NewGoTo builds the prompt.
func NewGoTo(now time.Time) GoTo {
	ti := textinput.New()
	ti.Prompt = "› "
	ti.Placeholder = "e.g. dec 25, 2027-01-01, next monday"
	ti.CharLimit = 40
	ti.Focus()
	return GoTo{Input: ti, Now: now}
}

// Update handles typing and returns the clicked date on enter.
func (g GoTo) Update(msg tea.Msg) (GoTo, tea.Cmd, bool) {
	k, ok := msg.(tea.KeyMsg)
	if ok && k.String() == "enter" {
		if d := g.resolve(); !d.IsZero() {
			return g, nil, true
		}
		return g, nil, false
	}
	var cmd tea.Cmd
	g.Input, cmd = g.Input.Update(msg)
	g.Date = g.resolve()
	return g, cmd, false
}

// resolve parses the input as a date, reusing the natural-language parser.
func (g GoTo) resolve() time.Time {
	s := strings.TrimSpace(g.Input.Value())
	if s == "" {
		return time.Time{}
	}
	r := nlp.Parse(s, g.Now, nil)
	if !r.Valid && r.Start.IsZero() {
		return time.Time{}
	}
	return time.Date(r.Start.Year(), r.Start.Month(), r.Start.Day(), 0, 0, 0, 0, time.Local)
}

// View renders the prompt body.
func (g GoTo) View(t theme.Theme, w, h int) string {
	inner := w - 4
	if inner < 8 {
		inner = 8
	}
	g.Input.Width = inner - 4
	g.Input.PromptStyle = mxSt(t, t.Accent, true)
	g.Input.TextStyle = mxSt(t, t.Fg, false)
	g.Input.PlaceholderStyle = mxSt(t, t.Dim, false)
	g.Input.Cursor.Style = mxSt(t, t.Accent, false)

	lines := []string{mxRow(t, w, g.Input.View())}
	preview := "type a date to jump there"
	if !g.Date.IsZero() {
		preview = "→ " + g.Date.Format("Monday, January 2 2006")
	}
	lines = append(lines, mxRow(t, w, mxSt(t, t.Accent, false).Render("  "+preview)))
	return mxBody(lines, w, h)
}
