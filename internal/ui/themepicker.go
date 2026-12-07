package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"cal-tui/internal/theme"
)

// ThemePicker selects a theme from theme.All.
type ThemePicker struct {
	Sel      int
	Original string
}

// NewThemePicker starts the picker on current.
func NewThemePicker(current string) ThemePicker {
	return ThemePicker{Sel: theme.Index(current), Original: current}
}

// ThemeName returns the hovered theme name.
func (t ThemePicker) ThemeName() string {
	if t.Sel < 0 || t.Sel >= len(theme.All) {
		return theme.Fallback().Name
	}
	return theme.All[t.Sel].Name
}

// Update moves the selection.
func (t ThemePicker) Update(msg tea.Msg) (ThemePicker, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return t, nil
	}
	n := len(theme.All)
	last := n - 1
	switch k.String() {
	case "up", "k":
		if t.Sel > 0 {
			t.Sel--
		}
	case "down", "j":
		if t.Sel < last {
			t.Sel++
		}
	case "pgup":
		t.Sel -= 6
		if t.Sel < 0 {
			t.Sel = 0
		}
	case "pgdown":
		t.Sel += 6
		if t.Sel > last {
			t.Sel = last
		}
	case "home", "g":
		t.Sel = 0
	case "end", "G":
		t.Sel = last
	}
	return t, nil
}

// View renders the two-column picker body.
func (t ThemePicker) View(th theme.Theme, w, h int) string {
	n := len(theme.All)
	sel := t.Sel
	if sel < 0 {
		sel = 0
	}
	if sel >= n {
		sel = n - 1
	}

	leftW := w / 3
	if leftW < 18 {
		leftW = 18
	}
	if leftW > 32 {
		leftW = 32
	}
	rightW := w - leftW - 1
	if rightW < 10 {
		leftW = w / 2
		rightW = w - leftW - 1
	}
	if leftW < 6 {
		leftW = 6
	}
	if rightW < 1 {
		rightW = 1
	}
	if leftW+rightW+1 != w {
		if w > 2 {
			leftW = w / 2
			rightW = w - leftW - 1
		}
	}

	// Visible window for the list: leave room for a header + footer hint.
	listH := h - 3
	if listH < 1 {
		listH = 1
	}
	top := 0
	if sel >= listH {
		top = sel - listH + 1
	}
	end := top + listH
	if end > n {
		end = n
	}

	var left []string
	left = append(left, mxRow(th, leftW, mxSt(th, th.Dim, true).Render("Theme")))
	for i := top; i < end; i++ {
		th2 := theme.All[i]
		mark := "  "
		if th2.Name == t.Original {
			mark = "● "
		}
		label := mark + th2.Name
		if i == sel {
			left = append(left, mxRow(th, leftW,
				lipgloss.NewStyle().Background(lipgloss.Color(th.Accent)).
					Foreground(lipgloss.Color(th.AccentFg)).Bold(true).
					Render(ansiPad(label, leftW))))
		} else {
			left = append(left, mxRow(th, leftW, mxSt(th, th.Fg, false).Render(ansiPad(label, leftW))))
		}
	}
	for len(left) < h {
		left = append(left, mxRow(th, leftW, ""))
	}
	if len(left) > h {
		left = left[:h]
	}

	hover := theme.All[sel]
	var right []string
	right = append(right, mxRow(th, rightW, mxSt(th, th.Dim, true).Render("Palette · "+hover.Name)))
	for _, row := range swatchRow(hover, rightW) {
		right = append(right, mxRow(th, rightW, row))
	}
	right = append(right, mxRow(th, rightW, ""))
	right = append(right, mxRow(th, rightW, mxSt(th, th.Dim, true).Render("Preview")))
	right = append(right, previewStrip(hover, rightW)...)
	for len(right) < h {
		right = append(right, mxRow(th, rightW, ""))
	}
	if len(right) > h {
		right = right[:h]
	}

	lines := make([]string, h)
	for i := 0; i < h; i++ {
		l := left[i]
		r := ""
		if i < len(right) {
			r = right[i]
		}
		lines[i] = l + " " + r
	}
	return mxBody(lines, w, h)
}

// swatchRow renders the slot palette as a grid of colored swatches, two per row.
func swatchRow(t theme.Theme, width int) []string {
	slotList := t.Palette()
	cellW := width / 2
	if cellW < 4 {
		cellW = 4
	}
	var rows []string
	for i := 0; i < len(slotList); i += 2 {
		cell := swatchCell(t, string(slotList[i]), cellW)
		if i+1 < len(slotList) {
			cell += swatchCell(t, string(slotList[i+1]), width-cellW)
		}
		rows = append(rows, mxRow(t, width, cell))
	}
	return rows
}

// swatchCell renders one colored square plus its slot name.
func swatchCell(t theme.Theme, name string, w int) string {
	pill := lipgloss.NewStyle().
		Background(lipgloss.Color(t.Color(name))).
		Foreground(lipgloss.Color(t.Bg)).Render("   ")
	label := mxSt(t, t.Dim, false).Render(" " + name)
	return mxRow(t, w, pill+label)
}

// previewStrip draws a small UI sample with the hovered theme.
func previewStrip(t theme.Theme, width int) []string {
	bg := lipgloss.NewStyle().Background(lipgloss.Color(t.Bg)).Foreground(lipgloss.Color(t.Fg))
	accent := lipgloss.NewStyle().Background(lipgloss.Color(t.Accent)).Foreground(lipgloss.Color(t.AccentFg)).Bold(true)
	surface := lipgloss.NewStyle().Background(lipgloss.Color(t.Surface)).Foreground(lipgloss.Color(t.Fg))
	slot := lipgloss.NewStyle().Background(lipgloss.Color(t.Color("blue"))).Foreground(lipgloss.Color(t.Bg))

	bar := accent.Render(ansiPad(" November 2026 ", width))
	pill := slot.Render("● ") + surface.Render(ansiPad("Standup  9:30am", width-2))
	status := bg.Render(ansiPad(" 1 week  2 month  3 agenda ", width))
	sep := mxSt(t, t.Border, false).Render(strings.Repeat("─", width))
	return []string{
		mxRow(t, width, bar),
		mxRow(t, width, pill),
		mxRow(t, width, status),
		mxRow(t, width, sep),
	}
}

// ansiPad pads a styled string to n cells, truncating with ANSI awareness.
func ansiPad(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if lipgloss.Width(s) > n {
		s = ansi.Truncate(s, n, "…")
	}
	if pad := n - lipgloss.Width(s); pad > 0 {
		s += strings.Repeat(" ", pad)
	}
	return s
}

// ansiPlain strips ANSI sequences.
func ansiPlain(s string) string { return ansi.Strip(s) }
