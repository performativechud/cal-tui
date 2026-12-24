package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"cal-tui/internal/model"
	"cal-tui/internal/store"
	"cal-tui/internal/theme"
)

// ICSModal handles importing or exporting .ics files.
type ICSModal struct {
	db     *model.DB
	export bool // false = import, true = export
	calCur int
	in     textinput.Model
	err    string
}

// NewICSModal creates an ICS import/export modal.
func NewICSModal(db *model.DB) ICSModal {
	ti := textinput.New()
	ti.Placeholder = "/path/to/file.ics"
	ti.CharLimit = 256
	ti.Width = 40
	ti.Focus()
	return ICSModal{db: db, in: ti}
}

// ICSDoneMsg is emitted when an import or export succeeds.
type ICSDoneMsg struct {
	Toast string
}

func (m ICSModal) Update(msg tea.Msg) (ICSModal, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		var cmd tea.Cmd
		m.in, cmd = m.in.Update(msg)
		return m, cmd
	}

	m.err = ""
	switch k.String() {
	case "tab":
		m.export = !m.export
		if m.export && strings.TrimSpace(m.in.Value()) == "" {
			m.in.SetValue("calendar-export.ics")
		}
		// Import has no "All calendars" row; clamp the export-only selection.
		if !m.export && len(m.db.Calendars) > 0 && m.calCur >= len(m.db.Calendars) {
			m.calCur = len(m.db.Calendars) - 1
		}
		return m, nil
	case "up":
		if m.calCur > 0 {
			m.calCur--
		}
		return m, nil
	case "down":
		max := len(m.db.Calendars) - 1
		if m.export {
			max = len(m.db.Calendars) // 0 = All calendars
		}
		if m.calCur < max {
			m.calCur++
		}
		return m, nil
	case "enter":
		path := store.ExpandHome(strings.TrimSpace(m.in.Value()))
		if path == "" {
			m.err = "Enter a file path"
			return m, nil
		}
		if m.export {
			filter := ""
			if m.calCur > 0 && m.calCur-1 < len(m.db.Calendars) {
				filter = m.db.Calendars[m.calCur-1].Name
			}
			if err := store.ExportICS(path, m.db, filter); err != nil {
				m.err = err.Error()
				return m, nil
			}
			return m, func() tea.Msg {
				return ICSDoneMsg{Toast: fmt.Sprintf("Exported to %s", filepath.Base(path))}
			}
		}
		if len(m.db.Calendars) == 0 {
			m.err = "Add a calendar first"
			return m, nil
		}
		targetCal := m.db.Calendars[0].Name
		if m.calCur >= 0 && m.calCur < len(m.db.Calendars) {
			targetCal = m.db.Calendars[m.calCur].Name
		}
		evs, skipped, err := store.ImportICS(path, targetCal)
		if err != nil {
			m.err = err.Error()
			return m, nil
		}
		if len(evs) == 0 {
			if skipped > 0 {
				m.err = fmt.Sprintf("No supported events found (%d skipped)", skipped)
			} else {
				m.err = "No events found in file"
			}
			return m, nil
		}
		next := *m.db
		next.Events = append([]model.Event(nil), m.db.Events...)
		added, updated := store.MergeImported(&next, evs)
		if err := store.Save(&next); err != nil {
			m.err = err.Error()
			return m, nil
		}
		m.db.Events = next.Events
		toast := fmt.Sprintf("Imported %d event(s) into %s", added, targetCal)
		if updated > 0 {
			toast += fmt.Sprintf(" · %d updated", updated)
		}
		if skipped > 0 {
			toast += fmt.Sprintf(" · %d skipped", skipped)
		}
		return m, func() tea.Msg {
			return ICSDoneMsg{Toast: toast}
		}
	default:
		var cmd tea.Cmd
		m.in, cmd = m.in.Update(k)
		return m, cmd
	}
}

func (m ICSModal) View(th theme.Theme, w, h int) string {
	var b strings.Builder
	accentSt := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(th.Accent))
	mutedSt := lipgloss.NewStyle().Foreground(lipgloss.Color(th.Dim))
	errSt := lipgloss.NewStyle().Foreground(lipgloss.Color(th.Slots[theme.SlotRed]))

	if m.export {
		b.WriteString(mutedSt.Render("[ Import ] ") + accentSt.Render("[ Export ]") + "\n\n")
	} else {
		b.WriteString(accentSt.Render("[ Import ]") + mutedSt.Render(" [ Export ]") + "\n\n")
	}

	b.WriteString("File: " + m.in.View() + "\n\n")
	if m.export {
		b.WriteString(mutedSt.Render("Calendar to export:") + "\n")
		opts := []string{"All calendars"}
		for _, c := range m.db.Calendars {
			opts = append(opts, c.Name)
		}
		b.WriteString(renderRadioList(accentSt, opts, m.calCur))
	} else {
		b.WriteString(mutedSt.Render("Import into calendar:") + "\n")
		var opts []string
		for _, c := range m.db.Calendars {
			opts = append(opts, c.Name)
		}
		b.WriteString(renderRadioList(accentSt, opts, m.calCur))
	}

	if m.err != "" {
		b.WriteString("\n" + errSt.Render(m.err) + "\n")
	}
	b.WriteString("\n" + mutedSt.Render("tab switch mode · ↑/↓ calendar · enter run · esc close"))
	return b.String()
}
