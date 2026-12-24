package ui

import (
	"os/exec"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"cal-tui/internal/model"
	"cal-tui/internal/store"
	"cal-tui/internal/theme"
	"cal-tui/internal/view"
)

const sidebarWidth = 27

type modalKind int

const (
	modalNone modalKind = iota
	modalQuickAdd
	modalThemes
	modalSearch
	modalSettings
	modalHelp
	modalDetail
	modalSetup
	modalCalMgr
	modalICS
	modalGoTo
)

// Model is the root Bubble Tea model.
type Model struct {
	db     *model.DB
	th     theme.Theme
	cursor time.Time
	view   int // 0 week, 1 month, 2 agenda
	now    time.Time

	width, height int
	modal         modalKind

	quickAdd  QuickAdd
	themePick ThemePicker
	search    Search
	settings  Settings
	help      Help
	detail    Detail
	setup     SetupWizard
	calMgr    CalManager
	icsModal  ICSModal
	goTo      GoTo

	toast     string
	toastSeen time.Time

	// click tracking: remembers the last clicked cell so a second click on the
	// same target opens instead of just selecting.
	lastClick   view.Hit
	lastClickAt time.Time

	// AgendaRow is the keyboard-selected agenda event row (headers excluded).
	agendaRow int

	// drag state for click-and-drag time-range selection in the week grid.
	dragging  bool
	dragMoved bool
	dragDay   time.Time
	dragStart int
	dragEnd   int
	// dragEvents snapshots the visible occurrences when a drag starts so
	// mouse motion does not re-expand the whole calendar per cell.
	dragEvents []model.Occurrence

	// month drag selects a span of whole days.
	monthDragging  bool
	monthDragMoved bool
	monthDragStart time.Time
	monthDragEnd   time.Time

	undoStack []undoEntry

	// notified tracks events already sent a desktop reminder this run.
	notified map[string]bool

	// scrollHour is the first visible hour of the week grid; mouse wheel and
	// pgup/pgdown move it.
	scrollHour int
}

type undoEntry struct {
	label     string
	events    []model.Event
	calendars []model.Calendar
	settings  model.Settings
}

// New builds the root model.
func New(db *model.DB) Model {
	th, ok := theme.ByName(db.Settings.Theme)
	if !ok {
		th = theme.Fallback()
	}
	now := time.Now()
	m := Model{
		db:     db,
		th:     th,
		cursor: startOfDay(now),
		now:    now,
	}
	m.view = db.Settings.DefaultView
	if m.view < 0 || m.view > 2 {
		m.view = 0
	}
	if len(db.Calendars) == 0 {
		m.modal = modalSetup
		m.setup = NewSetupWizard(db.Settings.Theme)
	}
	return m
}

func (m Model) Init() tea.Cmd { return tick() }

func tick() tea.Cmd {
	return tea.Tick(20*time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// maybeNotify returns a notify-send command the first time the next event
// comes within the configured reminder lead. Notifications are once per
// occurrence per run.
func (m *Model) maybeNotify() tea.Cmd {
	lead := m.db.Settings.ReminderLead()
	if lead <= 0 {
		return nil
	}
	if _, err := exec.LookPath("notify-send"); err != nil {
		return nil
	}
	if m.notified == nil {
		m.notified = map[string]bool{}
	}
	var next model.Occurrence
	key := ""
	for _, oc := range m.db.Occurrences(m.now, m.now.Add(lead)) {
		if oc.AllDay || !oc.Start.After(m.now) {
			continue
		}
		k := oc.Event.ID + "@" + strconv.FormatInt(oc.Start.Unix(), 10)
		if m.notified[k] || store.ReminderSeen(k) {
			continue
		}
		next, key = oc, k
		break
	}
	if key == "" {
		return nil
	}
	m.notified[key] = true

	body := "Starts in " + model.UntilLabel(next.Start.Sub(m.now)) + " · " + clockLabelLocal(next.Start)
	if next.Event.Location != "" {
		body += " · " + next.Event.Location
	}
	title := next.Event.Title
	return func() tea.Msg {
		if err := exec.Command("notify-send", "-a", "cal-tui", title, body).Run(); err == nil {
			_ = store.MarkReminderSeen(key)
		}
		return nil
	}
}

type tickMsg time.Time

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case SetupThemePreviewMsg:
		m.th = msg.Theme
		return m, nil

	case CalManagerActionMsg:
		if err := store.Save(m.db); err != nil {
			m.toast = "Save failed: " + err.Error()
		} else {
			m.toast = "Updated: " + msg.Label
		}
		m.toastSeen = m.now
		return m, nil

	case ICSDoneMsg:
		m.modal = modalNone
		m.toast = msg.Toast
		m.toastSeen = m.now
		return m, nil

	case SetupDoneMsg:
		m.db.Calendars = msg.Calendars
		m.db.Settings.DefaultView = msg.DefaultView
		m.db.Settings.WeekStart = msg.WeekStart
		m.db.Settings.Theme = msg.Theme
		m.view = msg.DefaultView
		if th, ok := theme.ByName(msg.Theme); ok {
			m.th = th
		}
		if msg.AddSamples {
			m.db.Events = seedEventsForCalendars(m.now, msg.Calendars)
		}
		if err := store.Save(m.db); err != nil {
			m.toast = "Save failed: " + err.Error()
			m.toastSeen = m.now
			return m, nil
		}
		m.modal = modalNone
		m.toast = "Setup complete — press ? for help"
		m.toastSeen = m.now
		return m, nil

	case tickMsg:
		m.now = time.Time(msg)
		if m.toast != "" && m.now.Sub(m.toastSeen) > 3*time.Second {
			m.toast = ""
		}
		if m.modal == modalSearch {
			m.search.Now = m.now
		}
		return m, tea.Batch(m.maybeNotify(), tick())

	case tea.KeyMsg:
		if m.modal != modalNone {
			return m.updateModal(msg)
		}
		return m.updateGlobal(msg)

	case tea.MouseMsg:
		if m.modal != modalNone {
			return m, nil
		}
		return m.updateMouse(msg)
	}

	if m.modal != modalNone {
		return m.updateModal(msg)
	}
	return m, nil
}

