package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"cal-tui/internal/model"
	"cal-tui/internal/nlp"
	"cal-tui/internal/store"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

// cliUsage is printed by `cal-tui help`. The same file the TUI reads is used,
// so events added here show up in the app and vice versa.
const cliUsage = `cal-tui — terminal calendar

USAGE:
  cal-tui [options] [<command> [args...]]

With no command, cal-tui opens the interactive calendar. Commands operate on
the same data file (default ~/.local/share/cal-tui/calendar.ics).

COMMANDS:
  add <event>       add an event from natural language
                    "cal-tui add dentist fri 3pm @personal"
  edit <query> <event>
                    replace the title/time of the one event matching <query>
                    "cal-tui edit dentist dentist mon 4pm @family"
  delete <query>    delete the one event matching <query> (whole series)
  delete <query> on <date>
                    delete only the occurrence on <date>
                    "cal-tui delete gym on dec 3"
  today             list today's events
  tomorrow          list tomorrow's events
  next [days]       list the next 5 upcoming events (default 90-day window)
  search <query>    search upcoming events by title, calendar, or location
  calendars         list calendars with their event counts
  backups           list daily backups of the calendar file
  restore [name]    restore a backup ("latest" by default)
  remind            fire desktop reminders for events starting soon;
                    use with cron/systemd for background reminders
  remind --install  install a systemd user timer (every 5 minutes)
  remind --uninstall
                    remove that timer
  config            write a starter config file (custom themes, settings)
  help              show this help

OPTIONS:
  --version, -v     print version

EXAMPLES:
  cal-tui add "coffee with alex tomorrow 10am @work"
  cal-tui add "flight to lisbon nov 20 all day @personal"
  cal-tui edit "coffee" "coffee with alex thu 11am @work"
  cal-tui delete dentist
  cal-tui search alex
  cal-tui today
  cal-tui next

With no command, the interactive calendar opens. Press ? inside for shortcut
help. Add events quickly while the app is open too: press 'a' and type
naturally, exactly as you would with "add".

edit and delete act on the whole recurring series by default. Add "on <date>"
to delete a single occurrence of a series.
`

func runCLI(args []string) int {
	if len(args) < 1 {
		usage()
		return 0
	}
	switch args[0] {
	case "help", "--help", "-h":
		usage()
		return 0
	case "--version", "-v":
		fmt.Printf("cal-tui %s\n", version)
		return 0
	case "add":
		if err := cliAdd(strings.Join(args[1:], " ")); err != nil {
			return cliFail(err)
		}
		return 0
	case "today":
		if err := cliDay(time.Now()); err != nil {
			return cliFail(err)
		}
		return 0
	case "tomorrow":
		if err := cliDay(time.Now().AddDate(0, 0, 1)); err != nil {
			return cliFail(err)
		}
		return 0
	case "next":
		days := 90
		if len(args) > 1 {
			if n, err := strconv.Atoi(args[1]); err == nil && n > 0 {
				days = n
			}
		}
		if err := cliNext(days); err != nil {
			return cliFail(err)
		}
		return 0
	case "search":
		if err := cliSearch(strings.Join(args[1:], " ")); err != nil {
			return cliFail(err)
		}
		return 0
	case "calendars":
		if err := cliCalendars(); err != nil {
			return cliFail(err)
		}
		return 0
	case "edit":
		if len(args) < 3 {
			return cliFail(fmt.Errorf("usage: cal-tui edit <query> <new event>"))
		}
		if err := cliEdit(args[1], strings.Join(args[2:], " ")); err != nil {
			return cliFail(err)
		}
		return 0
	case "delete":
		query, when, single, err := parseDeleteArgs(args[1:])
		if err != nil {
			return cliFail(err)
		}
		if err := cliDelete(query, when, single); err != nil {
			return cliFail(err)
		}
		return 0
	case "backups":
		if err := cliBackups(); err != nil {
			return cliFail(err)
		}
		return 0
	case "restore":
		name := "latest"
		if len(args) > 1 {
			name = args[1]
		}
		if err := cliRestore(name); err != nil {
			return cliFail(err)
		}
		return 0
	case "remind":
		if err := cliRemind(args[1:]); err != nil {
			return cliFail(err)
		}
		return 0
	case "config":
		if err := cliConfig(); err != nil {
			return cliFail(err)
		}
		return 0
	default:
		fmt.Fprintf(os.Stderr, "cal-tui: unknown command %q\n\n", args[0])
		usage()
		return 2
	}
}

