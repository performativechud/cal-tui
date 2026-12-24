package ui

import (
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"cal-tui/internal/model"
	"cal-tui/internal/nlp"
	"cal-tui/internal/theme"
)

// QuickAdd is the inline event composer.
type QuickAdd struct {
	Input      textinput.Model
	Parsed     nlp.Result
	Preview    string
	Cals       []string
	Now        time.Time
	Expanded   bool
	Location   string
	Guests     string
	Recurrence model.Recurrence
	// RecurrenceSet marks a recurrence chosen with the r key, so it wins over
	// whatever the typed text parses to.
	RecurrenceSet bool

	// EditID is set when the composer edits an existing event rather than
	// creating one. EditOriginal keeps the pre-edit values for merging.
	EditID       string
	EditOriginal model.Event

	// OverrideParentID is set when editing one instance of a recurring
	// series. OverrideStart is that instance's original start.
	OverrideParentID string
	OverrideStart    time.Time
}

// NewQuickAdd builds a focused composer for now/calendars.
func NewQuickAdd(now time.Time, cals []model.Calendar) QuickAdd {
	ti := textinput.New()
	ti.Prompt = "› "
	ti.Placeholder = "coffee with Alex tomorrow 10am @personal"
	ti.CharLimit = 0
	ti.Focus()

	q := QuickAdd{Input: ti, Now: now}
	for _, c := range cals {
		q.Cals = append(q.Cals, c.Name)
	}
	q.reparse()
	return q
}

// NewQuickAddForEdit opens the composer prefilled from an existing event.
func NewQuickAddForEdit(now time.Time, cals []model.Calendar, ev model.Event) QuickAdd {
	q := NewQuickAdd(now, cals)
	q.EditID = ev.ID
	q.EditOriginal = ev
	q.Input.SetValue(eventToInput(ev))
	q.Location = ev.Location
	q.Guests = strings.Join(ev.Guests, ", ")
	q.Recurrence = ev.Recurrence
	q.reparse()
	return q
}

// eventToInput renders an event as an editable natural-language line. The
// year is always included: a bare "Jan 2" is parsed as a future date, which
// would silently move an older event into the next year.
func eventToInput(ev model.Event) string {
	day := ev.Start.Format("Jan 2 2006")
	if ev.Start.Year() == time.Now().Year() && sameDayLocal(ev.Start, time.Now()) {
		day = "today"
	}
	title := ev.Title
	if ev.Calendar != "" {
		title += " @" + strings.ToLower(ev.Calendar)
	}
	if ev.AllDay {
		if last := ev.End.AddDate(0, 0, -1); last.After(ev.Start) {
			return title + " " + monthRangeInput(ev.Start, last) + " all day"
		}
		return title + " " + day + " all day"
	}
	return title + " " + day + " " + clockLabelLocal(ev.Start) + "-" + clockLabelLocal(ev.End)
}

// reparse refreshes Parsed and Preview from the current input.
func (q *QuickAdd) reparse() {
	q.Parsed = nlp.Parse(q.Input.Value(), q.Now, q.Cals)
	q.Preview = nlp.Preview(q.Input.Value(), q.Now, q.Cals)
}

// Draft re-parses the current input on demand.
func (q QuickAdd) Draft() nlp.Result {
	return nlp.Parse(q.Input.Value(), q.Now, q.Cals)
}

// recurrenceCycle is the order the r key steps through.
var recurrenceCycle = []model.Recurrence{
	model.Once, model.Daily, model.Weekly, model.Weekdays, model.Monthly, model.Yearly,
}

func nextRecurrence(r model.Recurrence) model.Recurrence {
	for i, v := range recurrenceCycle {
		if v == r {
			return recurrenceCycle[(i+1)%len(recurrenceCycle)]
		}
	}
	return model.Once
}

func hasMatchedWord(words []string, want string) bool {
	for _, w := range words {
		if strings.EqualFold(w, want) {
			return true
		}
	}
	return false
}

// effectiveRecurrence is the r-key choice when set, else what the text parsed,
// falling back to the event's own recurrence while editing.
func (q QuickAdd) effectiveRecurrence() model.Recurrence {
	if q.RecurrenceSet {
		return q.Recurrence
	}
	if q.Parsed.Recurrence != model.Once || hasMatchedWord(q.Parsed.Matched, "once") || hasMatchedWord(q.Parsed.Matched, "never") {
		return q.Parsed.Recurrence
	}
	if q.EditID != "" {
		return q.EditOriginal.Recurrence
	}
	return model.Once
}