func (m Model) updateGlobal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "1":
		m.view = 0
	case "2":
		m.view = 1
	case "3":
		m.view = 2
		m.clampAgendaRow()
	case "[":
		m.cursor = m.shift(-1)
		m.agendaRow = 0
	case "]":
		m.cursor = m.shift(1)
		m.agendaRow = 0
	case "t":
		m.cursor = startOfDay(m.now)
		m.agendaRow = 0
		// Scrolling moves the week window; reset it so "today" is in view.
		if y := m.now.Hour(); y >= 10 {
			m.scrollHour = view.ScrollHourFor(y - 2)
		} else {
			m.scrollHour = 0
		}
	case "g":
		m.goTo = NewGoTo(m.now)
		m.modal = modalGoTo
		return m, m.goTo.Input.Focus()
	case "a":
		m.quickAdd = NewQuickAdd(m.now, m.db.Calendars)
		m.modal = modalQuickAdd
		return m, m.quickAdd.Input.Focus()
	case "T":
		m.themePick = NewThemePicker(m.th.Name)
		m.modal = modalThemes
	case "S":
		m.settings = NewSettings(m.db, m.th.Name)
		m.modal = modalSettings
	case "/":
		m.search = NewSearch(m.db, m.now)
		m.modal = modalSearch
		return m, m.search.Input.Focus()
	case "?":
		m.help = NewHelp()
		m.modal = modalHelp
	case "u":
		m.popUndo()
	case "c":
		m.calMgr = NewCalManager(m.db)
		m.modal = modalCalMgr
	case "I":
		m.icsModal = NewICSModal(m.db)
		m.modal = modalICS
	case "esc":
		return m, nil
	case "left", "h":
		if m.view == 2 {
			m.agendaRow--
			m.clampAgendaRow()
			break
		}
		m.cursor = m.cursor.AddDate(0, 0, -1)
	case "right", "l":
		if m.view == 2 {
			m.agendaRow++
			m.clampAgendaRow()
			break
		}
		m.cursor = m.cursor.AddDate(0, 0, 1)
	case "up", "k":
		if m.view == 2 {
			m.agendaRow--
			m.clampAgendaRow()
			break
		}
		m.cursor = m.cursor.AddDate(0, 0, -7)
	case "down", "j":
		if m.view == 2 {
			m.agendaRow++
			m.clampAgendaRow()
			break
		}
		m.cursor = m.cursor.AddDate(0, 0, 7)
	case "pgup":
		m.scrollHour = view.ScrollHourFor(m.scrollHour - 3)
	case "pgdown":
		m.scrollHour = view.ScrollHourFor(m.scrollHour + 3)
	case "enter":
		return m.enterSelected(), nil
	}
	return m, nil
}

// enterSelected opens the event under the keyboard cursor for the active view.
func (m Model) enterSelected() Model {
	if m.view == 2 {
		from, _ := m.rangeForView()
		opts := m.currentOptions(from)
		opts.Events = m.db.Occurrences(from, m.rangeEnd(from))
		if oc, ok := opts.AgendaSel(); ok {
			m.cursor = startOfDay(oc.Start)
			return m.openOccDetail(oc)
		}
		return m
	}
	return m.openTargetDetail()
}

// clampAgendaRow keeps the agenda selection inside the rendered rows.
func (m *Model) clampAgendaRow() {
	from, _ := m.rangeForView()
	opts := m.currentOptions(from)
	opts.Events = m.db.Occurrences(from, m.rangeEnd(from))
	n := view.AgendaRowCount(opts)
	if n == 0 {
		m.agendaRow = 0
		return
	}
	if m.agendaRow < 0 {
		m.agendaRow = 0
	}
	if m.agendaRow >= n {
		m.agendaRow = n - 1
	}
}

// currentOptions builds view options for the active view.
func (m Model) currentOptions(from time.Time) view.Options {
	return view.Options{
		Now:        m.now,
		Cursor:     m.cursor,
		From:       from,
		Width:      m.mainWidth(),
		Height:     m.bodyHeight(),
		Cals:       m.db.Calendars,
		Theme:      m.th,
		AgendaRow:  m.agendaRow,
		WeekStart:  m.db.Settings.WeekStart,
		ScrollHour: m.scrollHour,
	}
}

// openTarget returns the occurrence under the cursor for day-based views.
func (m Model) openTarget() (model.Occurrence, bool) {
	day := startOfDay(m.cursor)
	for _, o := range m.db.Occurrences(day, day.AddDate(0, 0, 1)) {
		return o, true
	}
	return model.Occurrence{}, false
}

// openDetail shows the detail modal for an event instance starting at start.
func (m Model) openDetail(ev model.Event, start time.Time) Model {
	m.detail = NewDetail(ev, start)
	m.modal = modalDetail
	return m
}

// openOccDetail opens the detail for one occurrence.
func (m Model) openOccDetail(oc model.Occurrence) Model {
	return m.openDetail(oc.Event, oc.Start)
}

// openTargetDetail resolves the cursor's first event and opens its detail.
func (m Model) openTargetDetail() Model {
	if oc, ok := m.openTarget(); ok {
		return m.openOccDetail(oc)
	}
	m.toast = "No event here"
	m.toastSeen = time.Now()
	return m
}

func (m Model) prefillDate(day time.Time) string {
	// Always include the year: a day in the past must not roll to next year.
	return day.Format("Jan 2 2006")
}

// quickAddAt opens the composer prefilled for a day and time. The cursor sits
// after the prefill so a typed title appends to the existing tokens.
func (m Model) quickAddAt(day time.Time, minute int) Model {
	m.quickAdd = NewQuickAdd(m.now, m.db.Calendars)
	prefill := m.prefillDate(day) + " " + clockLabelLocal(minuteTime(day, minute)) + "-" + clockLabelLocal(minuteTime(day, minute+60))
	m.quickAdd.Input.SetValue(prefill)
	m.quickAdd.Input.SetCursor(len(prefill))
	m.quickAdd.reparse()
	m.modal = modalQuickAdd
	return m
}

// quickAddDay opens the composer prefilled with an all-day event, used by the
// month grid where a cell carries a day but no time.
func (m Model) quickAddDay(day time.Time) Model {
	m.quickAdd = NewQuickAdd(m.now, m.db.Calendars)
	val := m.prefillDate(day) + " all day"
	m.quickAdd.Input.SetValue(val)
	m.quickAdd.Input.SetCursor(len(val))
	m.quickAdd.reparse()
	m.modal = modalQuickAdd
	return m
}