func usage() { fmt.Print(cliUsage) }

// cliConfig writes a starter config file the first time, then prints its path.
func cliConfig() error {
	db, err := store.Load()
	if err != nil {
		return err
	}
	path, err := store.WriteConfig(db)
	if err != nil {
		return err
	}
	fmt.Printf("Config: %s\n", path)
	fmt.Println("Edit themes, theme, week_start, and default_view, then restart cal-tui.")
	return nil
}

func cliFail(err error) int {
	fmt.Fprintf(os.Stderr, "cal-tui: %v\n", err)
	return 1
}

// lockStore takes the write lock and explains how to release it.
func lockStore() (func(), error) {
	unlock, err := store.Lock()
	if errors.Is(err, store.ErrLocked) {
		return nil, fmt.Errorf("%w — close the interactive calendar first", err)
	}
	return unlock, err
}

// cliAdd parses natural language and saves an event to the shared store.
func cliAdd(input string) error {
	if strings.TrimSpace(input) == "" {
		return fmt.Errorf("give an event, e.g. \"dentist fri 3pm @personal\"")
	}
	unlock, err := lockStore()
	if err != nil {
		return err
	}
	defer unlock()
	db, err := store.Load()
	if err != nil {
		return err
	}
	// A brand-new install has no calendars yet. Seed the defaults so events
	// land somewhere visible instead of vanishing into an empty store.
	if len(db.Calendars) == 0 {
		db.Calendars = store.DefaultCalendars()
	}
	r := nlp.Parse(input, time.Now(), db.VisibleCalendars())
	if !r.Valid {
		return fmt.Errorf("could not parse an event title from %q", input)
	}
	cal := r.Calendar
	if cal == "" {
		cal = cliDefaultCalendar(db)
	}
	ev := model.Event{
		ID:            store.ID(),
		Title:         r.Title,
		Calendar:      cal,
		Start:         r.Start,
		End:           r.End,
		AllDay:        r.AllDay,
		Recurrence:    r.Recurrence,
		RecurInterval: r.RecurInterval,
		RecurCount:    r.RecurCount,
		RecUntil:      r.RecurUntil,
	}
	db.Events = append(db.Events, ev)
	if err := store.Save(db); err != nil {
		return err
	}
	when := ev.Start.Format("Mon Jan 2, 3:04pm")
	if ev.AllDay {
		when = ev.Start.Format("Mon Jan 2") + " · all day"
	}
	fmt.Printf("Added %q · %s · %s\n", ev.Title, cal, when)
	return nil
}

func cliDefaultCalendar(db *model.DB) string {
	for _, c := range db.Calendars {
		if c.Visible {
			return c.Name
		}
	}
	if len(db.Calendars) > 0 {
		return db.Calendars[0].Name
	}
	return "Personal"
}

func cliDay(day time.Time) error {
	db, err := store.Load()
	if err != nil {
		return err
	}
	from := startOfDay(day)
	occs := db.Occurrences(from, from.AddDate(0, 0, 1))
	fmt.Println(day.Format("Monday, Jan 2"))
	if len(occs) == 0 {
		fmt.Println("  nothing scheduled")
		return nil
	}
	for _, oc := range occs {
		fmt.Printf("  %-17s%s\n", cliSlotLabel(oc)+" ", cliEventLine(oc))
	}
	return nil
}