// Update handles keys and text input.
func (q QuickAdd) Update(msg tea.Msg) (QuickAdd, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok {
		switch k.String() {
		case "tab":
			q.Expanded = !q.Expanded
			return q, nil
		case "r":
			if q.Expanded {
				q.Recurrence = nextRecurrence(q.effectiveRecurrence())
				q.RecurrenceSet = true
				return q, nil
			}
		case "esc", "enter":
			return q, nil // parent decides
		}
	}
	var cmd tea.Cmd
	q.Input, cmd = q.Input.Update(msg)
	q.reparse()
	return q, cmd
}

// View renders the composer body.
func (q QuickAdd) View(t theme.Theme, w, h int) string {
	inner := w - 4
	if inner < 8 {
		inner = 8
	}
	q.Input.Width = inner - 4
	q.Input.PromptStyle = mxSt(t, t.Accent, true)
	q.Input.TextStyle = mxSt(t, t.Fg, false)
	q.Input.PlaceholderStyle = mxSt(t, t.Dim, false)
	q.Input.Cursor.Style = mxSt(t, t.Accent, false)

	lines := []string{
		mxRow(t, w, q.Input.View()),
	}
	if q.Preview != "" && strings.TrimSpace(q.Input.Value()) != "" {
		lines = append(lines, mxRow(t, w, mxSt(t, t.Accent, false).Render("  "+q.Preview)))
	} else {
		lines = append(lines, mxRow(t, w, mxSt(t, t.Dim, false).Render("  start typing an event…")))
	}
	lines = append(lines, mxRow(t, w, mxSt(t, t.Dim, false).Render(
		"  @name picks the calendar · tab shows details · r repeat")))

	if q.Expanded {
		lines = append(lines, mxRow(t, w, mxSt(t, t.Border, false).Render(strings.Repeat("─", w))))
		lines = append(lines, mxRow(t, w, mxSt(t, t.Dim, false).Render("  location")+mxSt(t, t.Fg, false).Render("  "+mxOr(q.Location, "—"))))
		lines = append(lines, mxRow(t, w, mxSt(t, t.Dim, false).Render("  guests")+mxSt(t, t.Fg, false).Render("    "+mxOr(q.Guests, "—"))))
		rec := q.effectiveRecurrence()
		label := "once"
		if l := model.RecurrenceLabel(rec); l != "" {
			label = l
		}
		lines = append(lines, mxRow(t, w, mxSt(t, t.Dim, false).Render("  repeat")+mxSt(t, t.Fg, false).Render("    "+label)))
		if q.Parsed.Valid {
			lines = append(lines, mxRow(t, w, mxSt(t, t.Dim, false).Render("  when")+mxSt(t, t.Fg, false).Render("      "+mxWhen(q.Parsed))))
		}
	}
	return mxBody(lines, w, h)
}

func mxWhen(r nlp.Result) string {
	if r.AllDay {
		return r.Start.Format("Mon Jan 2") + " · all day"
	}
	return r.Start.Format("Mon Jan 2, 3:04pm") + " - " + r.End.Format("3:04pm")
}

// ---- shared modal helpers ----

func mxSt(t theme.Theme, fg string, bold bool) lipgloss.Style {
	s := lipgloss.NewStyle().Background(lipgloss.Color(t.Bg)).Foreground(lipgloss.Color(fg))
	if bold {
		s = s.Bold(true)
	}
	return s
}

func mxOr(s, def string) string {
	if strings.TrimSpace(s) == "" {
		return def
	}
	return s
}

// mxRow fits one line to exactly w cells, truncating then padding.
func mxRow(t theme.Theme, w int, s string) string {
	if w <= 0 {
		return ""
	}
	sw := ansi.StringWidth(s)
	if sw > w {
		s = ansi.Truncate(s, w, "…")
		sw = ansi.StringWidth(s)
	}
	pad := w - sw
	for pad < 0 {
		pad += w
		s = ""
	}
	if pad > 0 {
		s += strings.Repeat(" ", pad)
	}
	// Re-apply bg only; inner styles keep their own foreground.
	return lipgloss.NewStyle().Background(lipgloss.Color(t.Bg)).Render(s)
}

// mxBody clips to h lines and guarantees w width.
func mxBody(lines []string, w, h int) string {
	if h > 0 && len(lines) > h {
		lines = lines[:h]
	}
	return strings.Join(lines, "\n")
}
