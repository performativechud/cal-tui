package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"cal-tui/internal/model"
	"cal-tui/internal/store"
	"cal-tui/internal/theme"
)

type setupPreset struct {
	name string
	slot string
	on   bool
}

// SetupWizard is a step-by-step first-run interview so the user picks their
// own calendars, default view, week start, theme, and whether to seed samples.
type SetupWizard struct {
	step int // 0: calendars, 1: view, 2: week start, 3: theme, 4: sample events

	// Step 0: calendars
	presets  []setupPreset
	calCur   int
	adding   bool
	customIn textinput.Model

	// Step 1: default view (0 week, 1 month, 2 agenda)
	viewCur int

	// Step 2: week start (0 Monday, 1 Sunday)
	weekCur int

	// Step 3: theme
	themes   []theme.Theme
	themeCur int

	// Step 4: sample events (0 clean, 1 sample)
	sampleCur int

	err string
}

// NewSetupWizard creates a fresh setup interview.
func NewSetupWizard(currentTheme string) SetupWizard {
	ti := textinput.New()
	ti.Placeholder = "Custom calendar name..."
	ti.CharLimit = 24
	ti.Width = 28

	themes := theme.All
	themeCur := 0
	for i, t := range themes {
		if t.Name == currentTheme {
			themeCur = i
			break
		}
	}

	return SetupWizard{
		presets: []setupPreset{
			{name: "Personal", slot: "peach", on: true},
			{name: "Work", slot: "blue", on: false},
			{name: "Family", slot: "green", on: false},
			{name: "Holidays", slot: "red", on: false},
			{name: "School", slot: "yellow", on: false},
			{name: "Fitness", slot: "mauve", on: false},
		},
		customIn: ti,
		themes:   themes,
		themeCur: themeCur,
	}
}

// SetupDoneMsg is emitted when the user finishes the setup wizard.
type SetupDoneMsg struct {
	Calendars   []model.Calendar
	DefaultView int
	WeekStart   int
	Theme       string
	AddSamples  bool
}

// SetupThemePreviewMsg is emitted when the user previews a theme in step 3.
type SetupThemePreviewMsg struct {
	Theme theme.Theme
}

func (s SetupWizard) Update(msg tea.Msg) (SetupWizard, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		if s.adding {
			var cmd tea.Cmd
			s.customIn, cmd = s.customIn.Update(msg)
			return s, cmd
		}
		return s, nil
	}

	s.err = ""

	// Custom calendar name input mode in step 0.
	if s.step == 0 && s.adding {
		switch k.String() {
		case "esc":
			s.adding = false
			s.customIn.SetValue("")
			s.customIn.Blur()
			return s, nil
		case "enter":
			name := strings.TrimSpace(s.customIn.Value())
			if name == "" {
				s.adding = false
				s.customIn.Blur()
				return s, nil
			}
			for _, p := range s.presets {
				if strings.EqualFold(p.name, name) {
					s.err = "Calendar already in list"
					return s, nil
				}
			}
			slots := []string{"peach", "blue", "green", "red", "yellow", "mauve", "teal"}
			slot := slots[len(s.presets)%len(slots)]
			s.presets = append(s.presets, setupPreset{name: name, slot: slot, on: true})
			s.calCur = len(s.presets) - 1
			s.adding = false
			s.customIn.SetValue("")
			s.customIn.Blur()
			return s, nil
		default:
			var cmd tea.Cmd
			s.customIn, cmd = s.customIn.Update(k)
			return s, cmd
		}
	}

	switch k.String() {
	case "left", "backspace":
		if s.step > 0 {
			s.step--
		}
		return s, nil
	}

	switch s.step {
	case 0: // Pick calendars
		switch k.String() {
		case "up", "k":
			if s.calCur > 0 {
				s.calCur--
			}
		case "down", "j":
			if s.calCur < len(s.presets) { // last row is "+ Add custom"
				s.calCur++
			}
		case " ":
			if s.calCur < len(s.presets) {
				s.presets[s.calCur].on = !s.presets[s.calCur].on
			} else {
				s.adding = true
				s.customIn.Focus()
			}
		case "a":
			s.adding = true
			s.customIn.Focus()
		case "enter":
			if s.calCur == len(s.presets) {
				s.adding = true
				s.customIn.Focus()
				return s, nil
			}
			if s.selectedCount() == 0 {
				s.err = "Pick at least one calendar (Space to toggle)"
				return s, nil
			}
			s.step = 1
		}

	case 1: // Default view
		switch k.String() {
		case "up", "k":
			if s.viewCur > 0 {
				s.viewCur--
			}
		case "down", "j":
			if s.viewCur < 2 {
				s.viewCur++
			}
		case "enter":
			s.step = 2
		}

	case 2: // Week start
		switch k.String() {
		case "up", "k":
			if s.weekCur > 0 {
				s.weekCur--
			}
		case "down", "j":
			if s.weekCur < 1 {
				s.weekCur++
			}
		case "enter":
			s.step = 3
		}

	case 3: // Theme
		switch k.String() {
		case "up", "k":
			if s.themeCur > 0 {
				s.themeCur--
				return s, func() tea.Msg { return SetupThemePreviewMsg{Theme: s.themes[s.themeCur]} }
			}
		case "down", "j":
			if s.themeCur < len(s.themes)-1 {
				s.themeCur++
				return s, func() tea.Msg { return SetupThemePreviewMsg{Theme: s.themes[s.themeCur]} }
			}
		case "enter":
			s.step = 4
		}

	case 4: // Sample events
		switch k.String() {
		case "up", "k":
			if s.sampleCur > 0 {
				s.sampleCur--
			}
		case "down", "j":
			if s.sampleCur < 1 {
				s.sampleCur++
			}
		case "enter":
			return s, s.finishCmd()
		}
	}

	return s, nil
}

