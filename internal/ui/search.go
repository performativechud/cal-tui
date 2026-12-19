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

// SearchHit is one event and the occurrence to show and jump to.
type SearchHit struct {
	Event model.Event
	Start time.Time
}

// Search filters events by title, calendar and location.
type Search struct {
	Input   textinput.Model
	Results []SearchHit
	Sel     int
	Query   string
	Now     time.Time

	all  []SearchHit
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
			if !visible[ev.Calendar] {
				continue
			}
			start := ev.Start
			if ev.Recurrence != model.Once {
				start = nextOccurrenceStart(ev, now)
			}
			s.all = append(s.all, SearchHit{Event: ev, Start: start})
		}
		sort.SliceStable(s.all, func(i, j int) bool { return s.all[i].Start.Before(s.all[j].Start) })
	}
	s.refilter()
	return s
}

// nextOccurrenceStart returns the first occurrence at or after now, or zero
// time when the series has ended. The window widens so yearly series are
// found without expanding decades of daily occurrences.
func nextOccurrenceStart(ev model.Event, now time.Time) time.Time {
	for _, end := range []time.Time{
		now.AddDate(0, 0, 2),
		now.AddDate(0, 0, 14),
		now.AddDate(0, 2, 0),
		now.AddDate(2, 0, 0),
		now.AddDate(10, 0, 0),
		now.AddDate(50, 0, 0),
	} {
		if occs := model.ExpandEvent(ev, now, end); len(occs) > 0 {
			return occs[0].Start
		}
	}
	return time.Time{}
}

// refilter recomputes Results from Query.
func (s *Search) refilter() {
	s.Query = strings.TrimSpace(s.Input.Value())
	q := strings.ToLower(s.Query)
	var out []SearchHit
	for _, hit := range s.all {
		ev := hit.Event
		if q != "" {
			if !strings.Contains(strings.ToLower(ev.Title), q) &&
				!strings.Contains(strings.ToLower(ev.Calendar), q) &&
				!strings.Contains(strings.ToLower(ev.Location), q) {
				continue
			}
		}
		out = append(out, hit)
	}
	sort.SliceStable(out, func(i, j int) bool {
		// Ended series show last so a real upcoming event stays on top.
		if out[i].Start.IsZero() != out[j].Start.IsZero() {
			return out[j].Start.IsZero()
		}
		return out[i].Start.Before(out[j].Start)
	})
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

// Selected returns the highlighted event and its occurrence start.
func (s Search) Selected() (SearchHit, bool) {
	if s.Sel < 0 || s.Sel >= len(s.Results) {
		return SearchHit{}, false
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
		hit := s.Results[i]
		ev := hit.Event
		dot := mxSt(t, t.Dim, false).Render("  ")
		if slot, ok := s.cals[ev.Calendar]; ok {
			dot = lipgloss.NewStyle().Background(lipgloss.Color(t.Bg)).
				Foreground(lipgloss.Color(t.Color(slot))).Render("● ")
		}
		rest := ev.Title + "  ·  " + evWhen(hit)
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

// evWhen formats a search hit's occurrence start.
func evWhen(hit SearchHit) string {
	if hit.Start.IsZero() {
		return "no upcoming occurrence"
	}
	if hit.Event.AllDay {
		return hit.Start.Format("Mon Jan 2") + ", all day"
	}
	return hit.Start.Format("Mon Jan 2, 3:04pm")
}
