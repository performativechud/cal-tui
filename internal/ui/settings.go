package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"cal-tui/internal/model"
	"cal-tui/internal/theme"
)

// Settings is the presentation-settings panel.
type Settings struct {
	Row    int
	Items  []string
	Values []string

	slots map[string]string // calendar name -> slot
	views []string
}

// reminderOptions are the cycleable reminder leads.
var reminderOptions = []string{"off", "5 min", "10 min", "15 min", "30 min"}

// NewSettings builds rows from db calendars plus presentation options.
func NewSettings(db *model.DB, themeName string) Settings {
	s := Settings{slots: map[string]string{}, views: []string{"week", "month", "agenda"}}
	if db != nil {
		for _, c := range db.Calendars {
			s.Items = append(s.Items, c.Name)
			if c.Visible {
				s.Values = append(s.Values, "on")
			} else {
				s.Values = append(s.Values, "off")
			}
			s.slots[c.Name] = c.Slot
		}
	}
	// Presentation rows follow the calendar toggles.
	weekStart := "monday"
	if db != nil && db.Settings.WeekStart == 1 {
		weekStart = "sunday"
	}
	defView := "week"
	if db != nil {
		switch db.Settings.DefaultView {
		case 1:
			defView = "month"
		case 2:
			defView = "agenda"
		}
	}
	reminder := "10 min"
	if db != nil && db.Settings.ReminderMinutes != nil {
		if *db.Settings.ReminderMinutes == 0 {
			reminder = "off"
		} else {
			reminder = fmt.Sprintf("%d min", *db.Settings.ReminderMinutes)
		}
	}
	s.Items = append(s.Items, "Start week on", "Default view", "Reminder")
	s.Values = append(s.Values, weekStart, defView, reminder)
	return s
}

// isCal reports whether row i is a calendar toggle.
func (s Settings) isCal(i int) bool {
	return i >= 0 && i < len(s.Items) && s.slots[s.Items[i]] != ""
}

// Update moves the selection and toggles values.
func (s Settings) Update(msg tea.Msg) (Settings, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return s, nil
	}
	last := len(s.Items) - 1
	switch k.String() {
	case "up", "k":
		if s.Row > 0 {
			s.Row--
		}
	case "down", "j":
		if s.Row < last {
			s.Row++
		}
	case " ":
		if s.Row < 0 || s.Row >= len(s.Values) {
			return s, nil
		}
		switch {
		case s.isCal(s.Row):
			if s.Values[s.Row] == "on" {
				s.Values[s.Row] = "off"
			} else {
				s.Values[s.Row] = "on"
			}
		case s.Items[s.Row] == "Start week on":
			if s.Values[s.Row] == "monday" {
				s.Values[s.Row] = "sunday"
			} else {
				s.Values[s.Row] = "monday"
			}
		case s.Items[s.Row] == "Default view":
			for i, v := range s.views {
				if v == s.Values[s.Row] {
					s.Values[s.Row] = s.views[(i+1)%len(s.views)]
					break
				}
			}
		case s.Items[s.Row] == "Reminder":
			for i, v := range reminderOptions {
				if v == s.Values[s.Row] {
					s.Values[s.Row] = reminderOptions[(i+1)%len(reminderOptions)]
					break
				}
			}
		}
	}
	return s, nil
}

// View renders the settings rows.
func (s Settings) View(t theme.Theme, w, h int) string {
	var lines []string
	lines = append(lines, mxRow(t, w, mxSt(t, t.Dim, true).Render("Calendars")))
	for i, item := range s.Items {
		if item == "Start week on" && i > 0 && s.isCal(i-1) {
			lines = append(lines, mxRow(t, w, ""))
			lines = append(lines, mxRow(t, w, mxSt(t, t.Dim, true).Render("Preferences")))
		}
		on := i < len(s.Values) && s.Values[i] == "on"
		lines = append(lines, mxRow(t, w, s.rowLine(t, i, item, on, w)))
	}
	return mxBody(lines, w, h)
}

// rowLine renders one row, accent-filled when selected.
func (s Settings) rowLine(t theme.Theme, i int, item string, on bool, w int) string {
	var plain string
	if s.isCal(i) {
		box := "○"
		if on {
			box = "●"
		}
		plain = box + " " + item + "  " + onoff(on)
		if i == s.Row {
			return lipgloss.NewStyle().Background(lipgloss.Color(t.Accent)).
				Foreground(lipgloss.Color(t.AccentFg)).Bold(true).Render(ansiPad(plain, w))
		}
		dotFg := t.Dim
		if slot, ok := s.slots[item]; ok {
			dotFg = t.Color(slot)
		}
		return mxSt(t, dotFg, false).Render(box+" ") +
			mxSt(t, t.Fg, false).Render(item) +
			mxSt(t, t.Dim, false).Render("  "+onoff(on))
	}
	val := ""
	if i < len(s.Values) {
		val = s.Values[i]
	}
	if i == s.Row {
		return lipgloss.NewStyle().Background(lipgloss.Color(t.Accent)).
			Foreground(lipgloss.Color(t.AccentFg)).Bold(true).Render(ansiPad(item+"  "+val, w))
	}
	return mxSt(t, t.Fg, false).Render(item) + mxSt(t, t.Accent, false).Render("  "+val)
}

func onoff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}