func (s SetupWizard) selectedCount() int {
	n := 0
	for _, p := range s.presets {
		if p.on {
			n++
		}
	}
	return n
}

func (s SetupWizard) finishCmd() tea.Cmd {
	var cals []model.Calendar
	for _, p := range s.presets {
		if p.on {
			cals = append(cals, model.Calendar{
				Name:    p.name,
				Slot:    p.slot,
				Visible: true,
			})
		}
	}
	themeName := ""
	if len(s.themes) > 0 && s.themeCur >= 0 && s.themeCur < len(s.themes) {
		themeName = s.themes[s.themeCur].Name
	}
	return func() tea.Msg {
		return SetupDoneMsg{
			Calendars:   cals,
			DefaultView: s.viewCur,
			WeekStart:   s.weekCur,
			Theme:       themeName,
			AddSamples:  s.sampleCur == 1,
		}
	}
}

func (s SetupWizard) View(th theme.Theme) string {
	var b strings.Builder

	titleSt := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(th.Fg))
	accentSt := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(th.Accent))
	mutedSt := lipgloss.NewStyle().Foreground(lipgloss.Color(th.Dim))
	errSt := lipgloss.NewStyle().Foreground(lipgloss.Color(th.Slots[theme.SlotRed]))

	header := fmt.Sprintf("Welcome to cal-tui  (%d/5)", s.step+1)
	b.WriteString(titleSt.Render(header))
	b.WriteString("\n")
	b.WriteString(mutedSt.Render("Let's set things up the way you like."))
	b.WriteString("\n\n")

	switch s.step {
	case 0:
		b.WriteString(accentSt.Render("1. Which calendars do you want?"))
		b.WriteString("\n\n")
		for i, p := range s.presets {
			cur := "  "
			if i == s.calCur && !s.adding {
				cur = accentSt.Render("▸ ")
			}
			box := "[ ]"
			if p.on {
				box = accentSt.Render("[✓]")
			}
			dot := lipgloss.NewStyle().Foreground(lipgloss.Color(th.Slots[theme.Slot(p.slot)])).Render("●")
			b.WriteString(fmt.Sprintf("%s%s %s %s\n", cur, box, dot, p.name))
		}
		addCur := "  "
		if s.calCur == len(s.presets) && !s.adding {
			addCur = accentSt.Render("▸ ")
		}
		if s.adding {
			b.WriteString(fmt.Sprintf("%s+ %s\n", accentSt.Render("▸ "), s.customIn.View()))
		} else {
			b.WriteString(fmt.Sprintf("%s%s\n", addCur, mutedSt.Render("+ Add custom calendar (a)")))
		}

	case 1:
		b.WriteString(accentSt.Render("2. Pick your default view:"))
		b.WriteString("\n\n")
		opts := []string{
			"Week   — 7-day time grid",
			"Month  — monthly overview",
			"Agenda — upcoming event list",
		}
		b.WriteString(renderRadioList(accentSt, opts, s.viewCur))

	case 2:
		b.WriteString(accentSt.Render("3. Which day starts your week?"))
		b.WriteString("\n\n")
		opts := []string{
			"Monday (default)",
			"Sunday",
		}
		b.WriteString(renderRadioList(accentSt, opts, s.weekCur))

	case 3:
		b.WriteString(accentSt.Render("4. Pick a theme (live preview):"))
		b.WriteString("\n\n")
		maxShow := 8
		start := 0
		if s.themeCur >= maxShow {
			start = s.themeCur - maxShow + 1
		}
		end := start + maxShow
		if end > len(s.themes) {
			end = len(s.themes)
		}
		for i := start; i < end; i++ {
			cur := "  "
			if i == s.themeCur {
				cur = accentSt.Render("▸ ")
			}
			dot := "( )"
			if i == s.themeCur {
				dot = accentSt.Render("(●)")
			}
			b.WriteString(fmt.Sprintf("%s%s %s\n", cur, dot, s.themes[i].Name))
		}

	case 4:
		b.WriteString(accentSt.Render("5. Start clean or add sample events?"))
		b.WriteString("\n\n")
		opts := []string{
			"Start clean (empty calendar)",
			"Add a few sample events to explore",
		}
		b.WriteString(renderRadioList(accentSt, opts, s.sampleCur))
	}

	if s.err != "" {
		b.WriteString("\n")
		b.WriteString(errSt.Render(s.err))
	}

	b.WriteString("\n")
	if s.step == 0 {
		b.WriteString(mutedSt.Render("↑/↓ move · Space toggle · a custom · Enter next"))
	} else if s.step == 4 {
		b.WriteString(mutedSt.Render("↑/↓ move · ← back · Enter finish"))
	} else {
		b.WriteString(mutedSt.Render("↑/↓ move · ← back · Enter next"))
	}

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(th.Border)).
		Background(lipgloss.Color(th.Surface)).
		Foreground(lipgloss.Color(th.Fg)).
		Padding(1, 2).
		Width(54)

	return box.Render(b.String())
}