func minuteTime(day time.Time, minute int) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), minute/60, minute%60, 0, 0, day.Location())
}

// quickAddDayRange opens the composer for an all-day event spanning two days.
func (m Model) quickAddDayRange(from, to time.Time) Model {
	m.quickAdd = NewQuickAdd(m.now, m.db.Calendars)
	val := monthRangeInput(from, to) + " all day"
	m.quickAdd.Input.SetValue(val)
	m.quickAdd.Input.SetCursor(len(val))
	m.quickAdd.reparse()
	m.modal = modalQuickAdd
	return m
}

// monthRangeInput builds the natural-language date range for two days.
// It always includes the year so a past range never rolls forward.
func monthRangeInput(from, to time.Time) string {
	if from.Year() == to.Year() && from.Month() == to.Month() {
		return from.Format("Jan 2 2006") + " - " + to.Format("2")
	}
	return from.Format("Jan 2 2006") + " - " + to.Format("Jan 2 2006")
}

// quickAddRange opens the composer prefilled with a drag-selected range. The
// cursor sits after the range so a typed title appends to it.
func (m Model) quickAddRange(day time.Time, fromMin, toMin int) Model {
	m.quickAdd = NewQuickAdd(m.now, m.db.Calendars)
	prefill := m.prefillDate(day) + " " + clockLabelLocal(minuteTime(day, fromMin)) + "-" + clockLabelLocal(minuteTime(day, toMin))
	m.quickAdd.Input.SetValue(prefill)
	m.quickAdd.Input.SetCursor(len(prefill))
	m.quickAdd.reparse()
	m.modal = modalQuickAdd
	return m
}

// scrollBy moves one step in the current view's scroll axis. The week view
// scrolls hours, month pages months, agenda moves the row selection.
func (m Model) scrollBy(up bool) Model {
	dir := 1
	if up {
		dir = -1
	}
	switch m.view {
	case 2:
		m.agendaRow += dir
		m.clampAgendaRow()
	case 1:
		m.cursor = m.shift(dir)
		m.agendaRow = 0
	default:
		m.scrollHour = view.ScrollHourFor(m.scrollHour + dir)
	}
	return m
}

// mainOrigin returns the screen cell where the main pane starts.
func (m Model) mainOrigin() (int, int) {
	side, _ := m.layoutWidths()
	return side + 1, 0
}

// updateMouse routes a mouse event through the view hit tests.
func (m Model) updateMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	ev := tea.MouseEvent(msg)

	if ev.IsWheel() {
		up := ev.Button == tea.MouseButtonWheelUp
		m = m.scrollBy(up)
		return m, nil
	}

	if ev.Action == tea.MouseActionMotion && m.dragging {
		hit := m.hitAt(ev.X, ev.Y)
		if hit.Kind == view.HitWeekSlot || hit.Kind == view.HitWeekEvent {
			// A drag stays on its starting day; the range prefill is single-day.
			if !startOfDay(hit.Day).Equal(startOfDay(m.dragDay)) {
				m.dragging = false
				m.dragMoved = false
				return m, nil
			}
			m.dragMoved = true
			if hit.Kind == view.HitWeekEvent {
				m.dragEnd = hit.Occ.End.Minute() + hit.Occ.End.Hour()*60
			} else {
				m.dragEnd = hit.Minute
			}
		}
		return m, nil
	}

	if ev.Action == tea.MouseActionMotion && m.monthDragging {
		hit := m.hitAt(ev.X, ev.Y)
		switch hit.Kind {
		case view.HitMonthDay, view.HitMonthEvent, view.HitMonthMore:
			d := startOfDay(hit.Day)
			if !d.Equal(startOfDay(m.monthDragStart)) {
				m.monthDragMoved = true
			}
			m.monthDragEnd = d
		}
		return m, nil
	}

	if ev.Action == tea.MouseActionRelease {
		m.dragEvents = nil
		if m.monthDragging {
			m.monthDragging = false
			if m.monthDragMoved {
				lo, hi := m.monthDragStart, m.monthDragEnd
				if hi.Before(lo) {
					lo, hi = hi, lo
				}
				if !lo.Equal(hi) {
					m.monthDragMoved = false
					m = m.quickAddDayRange(lo, hi)
					return m, m.quickAdd.Input.Focus()
				}
			}
			m.monthDragMoved = false
			if !m.monthDragStart.IsZero() {
				m.cursor = startOfDay(m.monthDragStart)
			}
			return m, nil
		}
		if m.dragging && m.dragMoved {
			lo, hi := m.dragEnd, m.dragStart
			if lo > hi {
				lo, hi = hi, lo
			}
			if hi-lo >= 15 {
				day := m.dragDay
				m.dragging, m.dragMoved = false, false
				m = m.quickAddRange(day, lo, hi)
				return m, m.quickAdd.Input.Focus()
			}
		}
		m.dragging, m.dragMoved = false, false
		return m, nil
	}

	if ev.Action != tea.MouseActionPress || ev.Button != tea.MouseButtonLeft {
		return m, nil
	}

	hit := m.hitAt(ev.X, ev.Y)
	double := m.isDoubleClick(hit)
	m.lastClick = hit
	m.lastClickAt = time.Now()
	m.dragging = false
	m.dragDay = time.Time{}
	m.monthDragging = false
	m.monthDragMoved = false
	m.monthDragStart = time.Time{}
	m.dragEvents = nil

	switch hit.Kind {
	case view.HitMiniDay:
		m.cursor = startOfDay(hit.Day)
	case view.HitCalRow:
		if hit.Index >= 0 && hit.Index < len(m.db.Calendars) {
			m.pushUndo("calendar visibility")
			m.db.Calendars[hit.Index].Visible = !m.db.Calendars[hit.Index].Visible
			if err := store.Save(m.db); err != nil {
				m.toast = "Save failed: " + err.Error()
				m.toastSeen = time.Now()
			}
		}
	case view.HitUpcoming:
		m.cursor = startOfDay(hit.Occ.Start)
	case view.HitWeekDay:
		m.cursor = startOfDay(hit.Day)
	case view.HitWeekSlot:
		m.cursor = startOfDay(hit.Day)
		if double {
			m.dragging = false
			m.dragMoved = false
			m = m.quickAddAt(hit.Day, hit.Minute)
			return m, m.quickAdd.Input.Focus()
		}
		m.dragging = true
		m.dragDay = hit.Day
		m.dragStart = hit.Minute
		m.dragEnd = hit.Minute + 15
		from, _ := m.rangeForView()
		m.dragEvents = m.db.Occurrences(from, m.rangeEnd(from))
	case view.HitWeekAllDay:
		m.cursor = startOfDay(hit.Day)
		if double {
			if hit.Occ.Event.ID != "" {
				return m.openOccDetail(hit.Occ), nil
			}
			m = m.quickAddDay(hit.Day)
			return m, m.quickAdd.Input.Focus()
		}
	case view.HitWeekEvent:
		m.cursor = startOfDay(hit.Day)
		if double {
			return m.openOccDetail(hit.Occ), nil
		}
	case view.HitMonthDay:
		if double {
			m.cursor = startOfDay(hit.Day)
			m = m.quickAddDay(hit.Day)
			return m, m.quickAdd.Input.Focus()
		}
		m.monthDragging = true
		m.monthDragStart = startOfDay(hit.Day)
		m.monthDragEnd = m.monthDragStart
		from, _ := m.rangeForView()
		m.dragEvents = m.db.Occurrences(from, m.rangeEnd(from))
	case view.HitMonthEvent:
		if double {
			m.cursor = startOfDay(hit.Day)
			return m.openOccDetail(hit.Occ), nil
		}
		m.monthDragging = true
		m.monthDragStart = startOfDay(hit.Day)
		m.monthDragEnd = m.monthDragStart
		from, _ := m.rangeForView()
		m.dragEvents = m.db.Occurrences(from, m.rangeEnd(from))
	case view.HitMonthMore:
		m.cursor = startOfDay(hit.Day)
		m.view = 2
		m.toast = "Showing " + hit.Day.Format("Mon Jan 2")
		m.toastSeen = time.Now()
	case view.HitAgendaEvent:
		m.cursor = startOfDay(hit.Day)
		from, _ := m.rangeForView()
		opts := m.currentOptions(from)
		opts.Events = m.db.Occurrences(from, m.rangeEnd(from))
		if r := view.AgendaRowOf(opts, hit.Occ); r >= 0 {
			m.agendaRow = r
		}
		if double {
			return m.openOccDetail(hit.Occ), nil
		}
	}
	return m, nil
}