func cliNext(days int) error {
	db, err := store.Load()
	if err != nil {
		return err
	}
	now := time.Now()
	occs := db.Occurrences(now, now.AddDate(0, 0, days))
	if len(occs) == 0 {
		return fmt.Errorf("no upcoming events in the next %d days", days)
	}
	n := 5
	if len(occs) < n {
		n = len(occs)
	}
	for _, oc := range occs[:n] {
		when := oc.Start.Format("3:04pm")
		if oc.AllDay {
			when = "all day"
		}
		fmt.Printf("%-10s  %-7s  %s\n", oc.Start.Format("Mon Jan 2"), when, cliEventLine(oc))
	}
	if len(occs) > n {
		fmt.Printf("... showing %d of %d in the next %d days\n", n, len(occs), days)
	}
	return nil
}

// findEvents returns whole-series events whose title matches query, or the
// event with that exact id. Overrides are skipped so a series is edited and
// deleted as one unit.
func findEvents(db *model.DB, query string) []model.Event {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil
	}
	// An exact id, or a unique id prefix, selects one event; this is what
	// makes the hint printed by resolveEvent usable.
	if len(q) >= 6 && strings.HasPrefix(q, "ev_") {
		var byID []model.Event
		for _, ev := range db.Events {
			if strings.HasPrefix(strings.ToLower(ev.ID), q) {
				byID = append(byID, ev)
			}
		}
		if len(byID) > 0 {
			return byID
		}
	}
	var out []model.Event
	for _, ev := range db.Events {
		if ev.SeriesID != "" {
			continue
		}
		if strings.Contains(strings.ToLower(ev.Title), q) {
			out = append(out, ev)
		}
	}
	return out
}

