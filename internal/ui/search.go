package ui

import (
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"cal-tui/internal/model"
	"cal-tui/internal/theme"
)

// Search filters events by title, calendar and location.
type Search struct {
	Input   textinput.Model
	Results []model.Event
	Sel     int
	Query   string
	Now     time.Time

	all  []model.Event
	cals map[string]string // calendar name -> slot
}

// NewSearch builds a search over db events.
func NewSearch(db *model.DB, now time.Time) Search {
	ti := textinput.New()
	ti.Prompt = "› "
	ti.Placeholder = "search events…"
	ti.CharLimit = 0
	ti.Focus()

	s := Search{Input: ti, Now: now, cals: map[string]string{}}
	if db != nil {
		s.cals = make(map[string]string, len(db.Calendars))
		for _, c := range db.Calendars {
			s.cals[c.Name] = c.Slot
		}
		visible := make(map[string]bool)
		for _, name := range db.VisibleCalendars() {
			visible[name] = true
		}
		for _, ev := range db.Events {
			if visible[ev.Calendar] {
				s.all = append(s.all, ev)
			}
		}
		sort.SliceStable(s.all, func(i, j int) bool { return s.all[i].Start.Before(s.all[j].Start) })
	}
	s.refilter()
	return s
}

// refilter recomputes Results from Query.
func (s *Search) refilter() {
	s.Query = strings.TrimSpace(s.Input.Value())
	q := strings.ToLower(s.Query)
	var out []model.Event
	for _, ev := range s.all {
		if q != "" {
			if !strings.Contains(strings.ToLower(ev.Title), q) &&
				!strings.Contains(strings.ToLower(ev.Calendar), q) &&
				!strings.Contains(strings.ToLower(ev.Location), q) {
				continue
			}
		}
		out = append(out, ev)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Start.Before(out[j].Start) })
	s.Results = out
	if s.Sel >= len(s.Results) {
		s.Sel = len(s.Results) - 1
	}
	if s.Sel < 0 {
		s.Sel = 0
	}
}

// Update handles typing and selection.
func (s Search) Update(msg tea.Msg) (Search, tea.Cmd) {
	var cmd tea.Cmd
	if k, ok := msg.(tea.KeyMsg); ok {
		switch k.String() {
		case "up", "k":
			if s.Sel > 0 {
				s.Sel--
			}
			return s, nil
		case "down", "j":
			if s.Sel < len(s.Results)-1 {
				s.Sel++
			}
			return s, nil
		case "esc", "enter":
			return s, nil // parent decides
		}
	}
	before := s.Input.Value()
	s.Input, cmd = s.Input.Update(msg)
	if s.Input.Value() != before {
		s.refilter()
	}
	return s, cmd
}

// Selected returns the highlighted event.
func (s Search) Selected() (model.Event, bool) {
	if s.Sel < 0 || s.Sel >= len(s.Results) {
		return model.Event{}, false
	}
	return s.Results[s.Sel], true
}

// View renders the search body.
func (s Search) View(t theme.Theme, w, h int) string {
	inner := w - 4
	if inner < 8 {
		inner = 8
	}
	s.Input.Width = inner - 4
	s.Input.PromptStyle = mxSt(t, t.Accent, true)
	s.Input.TextStyle = mxSt(t, t.Fg, false)
	s.Input.PlaceholderStyle = mxSt(t, t.Dim, false)
	s.Input.Cursor.Style = mxSt(t, t.Accent, false)

	lines := []string{mxRow(t, w, s.Input.View())}
	listH := h - 2
	if listH < 1 {
		listH = 1
	}
	if len(s.Results) == 0 {
		lines = append(lines, mxRow(t, w, mxSt(t, t.Dim, false).Render("  no matches")))
		listH = 0
	}
	top := 0
	if s.Sel >= listH {
		top = s.Sel - listH + 1
	}
	for i := top; i < len(s.Results) && i < top+listH; i++ {
		ev := s.Results[i]
		dot := mxSt(t, t.Dim, false).Render("  ")
		if slot, ok := s.cals[ev.Calendar]; ok {
			dot = lipgloss.NewStyle().Background(lipgloss.Color(t.Bg)).
				Foreground(lipgloss.Color(t.Color(slot))).Render("● ")
		}
		rest := ev.Title + "  ·  " + evWhen(ev)
		if i == s.Sel {
			lines = append(lines, mxRow(t, w,
				lipgloss.NewStyle().Background(lipgloss.Color(t.Accent)).
					Foreground(lipgloss.Color(t.AccentFg)).Bold(true).
					Render(ansiPad("● "+rest, w))))
		} else {
			lines = append(lines, mxRow(t, w, dot+mxSt(t, t.Fg, false).Render(rest)))
		}
	}
	return mxBody(lines, w, h)
}

// evWhen formats an event's start for the result list.
func evWhen(ev model.Event) string {
	if ev.AllDay {
		return ev.Start.Format("Mon Jan 2") + ", all day"
	}
	return ev.Start.Format("Mon Jan 2, 3:04pm")
}