// isDoubleClick reports whether hit repeats the previous click quickly.
func (m Model) isDoubleClick(hit view.Hit) bool {
	if m.lastClick.Kind != hit.Kind || time.Since(m.lastClickAt) > 600*time.Millisecond {
		return false
	}
	return m.lastClick.Occ.Event.ID == hit.Occ.Event.ID && startOfDay(m.lastClick.Day).Equal(startOfDay(hit.Day))
}

// hitAt converts a screen cell into a view hit.
func (m Model) hitAt(x, y int) view.Hit {
	from, _ := m.rangeForView()
	opts := m.currentOptions(from)
	cx, cy := m.mainOrigin()
	side, _ := m.layoutWidths()
	if x < side {
		upcoming := m.db.Occurrences(m.now, m.now.AddDate(0, 0, 60))
		return view.SidebarHit(opts, upcoming, x, y)
	}
	if x == side {
		return view.Hit{}
	}
	mx, my := x-cx, y-cy
	if (m.dragging || m.monthDragging) && m.dragEvents != nil {
		opts.Events = m.dragEvents
	} else {
		opts.Events = m.db.Occurrences(from, m.rangeEnd(from))
	}
	switch m.view {
	case 1:
		opts.From = m.monthGridStart(m.cursor)
		return view.MonthHit(opts, mx, my)
	case 2:
		return view.AgendaHit(opts, my)
	default:
		return view.WeekHit(opts, mx, my)
	}
}

func (m Model) bodyHeight() int {
	h := m.height - 1
	if h < 6 {
		h = 6
	}
	return h
}

func (m Model) mainWidth() int {
	_, main := m.layoutWidths()
	return main
}

// layoutWidths returns the sidebar and main widths, shrinking the sidebar
// first so a narrow terminal degrades instead of overflowing the screen.
func (m Model) layoutWidths() (int, int) {
	side := sidebarWidth
	main := m.width - side - 1
	if main < 34 {
		// Give priority to the main pane below ~62 columns.
		side = m.width - 34 - 1
		if side < 14 {
			side = 14
		}
		if side > sidebarWidth {
			side = sidebarWidth
		}
		main = m.width - side - 1
	}
	if main < 12 {
		main = 12
	}
	if side > m.width {
		side = m.width
	}
	return side, main
}

func (m Model) rangeEnd(from time.Time) time.Time {
	switch m.view {
	case 1:
		return from.AddDate(0, 0, 42)
	case 2:
		return from.AddDate(0, 0, 14)
	default:
		return from.AddDate(0, 0, 7)
	}
}

func (m Model) shift(dir int) time.Time {
	return m.shiftBy(dir, 1)
}

func (m Model) shiftBy(dir, steps int) time.Time {
	switch m.view {
	case 0: // week
		return m.cursor.AddDate(0, 0, 7*dir*steps)
	case 1: // month
		loc := m.cursor.Location()
		target := time.Date(m.cursor.Year(), m.cursor.Month()+time.Month(dir*steps), 1, 0, 0, 0, 0, loc)
		last := target.AddDate(0, 1, -1).Day()
		day := m.cursor.Day()
		if day > last {
			day = last
		}
		return time.Date(target.Year(), target.Month(), day, 0, 0, 0, 0, loc)
	default: // agenda
		return m.cursor.AddDate(0, 0, 14*dir*steps)
	}
}