// resolveEvent picks the single event matching query, or explains the choices.
func resolveEvent(db *model.DB, query string) (model.Event, error) {
	matches := findEvents(db, query)
	switch len(matches) {
	case 0:
		return model.Event{}, fmt.Errorf("no event matches %q", query)
	case 1:
		return matches[0], nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%q matches %d events (be more specific):", query, len(matches))
	for i, ev := range matches {
		if i == 8 {
			b.WriteString("\n  …")
			break
		}
		fmt.Fprintf(&b, "\n  %s  %s · %s", ev.ID, ev.Title, ev.Start.Format("Mon Jan 2 3:04pm"))
	}
	return model.Event{}, fmt.Errorf("%s", b.String())
}

func cliSearch(query string) error {
	if strings.TrimSpace(query) == "" {
		return fmt.Errorf("usage: cal-tui search <query>")
	}
	db, err := store.Load()
	if err != nil {
		return err
	}
	q := strings.ToLower(query)
	now := time.Now()
	const limit = 10
	var hits []model.Occurrence
	more := false
	for _, oc := range db.Occurrences(now, now.AddDate(0, 0, 365)) {
		ev := oc.Event
		if strings.Contains(strings.ToLower(ev.Title), q) ||
			strings.Contains(strings.ToLower(ev.Calendar), q) ||
			strings.Contains(strings.ToLower(ev.Location), q) {
			if len(hits) == limit {
				more = true
				break
			}
			hits = append(hits, oc)
		}
	}
	if len(hits) == 0 {
		fmt.Printf("no upcoming events match %q\n", query)
		return nil
	}
	for _, oc := range hits {
		fmt.Printf("%-10s  %-17s%s  [%s]\n", oc.Start.Format("Mon Jan 2"), cliSlotLabel(oc)+" ", cliEventLine(oc), oc.Event.ID)
	}
	if more {
		fmt.Printf("... showing %d of more matches\n", limit)
	}
	return nil
}

func cliCalendars() error {
	db, err := store.Load()
	if err != nil {
		return err
	}
	if len(db.Calendars) == 0 {
		fmt.Println("no calendars yet — run cal-tui to set them up")
		return nil
	}
	counts := map[string]int{}
	for _, ev := range db.Events {
		if ev.SeriesID == "" {
			counts[ev.Calendar]++
		}
	}
	for _, c := range db.Calendars {
		vis := "shown"
		if !c.Visible {
			vis = "hidden"
		}
		plural := "events"
		if counts[c.Name] == 1 {
			plural = "event"
		}
		fmt.Printf("%-14s %-8s %-7s %d %s\n", c.Name, c.Slot, vis, counts[c.Name], plural)
	}
	return nil
}

func cliEdit(query, text string) error {
	unlock, err := lockStore()
	if err != nil {
		return err
	}
	defer unlock()
	db, err := store.Load()
	if err != nil {
		return err
	}
	ev, err := resolveEvent(db, query)
	if err != nil {
		return err
	}
	r := nlp.Parse(text, time.Now(), db.VisibleCalendars())
	if !r.Valid {
		return fmt.Errorf("could not parse an event title from %q", text)
	}
	orig := ev
	ev.Title = r.Title
	ev.Start = r.Start
	ev.End = r.End
	ev.AllDay = r.AllDay
	if r.Recurrence != model.Once {
		ev.Recurrence = r.Recurrence
		ev.RecurInterval = r.RecurInterval
		ev.RecurCount = r.RecurCount
		if !r.RecurUntil.IsZero() {
			ev.RecUntil = r.RecurUntil
		}
	} else if hasWord(r.Matched, "once") || hasWord(r.Matched, "never") {
		// "once" / "never repeat" clears the series on edit.
		ev.Recurrence = model.Once
		ev.RecurInterval, ev.RecurCount, ev.RecUntil = 0, 0, time.Time{}
		ev.ExDates = nil
	}
	if r.Calendar != "" {
		ev.Calendar = r.Calendar
	}
	// Keep exception times aligned when the series itself moves.
	if delta := ev.Start.Sub(orig.Start); delta != 0 {
		for k := range ev.ExDates {
			ev.ExDates[k] = ev.ExDates[k].Add(delta)
		}
		for i := range db.Events {
			if db.Events[i].SeriesID == ev.ID {
				db.Events[i].RecurrenceID = db.Events[i].RecurrenceID.Add(delta)
			}
		}
	}
	for i := range db.Events {
		if db.Events[i].ID == ev.ID {
			db.Events[i] = ev
			break
		}
	}
	if err := store.Save(db); err != nil {
		return err
	}
	fmt.Printf("Edited %q · %s · %s\n", ev.Title, ev.Calendar, ev.Start.Format("Mon Jan 2, 3:04pm"))
	return nil
}

func cliDelete(query string, when time.Time, single bool) error {
	unlock, err := lockStore()
	if err != nil {
		return err
	}
	defer unlock()
	db, err := store.Load()
	if err != nil {
		return err
	}
	ev, err := resolveEvent(db, query)
	if err != nil {
		return err
	}
	if single && ev.Recurrence != model.Once {
		start, ok := occurrenceOn(db, ev, when)
		if !ok {
			return fmt.Errorf("%q has no occurrence on %s", ev.Title, when.Format("Mon Jan 2"))
		}
		db.ExcludeOccurrence(ev.ID, start)
		if err := store.Save(db); err != nil {
			return err
		}
		fmt.Printf("Deleted %q on %s\n", ev.Title, when.Format("Mon Jan 2"))
		return nil
	}
	db.RemoveSeries(ev.ID)
	if err := store.Save(db); err != nil {
		return err
	}
	fmt.Printf("Deleted %q", ev.Title)
	if ev.Recurrence != model.Once {
		fmt.Print(" and its series")
	}
	fmt.Println()
	return nil
}

// hasWord reports whether words contains w (case-insensitive).
func hasWord(words []string, w string) bool {
	for _, x := range words {
		if strings.EqualFold(x, w) {
			return true
		}
	}
	return false
}

// parseDeleteArgs splits "query on <date>" into the query and a single-day
// delete. Without " on " the whole series is deleted.
func parseDeleteArgs(args []string) (query string, when time.Time, single bool, err error) {
	if len(args) == 0 {
		return "", time.Time{}, false, fmt.Errorf("usage: cal-tui delete <query> [on <date>]")
	}
	q := strings.Join(args, " ")
	if idx := strings.LastIndex(strings.ToLower(q), " on "); idx > 0 {
		dateText := q[idx+len(" on "):]
		if d, ok := parseDeleteDate(dateText); ok {
			return strings.TrimSpace(q[:idx]), d, true, nil
		}
	}
	return q, time.Time{}, false, nil
}

// parseDeleteDate resolves a date phrase ("dec 3", "2026-12-03", "tomorrow")
// to a day. It reuses the event parser so date syntax stays consistent.
func parseDeleteDate(text string) (time.Time, bool) {
	// The parser needs a title word before a bare date, otherwise the date is
	// swallowed as the title.
	r := nlp.Parse("x "+text, time.Now(), nil)
	if !r.Valid {
		return time.Time{}, false
	}
	// Strip the title: the parser sets Start to the requested day at the given
	// time (or today's midnight when only a date is given), so take the date.
	return time.Date(r.Start.Year(), r.Start.Month(), r.Start.Day(), 0, 0, 0, 0, r.Start.Location()), true
}

// occurrenceOn finds the start time of the series occurrence falling on when.
func occurrenceOn(db *model.DB, ev model.Event, when time.Time) (time.Time, bool) {
	day := time.Date(when.Year(), when.Month(), when.Day(), 0, 0, 0, 0, when.Location())
	for _, oc := range db.Occurrences(day, day.AddDate(0, 0, 1)) {
		if oc.Event.ID == ev.ID {
			return oc.Start, true
		}
	}
	return time.Time{}, false
}

func cliBackups() error {
	names, err := store.Backups()
	if err != nil {
		return err
	}
	if len(names) == 0 {
		fmt.Println("no backups yet — one is saved per day when cal-tui changes the calendar")
		return nil
	}
	for _, n := range names {
		fmt.Println(n)
	}
	fmt.Println("\nrestore with: cal-tui restore <name>  (or `cal-tui restore` for the latest)")
	return nil
}

func cliRestore(name string) error {
	unlock, err := lockStore()
	if err != nil {
		return err
	}
	defer unlock()
	if err := store.RestoreBackup(name); err != nil {
		return err
	}
	if name == "latest" {
		fmt.Println("Restored the latest backup. Previous state saved as pre-restore-*.ics")
	} else {
		fmt.Printf("Restored %s. Previous state saved as pre-restore-*.ics\n", name)
	}
	return nil
}

func cliEventLine(oc model.Occurrence) string {
	s := "● " + oc.Event.Title
	if oc.Event.Recurrence != model.Once {
		s += " ↻"
	}
	if oc.Event.Location != "" {
		s += " · " + oc.Event.Location
	}
	return s
}

func cliSlotLabel(oc model.Occurrence) string {
	if oc.AllDay {
		return "all day"
	}
	return oc.Start.Format("3:04pm") + " - " + oc.End.Format("3:04pm")
}

// cliRemind fires a desktop notification for the next event within the
// configured reminder lead, then exits. Useful from cron or a systemd timer
// so reminders work even when the TUI is closed.
func cliRemind(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "--install":
			return installReminderTimer()
		case "--uninstall":
			return uninstallReminderTimer()
		default:
			return fmt.Errorf("unknown remind option %q (try --install or --uninstall)", args[0])
		}
	}
	if _, err := exec.LookPath("notify-send"); err != nil {
		return fmt.Errorf("notify-send not found (Linux only); no reminder sent")
	}
	unlock, err := lockStore()
	if err != nil {
		// The TUI already fires reminders while it is open; stay quiet.
		if errors.Is(err, store.ErrLocked) {
			return nil
		}
		return err
	}
	defer unlock()
	db, err := store.Load()
	if err != nil {
		return err
	}
	lead := db.Settings.ReminderLead()
	if lead <= 0 {
		return nil
	}
	now := time.Now()
	var next model.Occurrence
	for _, oc := range db.Occurrences(now, now.Add(lead)) {
		if oc.AllDay || !oc.Start.After(now) {
			continue
		}
		next = oc
		break
	}
	if next.Event.ID == "" {
		return nil
	}
	// A timer runs every few minutes; notify each occurrence only once.
	key := next.Event.ID + "@" + strconv.FormatInt(next.Start.Unix(), 10)
	if store.ReminderSeen(key) {
		return nil
	}
	body := "Starts in " + untilLabel(next.Start) + " · " + next.Start.Format("3:04pm")
	if next.Event.Location != "" {
		body += " · " + next.Event.Location
	}
	if err := exec.Command("notify-send", "-a", "cal-tui", next.Event.Title, body).Run(); err != nil {
		// Mark seen anyway: a broken notifier (no DBus session) must not
		// retry the same occurrence on every timer tick.
		_ = store.MarkReminderSeen(key)
		return err
	}
	return store.MarkReminderSeen(key)
}

