package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"cal-tui/internal/model"
	"cal-tui/internal/theme"
)

type calMgrMode int

const (
	calMgrList calMgrMode = iota
	calMgrAdd
	calMgrRename
	calMgrConfirmDelete
)

// CalManager lets the user add, rename, recolor, and delete calendars in-app.
type CalManager struct {
	db   *model.DB
	cur  int
	mode calMgrMode
	in   textinput.Model
	err  string

	delName  string
	delCount int
}

// NewCalManager creates a calendar manager modal.
func NewCalManager(db *model.DB) CalManager {
	ti := textinput.New()
	ti.CharLimit = 24
	ti.Width = 28
	return CalManager{db: db, in: ti}
}

// CalManagerActionMsg notifies the root model of a calendar mutation (for undo/save).
type CalManagerActionMsg struct {
	Label string
}

func (c CalManager) Update(msg tea.Msg) (CalManager, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		if c.mode != calMgrList {
			var cmd tea.Cmd
			c.in, cmd = c.in.Update(msg)
			return c, cmd
		}
		return c, nil
	}

	c.err = ""

	if c.mode == calMgrConfirmDelete {
		switch k.String() {
		case "y", "Y":
			target := c.delName
			c.db.Calendars = append(c.db.Calendars[:c.cur], c.db.Calendars[c.cur+1:]...)
			var kept []model.Event
			for _, e := range c.db.Events {
				if e.Calendar != target {
					kept = append(kept, e)
				}
			}
			c.db.Events = kept
			if c.cur >= len(c.db.Calendars) && c.cur > 0 {
				c.cur--
			}
			c.mode = calMgrList
			c.delName, c.delCount = "", 0
			return c, func() tea.Msg { return CalManagerActionMsg{Label: "delete calendar"} }
		case "n", "esc":
			c.mode = calMgrList
			c.delName, c.delCount = "", 0
		}
		return c, nil
	}

	if c.mode == calMgrAdd || c.mode == calMgrRename {
		switch k.String() {
		case "esc":
			c.mode = calMgrList
			c.in.SetValue("")
			c.in.Blur()
			return c, nil
		case "enter":
			name := strings.TrimSpace(c.in.Value())
			if name == "" {
				c.mode = calMgrList
				c.in.Blur()
				return c, nil
			}
			for i, cal := range c.db.Calendars {
				if c.mode == calMgrRename && i == c.cur {
					continue
				}
				if strings.EqualFold(cal.Name, name) {
					c.err = "Calendar already exists"
					return c, nil
				}
			}
			if c.mode == calMgrAdd {
				slot := string(theme.SlotOrder[len(c.db.Calendars)%len(theme.SlotOrder)])
				c.db.Calendars = append(c.db.Calendars, model.Calendar{
					Name:    name,
					Slot:    slot,
					Visible: true,
				})
				c.cur = len(c.db.Calendars) - 1
				c.mode = calMgrList
				c.in.SetValue("")
				c.in.Blur()
				return c, func() tea.Msg { return CalManagerActionMsg{Label: "add calendar"} }
			}
			// Rename
			oldName := c.db.Calendars[c.cur].Name
			c.db.Calendars[c.cur].Name = name
			for i := range c.db.Events {
				if c.db.Events[i].Calendar == oldName {
					c.db.Events[i].Calendar = name
				}
			}
			c.mode = calMgrList
			c.in.SetValue("")
			c.in.Blur()
			return c, func() tea.Msg { return CalManagerActionMsg{Label: "rename calendar"} }
		default:
			var cmd tea.Cmd
			c.in, cmd = c.in.Update(k)
			return c, cmd
		}
	}

	switch k.String() {
	case "up", "k":
		if c.cur > 0 {
			c.cur--
		}
	case "down", "j":
		if c.cur < len(c.db.Calendars)-1 {
			c.cur++
		}
	case "a":
		c.mode = calMgrAdd
		c.in.Placeholder = "New calendar name..."
		c.in.SetValue("")
		c.in.Focus()
	case "r":
		if len(c.db.Calendars) > 0 {
			c.mode = calMgrRename
			c.in.Placeholder = "Rename calendar..."
			c.in.SetValue(c.db.Calendars[c.cur].Name)
			c.in.Focus()
		}
	case " ", "c":
		if len(c.db.Calendars) > 0 {
			curSlot := theme.Slot(c.db.Calendars[c.cur].Slot)
			nextIdx := 0
			for i, s := range theme.SlotOrder {
				if s == curSlot {
					nextIdx = (i + 1) % len(theme.SlotOrder)
					break
				}
			}
			c.db.Calendars[c.cur].Slot = string(theme.SlotOrder[nextIdx])
			return c, func() tea.Msg { return CalManagerActionMsg{Label: "recolor calendar"} }
		}
	case "d", "x":
		if len(c.db.Calendars) <= 1 {
			c.err = "Keep at least one calendar"
			return c, nil
		}
		c.delName = c.db.Calendars[c.cur].Name
		c.delCount = 0
		for _, e := range c.db.Events {
			if e.Calendar == c.delName {
				c.delCount++
			}
		}
		c.mode = calMgrConfirmDelete
		return c, nil
	}
	return c, nil
}

func (c CalManager) View(th theme.Theme, w, h int) string {
	var b strings.Builder
	accentSt := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(th.Accent))
	mutedSt := lipgloss.NewStyle().Foreground(lipgloss.Color(th.Dim))
	errSt := lipgloss.NewStyle().Foreground(lipgloss.Color(th.Slots[theme.SlotRed]))

	counts := map[string]int{}
	for _, e := range c.db.Events {
		counts[e.Calendar]++
	}

	for i, cal := range c.db.Calendars {
		cur := "  "
		if i == c.cur && c.mode == calMgrList {
			cur = accentSt.Render("▸ ")
		}
		dot := lipgloss.NewStyle().Foreground(lipgloss.Color(th.Slots[theme.Slot(cal.Slot)])).Render("●")
		cnt := mutedSt.Render(fmt.Sprintf("(%d)", counts[cal.Name]))
		b.WriteString(fmt.Sprintf("%s%s %-18s %s\n", cur, dot, cal.Name, cnt))
	}

	if c.mode == calMgrConfirmDelete {
		plural := "events"
		if c.delCount == 1 {
			plural = "event"
		}
		b.WriteString("\n")
		b.WriteString(errSt.Render(fmt.Sprintf("Delete %q and %d %s?", c.delName, c.delCount, plural)) + "\n")
	}

	if c.mode == calMgrAdd || c.mode == calMgrRename {
		b.WriteString("\n")
		label := "New: "
		if c.mode == calMgrRename {
			label = "Rename: "
		}
		b.WriteString(accentSt.Render(label) + c.in.View() + "\n")
	}

	if c.err != "" {
		b.WriteString("\n" + errSt.Render(c.err) + "\n")
	}

	b.WriteString("\n")
	if c.mode == calMgrConfirmDelete {
		b.WriteString(mutedSt.Render("y delete · n cancel"))
	} else {
		b.WriteString(mutedSt.Render("a add · r rename · space/c color · d delete · esc close"))
	}
	return b.String()
}
