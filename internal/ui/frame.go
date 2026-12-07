package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"

	"cal-tui/internal/theme"
)

// Frame wraps body in a rounded border with a title and right-aligned hints.
// The returned block is exactly w columns by h rows.
func Frame(t theme.Theme, title, hints, body string, w, h int) string {
	if w < 12 {
		w = 12
	}
	if h < 4 {
		h = 4
	}
	border := lipgloss.NewStyle().Foreground(lipgloss.Color(t.Border))
	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(t.Fg)).Bold(true)
	hintStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(t.Dim))
	bg := lipgloss.NewStyle().Background(lipgloss.Color(t.Bg))
	innerW := w - 4 // "│ " + inner + " │"

	titlePart := " " + title + " "
	if lipgloss.Width(titlePart) > w-6 {
		titlePart = " " + clip(title, w-8) + " "
	}
	rightPart := ""
	if hints != "" {
		rightPart = " " + hints + " "
	}
	n2 := w - 2 - 1 - lipgloss.Width(titlePart) - lipgloss.Width(rightPart) - 1
	if n2 < 1 && rightPart != "" {
		rightPart = ""
		n2 = w - 2 - 1 - lipgloss.Width(titlePart) - 1
	}
	if n2 < 1 {
		n2 = 1
	}
	top := border.Render("╭") + border.Render("─") + titleStyle.Render(titlePart) +
		border.Render(strings.Repeat("─", n2)) + hintStyle.Render(rightPart) +
		border.Render("─╮")

	lines := strings.Split(body, "\n")
	var b strings.Builder
	b.WriteString(top)
	b.WriteByte('\n')
	for i := 0; i < h-2; i++ {
		var line string
		if i < len(lines) {
			line = lines[i]
		}
		line = padRight(line, innerW)
		b.WriteString(border.Render("│") + bg.Render(" "+line+" ") + border.Render("│"))
		b.WriteByte('\n')
	}
	b.WriteString(border.Render("╰" + strings.Repeat("─", w-2) + "╯"))
	return b.String()
}

// overlay draws box centered over base, replacing the covered cells.
func overlay(base, box string, w, h int) string {
	bl := strings.Split(base, "\n")
	xl := strings.Split(box, "\n")
	bw := 0
	for _, l := range xl {
		if lw := lipgloss.Width(l); lw > bw {
			bw = lw
		}
	}
	bh := len(xl)
	if bw >= w || bh >= h {
		return box
	}
	x := (w - bw) / 2
	y := (h - bh) / 2

	out := make([]string, 0, len(bl))
	for i := 0; i < h; i++ {
		var baseLine string
		if i < len(bl) {
			baseLine = bl[i]
		}
		if i < y || i >= y+bh {
			out = append(out, padRight(baseLine, w))
			continue
		}
		left := visibleSlice(baseLine, 0, x)
		right := visibleSlice(baseLine, x+bw, w)
		row := left + "\x1b[0m" + padRight(xl[i-y], bw) + "\x1b[0m" + right
		out = append(out, padRight(row, w))
	}
	return strings.Join(out, "\n")
}

// visibleSlice keeps the printable cells in [from,to), preserving ANSI escapes.
func visibleSlice(s string, from, to int) string {
	var b strings.Builder
	col := 0
	for i := 0; i < len(s); {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) && (s[j] < 0x40 || s[j] > 0x7e) {
				j++
			}
			if j < len(s) {
				j++
			}
			b.WriteString(s[i:j])
			i = j
			continue
		}
		r, size := decodeRune(s[i:])
		if col >= from && col < to {
			b.WriteString(s[i : i+size])
		}
		col += runewidth.RuneWidth(r)
		i += size
	}
	return b.String()
}

func decodeRune(s string) (rune, int) {
	for i, r := range s {
		_ = i
		return r, len(string(r))
	}
	return ' ', 1
}

// padRight pads s with spaces to display width w (ANSI-aware).
func padRight(s string, w int) string {
	d := w - lipgloss.Width(s)
	if d <= 0 {
		return s
	}
	return s + strings.Repeat(" ", d)
}

// clip truncates plain text to at most w display cells, adding an ellipsis.
func clip(s string, w int) string {
	if lipgloss.Width(s) <= w {
		return s
	}
	if w <= 1 {
		return "…"
	}
	var b strings.Builder
	col := 0
	for _, r := range s {
		rw := runewidth.RuneWidth(r)
		if col+rw > w-1 {
			break
		}
		b.WriteRune(r)
		col += rw
	}
	b.WriteString("…")
	return b.String()
}