const reminderServiceName = "cal-tui-remind"

// installReminderTimer writes and enables a systemd user timer that runs
// `cal-tui remind` every 5 minutes. Falls back to a cron line when systemd is
// unavailable.
func installReminderTimer() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cfg, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(cfg, "systemd", "user")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	service := fmt.Sprintf(`[Unit]
Description=cal-tui event reminders

[Service]
Type=oneshot
ExecStart=%s remind
`, exe)
	timer := `[Unit]
Description=Run cal-tui reminders every 5 minutes

[Timer]
OnBootSec=1min
OnUnitActiveSec=5min
AccuracySec=1s

[Install]
WantedBy=timers.target
`
	if err := os.WriteFile(filepath.Join(dir, reminderServiceName+".service"), []byte(service), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, reminderServiceName+".timer"), []byte(timer), 0o644); err != nil {
		return err
	}
	if _, err := exec.LookPath("systemctl"); err != nil {
		fmt.Printf("systemd not found. Add this cron line instead:\n\n*/5 * * * * %s remind\n", exe)
		return nil
	}
	for _, cmd := range [][]string{
		{"systemctl", "--user", "daemon-reload"},
		{"systemctl", "--user", "enable", "--now", reminderServiceName + ".timer"},
	} {
		if out, err := exec.Command(cmd[0], cmd[1:]...).CombinedOutput(); err != nil {
			fmt.Printf("systemctl failed: %v\n%s\nAdd this cron line instead:\n\n*/5 * * * * %s remind\n",
				err, strings.TrimSpace(string(out)), exe)
			return nil
		}
	}
	fmt.Println("Installed systemd user timer: cal-tui-remind.timer (every 5 minutes)")
	return nil
}