func renderRadioList(accentSt lipgloss.Style, opts []string, cur int) string {
	var b strings.Builder
	for i, o := range opts {
		c := "  "
		dot := "( )"
		if i == cur {
			c = accentSt.Render("▸ ")
			dot = accentSt.Render("(●)")
		}
		b.WriteString(fmt.Sprintf("%s%s %s\n", c, dot, o))
	}
	return b.String()
}

// seedEventsForCalendars filters Seed() events to only those matching the user's
// chosen calendars, or generates a couple of welcome events if none match.
func seedEventsForCalendars(now time.Time, cals []model.Calendar) []model.Event {
	allowed := map[string]bool{}
	for _, c := range cals {
		allowed[c.Name] = true
	}
	seeded := store.Seed(now)
	var out []model.Event
	for _, e := range seeded.Events {
		if allowed[e.Calendar] {
			out = append(out, e)
		}
	}
	if len(out) == 0 && len(cals) > 0 {
		day := time.Date(now.Year(), now.Month(), now.Day(), 10, 0, 0, 0, now.Location())
		out = append(out, model.Event{
			ID:       store.ID(),
			Title:    "Welcome to cal-tui",
			Calendar: cals[0].Name,
			Start:    day,
			End:      day.Add(time.Hour),
		})
	}
	return out
}