func (m Model) updateModal(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.modal == modalSetup {
		if key, ok := msg.(tea.KeyMsg); ok && key.String() == "ctrl+c" {
			return m, tea.Quit
		}
		// Setup must complete before any event can be saved; esc inside it
		// only cancels the custom-name input, never the wizard.
		var cmd tea.Cmd
		m.setup, cmd = m.setup.Update(msg)
		return m, cmd
	}
	key, isKey := msg.(tea.KeyMsg)
	if isKey {
		switch key.String() {
		case "esc":
			if m.modal == modalDetail && m.detail.Mode != DetailView {
				m.detail.Mode = DetailView
				return m, nil
			}
			if m.modal == modalThemes {
				m.th = m.originalTheme()
			}
			m.modal = modalNone
			m.quickAdd.Input.Blur()
			m.search.Input.Blur()
			return m, nil
		case "ctrl+c":
			return m, tea.Quit
		}
	}

	if m.modal == modalCalMgr {
		if key, ok := msg.(tea.KeyMsg); ok && m.calMgrMutates(key.String()) {
			m.pushUndo("calendar change")
		}
		var cmd tea.Cmd
		m.calMgr, cmd = m.calMgr.Update(msg)
		return m, cmd
	}
	if m.modal == modalICS {
		if key, ok := msg.(tea.KeyMsg); ok && key.String() == "enter" && !m.icsModal.export {
			m.pushUndo("import events")
		}
		var cmd tea.Cmd
		m.icsModal, cmd = m.icsModal.Update(msg)
		return m, cmd
	}
	if m.modal == modalGoTo {
		if key, ok := msg.(tea.KeyMsg); ok && key.String() == "esc" {
			m.modal = modalNone
			m.goTo.Input.Blur()
			return m, nil
		}
		var cmd tea.Cmd
		var done bool
		m.goTo, cmd, done = m.goTo.Update(msg)
		if done {
			m.cursor = m.goTo.Date
			m.agendaRow = 0
			m.modal = modalNone
			m.goTo.Input.Blur()
			m.toast = "Jumped to " + m.cursor.Format("Mon Jan 2")
			m.toastSeen = m.now
			return m, nil
		}
		return m, cmd
	}
	if m.modal == modalDetail {
		key, isKey := msg.(tea.KeyMsg)
		if !isKey {
			return m, nil
		}
		ev := m.detail.Event
		start := m.detail.Start
		if start.IsZero() {
			start = ev.Start
		}
		switch key.String() {
		case "e":
			if ev.SeriesID == "" && ev.Recurrence != model.Once {
				m.detail.Mode = DetailEditScope
				return m, nil
			}
			return m.beginEdit(false), nil
		case "d":
			if ev.SeriesID == "" && ev.Recurrence != model.Once {
				m.detail.Mode = DetailDeleteScope
				return m, nil
			}
			m.detail.Mode = DetailConfirmDelete
			return m, nil
		case "o":
			switch m.detail.Mode {
			case DetailEditScope:
				return m.beginEdit(true), nil
			case DetailDeleteScope:
				return m.deleteScope(ev, start, true), nil
			}
			return m, nil
		case "a":
			switch m.detail.Mode {
			case DetailEditScope:
				return m.beginEdit(false), nil
			case DetailDeleteScope:
				return m.deleteScope(ev, start, false), nil
			}
			return m, nil
		case "y":
			if m.detail.Mode == DetailConfirmDelete {
				if ev.SeriesID != "" {
					return m.deleteScope(ev, start, true), nil
				}
				if err := m.deleteEvent(ev.ID); err != nil {
					m.toast = "Save failed: " + err.Error()
				} else {
					m.toast = "Deleted \"" + ev.Title + "\""
				}
				m.modal = modalNone
				m.toastSeen = time.Now()
			}
			return m, nil
		case "n":
			m.detail.Mode = DetailView
			return m, nil
		}
		return m, nil
	}

	var cmd tea.Cmd
	switch m.modal {
	case modalQuickAdd:
		if isKey && key.String() == "enter" {
			m = m.saveQuickAdd()
			return m, nil
		}
		m.quickAdd, cmd = m.quickAdd.Update(msg)
		return m, cmd

	case modalThemes:
		m.themePick, cmd = m.themePick.Update(msg)
		if isKey && key.String() == "enter" {
			if t, ok := theme.ByName(m.themePick.ThemeName()); ok {
				if t.Name != m.db.Settings.Theme {
					m.pushUndo("theme change")
				}
				m.th = t
				m.db.Settings.Theme = t.Name
				if err := store.Save(m.db); err != nil {
					m.toast = "Save failed: " + err.Error()
				} else {
					m.toast = "Theme: " + m.th.Name
				}
			} else {
				m.toast = "Theme: " + m.th.Name
			}
			m.toastSeen = time.Now()
			m.modal = modalNone
			return m, cmd
		}
		// Live preview: follow the hovered selection.
		if t, ok := theme.ByName(m.themePick.ThemeName()); ok {
			m.th = t
		}
		return m, cmd

	case modalSearch:
		m.search, cmd = m.search.Update(msg)
		if isKey && key.String() == "enter" {
			if hit, ok := m.search.Selected(); ok {
				if hit.Start.IsZero() {
					m.toast = "\"" + hit.Event.Title + "\" has no upcoming occurrence"
				} else {
					m.cursor = startOfDay(hit.Start)
					m.view = 2
					m.toast = "Jumped to \"" + hit.Event.Title + "\""
				}
				m.toastSeen = time.Now()
			}
			m.modal = modalNone
			m.search.Input.Blur()
		}
		return m, cmd

	case modalSettings:
		before := strings.Join(m.settings.Values, "\x00")
		m.settings, cmd = m.settings.Update(msg)
		if strings.Join(m.settings.Values, "\x00") != before {
			m.pushUndo("settings change")
			m.syncSettings()
		}
		return m, cmd

	case modalHelp:
		m.help, cmd = m.help.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Model) originalTheme() theme.Theme {
	if t, ok := theme.ByName(m.themePick.Original); ok {
		return t
	}
	return theme.Fallback()
}

func (m Model) beginEdit(single bool) Model {
	ev := m.detail.Event
	orig := ev
	if single {
		start := m.detail.Start
		if start.IsZero() {
			start = ev.Start
		}
		occ := ev
		occ.Start = start
		if ev.AllDay {
			occ.End = start.AddDate(0, 0, 1)
		} else {
			occ.End = start.Add(ev.End.Sub(ev.Start))
		}
		ev = occ
	}
	m.quickAdd = NewQuickAddForEdit(m.now, m.db.Calendars, ev)
	if single {
		m.quickAdd.OverrideParentID = orig.ID
		m.quickAdd.OverrideStart = ev.Start
	}
	m.modal = modalQuickAdd
	return m
}

// deleteScope removes one instance or the whole series.
func (m Model) deleteScope(ev model.Event, start time.Time, single bool) Model {
	var err error
	label := "Deleted this event"
	if single {
		if ev.SeriesID != "" {
			// Deleting an override restores the original instance.
			if err = m.deleteEvent(ev.ID); err == nil {
				m.db.RestoreOccurrence(ev.SeriesID, ev.RecurrenceID)
				err = store.Save(m.db)
			}
		} else {
			m.pushUndo("delete this event")
			m.db.ExcludeOccurrence(ev.ID, start)
			err = store.Save(m.db)
		}
	} else {
		m.pushUndo("delete series")
		m.db.RemoveSeries(ev.ID)
		err = store.Save(m.db)
		label = "Deleted series \"" + ev.Title + "\""
	}
	if err != nil {
		m.toast = "Save failed: " + err.Error()
	} else {
		m.toast = label
	}
	m.toastSeen = time.Now()
	m.modal = modalNone
	return m
}

// calMgrMutates reports whether a key will change the calendar database.
func (m Model) calMgrMutates(k string) bool {
	switch m.calMgr.mode {
	case calMgrList:
		return k == " " || k == "c"
	case calMgrConfirmDelete:
		return k == "y" || k == "Y"
	default:
		return k == "enter"
	}
}

func (m Model) saveQuickAdd() Model {
	r := m.quickAdd.Draft()
	if !r.Valid && m.quickAdd.EditID == "" {
		// A drag-created range with no typed title still saves with a placeholder.
		if strings.TrimSpace(m.quickAdd.Input.Value()) != "" {
			r.Title = "New event"
			r.Valid = true
		}
	}
	if !r.Valid {
		m.toast = "Type a title first"
		m.toastSeen = time.Now()
		return m
	}
	if len(m.db.Calendars) == 0 {
		m.toast = "Add a calendar first (c)"
		m.toastSeen = time.Now()
		return m
	}
	cal := r.Calendar
	if cal == "" && m.quickAdd.EditID != "" {
		cal = m.quickAdd.EditOriginal.Calendar
	}
	if cal == "" {
		cal = m.defaultCalendar()
	}
	rec := r.Recurrence
	if m.quickAdd.RecurrenceSet {
		rec = m.quickAdd.Recurrence
	} else if m.quickAdd.EditID != "" && r.Recurrence == model.Once &&
		!hasMatchedWord(r.Matched, "once") && !hasMatchedWord(r.Matched, "never") {
		rec = m.quickAdd.EditOriginal.Recurrence
	}
	ev := model.Event{
		ID:            store.ID(),
		Title:         r.Title,
		Calendar:      cal,
		Start:         r.Start,
		End:           r.End,
		AllDay:        r.AllDay,
		Recurrence:    rec,
		RecurInterval: r.RecurInterval,
		RecurCount:    r.RecurCount,
		RecUntil:      r.RecurUntil,
	}
	if m.quickAdd.Expanded {
		ev.Location = m.quickAdd.Location
		if g := strings.TrimSpace(m.quickAdd.Guests); g != "" {
			for _, part := range strings.Split(g, ",") {
				if p := strings.TrimSpace(part); p != "" {
					ev.Guests = append(ev.Guests, p)
				}
			}
		}
	}

	if m.quickAdd.EditID != "" {
		// Edit keeps the id and any fields the composer did not touch.
		ev.ID = m.quickAdd.EditID
		orig := m.quickAdd.EditOriginal
		if !m.quickAdd.Expanded {
			ev.Location = orig.Location
			ev.Guests = orig.Guests
		}
		// The composer round-trips the title through the natural-language
		// parser, which strips date/time-looking words. If the user left the
		// original title in front, keep it instead of the damaged remainder.
		if in := m.quickAdd.Input.Value(); ev.Title != orig.Title &&
			strings.HasPrefix(in, orig.Title) &&
			(strings.HasPrefix(orig.Title, ev.Title) || strings.HasSuffix(orig.Title, ev.Title)) {
			ev.Title = orig.Title
		}
		// Typed recurrence text updates the schedule; otherwise keep fields
		// the composer cannot edit ("r" only cycles frequency).
		if r.Recurrence == model.Once {
			if hasMatchedWord(r.Matched, "once") || hasMatchedWord(r.Matched, "never") ||
				(m.quickAdd.RecurrenceSet && m.quickAdd.Recurrence == model.Once) {
				ev.RecUntil, ev.RecurInterval, ev.RecurCount = time.Time{}, 0, 0
			} else {
				ev.RecUntil = orig.RecUntil
				ev.RecurInterval = orig.RecurInterval
				ev.RecurCount = orig.RecurCount
			}
		}
		ev.RecurMonthDay = orig.RecurMonthDay
		ev.TZID = orig.TZID
		ev.Notes = orig.Notes
		ev.SeriesID = orig.SeriesID
		ev.RecurrenceID = orig.RecurrenceID
		ev.ExDates = append([]time.Time(nil), orig.ExDates...)
		ev.Raw = append([]string(nil), orig.Raw...)

		// The composer can name one day but not a span. Keep a multi-day
		// all-day event's span when the edit leaves the date range implicit.
		if ev.AllDay && orig.AllDay && model.AllDaySpanDays(ev) == 1 {
			if span := model.AllDaySpanDays(orig); span > 1 {
				ev.End = ev.Start.AddDate(0, 0, span)
			}
		}

		if m.quickAdd.OverrideParentID != "" {
			// Editing one instance creates an override and hides the original.
			m.pushUndo("edit event")
			ev.ID = store.ID()
			ev.SeriesID = m.quickAdd.OverrideParentID
			ev.RecurrenceID = m.quickAdd.OverrideStart
			ev.Recurrence = model.Once
			ev.RecUntil = time.Time{}
			ev.ExDates = nil
			m.db.Events = append(m.db.Events, ev)
			m.db.ExcludeOccurrence(ev.SeriesID, ev.RecurrenceID)
			if err := store.Save(m.db); err != nil {
				m.toast = "Save failed: " + err.Error()
			} else {
				m.toast = "Updated this event" + conflictSuffix(m.db, ev)
			}
		} else {
			// Keep exception times aligned when the series itself moves.
			m.pushUndo("edit event")
			if delta := ev.Start.Sub(orig.Start); delta != 0 {
				for k := range ev.ExDates {
					ev.ExDates[k] = ev.ExDates[k].Add(delta)
				}
				for i := range m.db.Events {
					if m.db.Events[i].SeriesID == ev.ID {
						m.db.Events[i].RecurrenceID = m.db.Events[i].RecurrenceID.Add(delta)
					}
				}
			}
			for i := range m.db.Events {
				if m.db.Events[i].ID == ev.ID {
					m.db.Events[i] = ev
					break
				}
			}
			if err := store.Save(m.db); err != nil {
				m.toast = "Save failed: " + err.Error()
			} else {
				m.toast = "Updated \"" + ev.Title + "\"" + conflictSuffix(m.db, ev)
			}
		}
	} else {
		m.pushUndo("add event")
		m.db.Events = append(m.db.Events, ev)
		if err := store.Save(m.db); err != nil {
			m.toast = "Save failed: " + err.Error()
		} else {
			m.toast = "Added \"" + ev.Title + "\"" + conflictSuffix(m.db, ev)
		}
	}
	m.toastSeen = time.Now()
	m.cursor = startOfDay(ev.Start)
	m.modal = modalNone
	m.quickAdd.Input.Blur()
	return m
}

// deleteEvent removes an event by id and persists.
func (m *Model) deleteEvent(id string) error {
	m.pushUndo("delete event")
	kept := m.db.Events[:0]
	for _, ev := range m.db.Events {
		if ev.ID != id {
			kept = append(kept, ev)
		}
	}
	m.db.Events = kept
	return store.Save(m.db)
}

// conflictSuffix names the first timed event that overlaps ev, for the toast.
func conflictSuffix(db *model.DB, ev model.Event) string {
	if ev.AllDay {
		return ""
	}
	for _, oc := range db.Occurrences(ev.Start, ev.End) {
		if oc.Event.ID == ev.ID || oc.AllDay {
			continue
		}
		if oc.Start.Before(ev.End) && oc.End.After(ev.Start) {
			return " · overlaps \"" + oc.Event.Title + "\""
		}
	}
	return ""
}

func (m Model) defaultCalendar() string {
	for _, c := range m.db.Calendars {
		if c.Visible {
			return c.Name
		}
	}
	if len(m.db.Calendars) > 0 {
		return m.db.Calendars[0].Name
	}
	return "Personal"
}

func (m *Model) syncSettings() {
	for i, item := range m.settings.Items {
		for ci := range m.db.Calendars {
			if item == m.db.Calendars[ci].Name {
				if i < len(m.settings.Values) {
					m.db.Calendars[ci].Visible = m.settings.Values[i] == "on"
				}
			}
		}
	}
	for i, item := range m.settings.Items {
		if i >= len(m.settings.Values) {
			break
		}
		switch item {
		case "Start week on":
			if m.settings.Values[i] == "sunday" {
				m.db.Settings.WeekStart = 1
			} else {
				m.db.Settings.WeekStart = 0
			}
		case "Default view":
			switch m.settings.Values[i] {
			case "month":
				m.db.Settings.DefaultView = 1
			case "agenda":
				m.db.Settings.DefaultView = 2
			default:
				m.db.Settings.DefaultView = 0
			}
		case "Reminder":
			val := m.settings.Values[i]
			if val == "off" {
				off := 0
				m.db.Settings.ReminderMinutes = &off
			} else if n, err := strconv.Atoi(strings.TrimSuffix(val, " min")); err == nil {
				m.db.Settings.ReminderMinutes = &n
			}
		}
	}
	if err := store.Save(m.db); err != nil {
		m.toast = "Save failed: " + err.Error()
		m.toastSeen = time.Now()
	}
}

func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return "loading…"
	}
	w, h := m.width, m.height
	bodyH := h - 1
	if bodyH < 6 {
		bodyH = 6
	}

	sideW, mainW := m.layoutWidths()

	from, to := m.rangeForView()
	occs := m.db.Occurrences(from, to)

	opts := view.Options{
		Now:        m.now,
		Cursor:     m.cursor,
		From:       from,
		Width:      mainW,
		Height:     bodyH,
		Events:     occs,
		Cals:       m.db.Calendars,
		Theme:      m.th,
		AgendaRow:  m.agendaRow,
		WeekStart:  m.db.Settings.WeekStart,
		ScrollHour: m.scrollHour,
	}
	if m.dragging {
		opts.SelDay = m.dragDay
		lo, hi := m.dragStart, m.dragEnd
		if lo > hi {
			lo, hi = hi, lo
		}
		opts.SelFrom = lo
		opts.SelTo = hi
		opts.Selecting = true
	}
	if m.monthDragging {
		opts.MonthSel = true
		opts.MonthFrom = m.monthDragStart
		opts.MonthTo = m.monthDragEnd
	}

	var main string
	switch m.view {
	case 1:
		opts.From = m.monthGridStart(m.cursor)
		main = view.Month(opts)
	case 2:
		main = view.Agenda(opts)
	default:
		main = view.Week(opts)
	}

	upcoming := m.db.Occurrences(m.now, m.now.AddDate(0, 0, 60))
	side := view.Sidebar(opts, sideW, upcoming)
	divider := lipgloss.NewStyle().
		Foreground(lipgloss.Color(m.th.Border)).
		Background(lipgloss.Color(m.th.Bg)).
		Render(vline(bodyH))

	row := joinHorizontal(side, divider, main)
	status := view.StatusBar(m.th, w, m.statusLeft(), m.statusRight())
	base := row + "\n" + status

	if m.modal != modalNone {
		return m.overlayModal(base, w, h)
	}
	return base
}