// uninstallReminderTimer disables the timer and removes its unit files.
func uninstallReminderTimer() error {
	cfg, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(cfg, "systemd", "user")
	if _, err := exec.LookPath("systemctl"); err == nil {
		_ = exec.Command("systemctl", "--user", "disable", "--now", reminderServiceName+".timer").Run()
	}
	for _, ext := range []string{".service", ".timer"} {
		if err := os.Remove(filepath.Join(dir, reminderServiceName+ext)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	if _, err := exec.LookPath("systemctl"); err == nil {
		_ = exec.Command("systemctl", "--user", "daemon-reload").Run()
	}
	fmt.Println("Removed cal-tui reminder timer")
	return nil
}

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func untilLabel(t time.Time) string {
	d := t.Sub(time.Now())
	if d < time.Minute {
		return "now"
	}
	mins := int(d.Minutes())
	days := mins / (60 * 24)
	hours := (mins % (60 * 24)) / 60
	m := mins % 60
	switch {
	case days > 0:
		return fmt.Sprintf("%dd %dh", days, hours)
	case hours > 0:
		if m == 0 {
			return fmt.Sprintf("%dh", hours)
		}
		return fmt.Sprintf("%dh %dm", hours, m)
	default:
		return fmt.Sprintf("%dm", m)
	}
}