func vline(h int) string {
	lines := make([]string, h)
	for i := range lines {
		lines[i] = "│"
	}
	return strings.Join(lines, "\n")
}

func joinHorizontal(panes ...string) string {
	split := make([][]string, len(panes))
	max := 0
	for i, p := range panes {
		split[i] = strings.Split(p, "\n")
		if len(split[i]) > max {
			max = len(split[i])
		}
	}
	var b strings.Builder
	for row := 0; row < max; row++ {
		for i := range split {
			if row < len(split[i]) {
				b.WriteString(split[i][row])
			}
		}
		if row < max-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func (m Model) overlayModal(base string, w, h int) string {
	var body, title, hints string
	bw, bh := w-10, h-6
	if bw > 84 {
		bw = 84
	}
	if bw < 40 {
		bw = 40
	}
	if bw > w {
		bw = w
	}
	if bh > h-1 {
		bh = h - 1
	}

	switch m.modal {
	case modalQuickAdd:
		title, hints = "Quick add", "enter save  tab more details  esc close"
		bh = 10
		if m.quickAdd.Expanded {
			bh = 16
		}
		if bh > h-1 {
			bh = h - 1
		}
		body = m.quickAdd.View(m.th, bw-4, bh-2)
	case modalThemes:
		title, hints = "Themes", "enter keep  esc back"
		if bh > 24 {
			bh = 24
		}
		body = m.themePick.View(m.th, bw-4, bh-2)
	case modalSearch:
		title, hints = "Search", "enter open  esc close"
		if bh > 16 {
			bh = 16
		}
		body = m.search.View(m.th, bw-4, bh-2)
	case modalSettings:
		title, hints = "Settings", "space toggle  esc close"
		if bh > 16 {
			bh = 16
		}
		body = m.settings.View(m.th, bw-4, bh-2)
	case modalHelp:
		title, hints = "Help", "esc close"
		if bh > 24 {
			bh = 24
		}
		body = m.help.View(m.th, bw-4, bh-2)
	case modalSetup:
		return overlay(base, m.setup.View(m.th), w, h)
	case modalCalMgr:
		title, hints = "Calendars", "a add · r rename · space color · d delete · esc close"
		bh = 16
		if bh > h-1 {
			bh = h - 1
		}
		body = m.calMgr.View(m.th, bw-4, bh-2)
	case modalICS:
		title, hints = "Import / Export .ics", "tab mode · enter run · esc close"
		bh = 16
		if bh > h-1 {
			bh = h - 1
		}
		body = m.icsModal.View(m.th, bw-4, bh-2)
	case modalGoTo:
		title, hints = "Go to date", "enter jump  esc close"
		bh = 6
		if bh > h-1 {
			bh = h - 1
		}
		body = m.goTo.View(m.th, bw-4, bh-2)
	case modalDetail:
		title, hints = "Event", m.detail.Hints()
		bh = 14
		if bh > h-1 {
			bh = h - 1
		}
		body = m.detail.View(m.th, bw-4, bh-2)
	}
	box := Frame(m.th, title, hints, body, bw, bh)
	return overlay(base, box, w, h)
}

func (m *Model) pushUndo(label string) {
	m.undoStack = append(m.undoStack, undoEntry{
		label:     label,
		events:    cloneEvents(m.db.Events),
		calendars: append([]model.Calendar(nil), m.db.Calendars...),
		settings:  cloneSettings(m.db.Settings),
	})
	if len(m.undoStack) > 20 {
		m.undoStack = m.undoStack[len(m.undoStack)-20:]
	}
}

func (m *Model) popUndo() {
	if len(m.undoStack) == 0 {
		m.toast = "Nothing to undo"
		m.toastSeen = m.now
		return
	}
	top := m.undoStack[len(m.undoStack)-1]
	m.undoStack = m.undoStack[:len(m.undoStack)-1]
	prevEvents := m.db.Events
	prevCalendars := m.db.Calendars
	prevSettings := m.db.Settings
	m.db.Events = top.events
	m.db.Calendars = top.calendars
	m.db.Settings = top.settings
	if err := store.Save(m.db); err != nil {
		m.db.Events = prevEvents
		m.db.Calendars = prevCalendars
		m.db.Settings = prevSettings
		m.toast = "Save failed: " + err.Error()
		m.toastSeen = m.now
		return
	}
	if th, ok := theme.ByName(m.db.Settings.Theme); ok {
		m.th = th
	}
	m.toast = "Undid: " + top.label
	m.toastSeen = m.now
}

// cloneEvents copies slice fields so undo snapshots never share mutation.
func cloneEvents(evs []model.Event) []model.Event {
	out := make([]model.Event, len(evs))
	for i, ev := range evs {
		out[i] = ev
		out[i].Guests = append([]string(nil), ev.Guests...)
		out[i].ExDates = append([]time.Time(nil), ev.ExDates...)
		out[i].Raw = append([]string(nil), ev.Raw...)
	}
	return out
}

func cloneSettings(s model.Settings) model.Settings {
	if s.ReminderMinutes != nil {
		v := *s.ReminderMinutes
		s.ReminderMinutes = &v
	}
	return s
}

func (m Model) statusLeft() string {
	if m.toast != "" {
		return "✓ " + m.toast
	}
	next := ""
	for _, o := range m.db.Occurrences(m.now, m.now.AddDate(0, 0, 14)) {
		if o.End.After(m.now) || o.AllDay {
			next = o.Event.Title
			if !o.AllDay && o.Start.After(m.now) {
				next += " in " + model.UntilLabel(o.Start.Sub(m.now))
			}
			break
		}
	}
	s := "● On this computer"
	if next != "" {
		s += " · next: " + next
	}
	return s
}

func (m Model) statusRight() string {
	return "/ search  T themes  S settings  ? help"
}

func (m Model) rangeForView() (time.Time, time.Time) {
	switch m.view {
	case 1:
		s := m.monthGridStart(m.cursor)
		return s, s.AddDate(0, 0, 42)
	case 2:
		s := startOfDay(m.cursor)
		return s, s.AddDate(0, 0, 14)
	default:
		s := m.weekStartOf(m.cursor)
		return s, s.AddDate(0, 0, 7)
	}
}

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// weekStartOf is the model-side twin of the view's week start, honouring the
// saved WeekStart setting.
func (m Model) weekStartOf(t time.Time) time.Time {
	d := startOfDay(t)
	if m.db.Settings.WeekStart == 1 {
		return d.AddDate(0, 0, -int(d.Weekday()))
	}
	wd := int(d.Weekday())
	if wd == 0 {
		wd = 7
	}
	return d.AddDate(0, 0, -(wd - 1))
}

func (m Model) monthGridStart(t time.Time) time.Time {
	first := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
	return m.weekStartOf(first)
}
