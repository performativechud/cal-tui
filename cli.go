package main

import (
	"fmt"
	"os"
	"os/exec"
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
  today             list today's events
  tomorrow          list tomorrow's events
  next              list the next 5 upcoming events
  remind            fire desktop reminders for events starting soon;
                    use with cron/systemd for background reminders
                    (example: cronjob every 5 minutes)
  help              show this help

OPTIONS:
  --version, -v     print version

EXAMPLES:
  cal-tui add "coffee with alex tomorrow 10am @work"
  cal-tui add "flight to lisbon nov 20 all day @personal"
  cal-tui today
  cal-tui next

With no command, the interactive calendar opens. Press ? inside for shortcut
help. Add events quickly while the app is open too: press 'a' and type
naturally, exactly as you would with "add".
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
		if err := cliNext(); err != nil {
			return cliFail(err)
		}
		return 0
	case "remind":
		if err := cliRemind(); err != nil {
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

func cliFail(err error) int {
	fmt.Fprintf(os.Stderr, "cal-tui: %v\n", err)
	return 1
}

// cliAdd parses natural language and saves an event to the shared store.
func cliAdd(input string) error {
	if strings.TrimSpace(input) == "" {
		return fmt.Errorf("give an event, e.g. \"dentist fri 3pm @personal\"")
	}
	unlock, err := store.Lock()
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
		ID:       store.ID(),
		Title:    r.Title,
		Calendar: cal,
		Start:    r.Start,
		End:      r.End,
		AllDay:   r.AllDay,
	}
	db.Events = append(db.Events, ev)
	if err := store.Save(db); err != nil {
		return err
	}
	fmt.Printf("Added %q · %s · %s · %s\n", ev.Title, cal,
		ev.Start.Format("Mon Jan 2, 3:04pm"), untilLabel(ev.Start))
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

func cliNext() error {
	db, err := store.Load()
	if err != nil {
		return err
	}
	now := time.Now()
	occs := db.Occurrences(now, now.AddDate(0, 0, 90))
	if len(occs) == 0 {
		return fmt.Errorf("no upcoming events in the next 90 days")
	}
	n := 5
	if len(occs) < n {
		n = len(occs)
	}
	for _, oc := range occs[:n] {
		fmt.Printf("%-10s  %-7s  %s\n", oc.Start.Format("Mon Jan 2"), oc.Start.Format("3:04pm"), cliEventLine(oc))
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
func cliRemind() error {
	if _, err := exec.LookPath("notify-send"); err != nil {
		return fmt.Errorf("notify-send not found (Linux only); no reminder sent")
	}
	unlock, err := store.Lock()
	if err != nil {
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
	var next model.Occurrence
	for _, oc := range db.Occurrences(time.Now(), time.Now().Add(lead)) {
		if oc.AllDay || !oc.Start.After(time.Now()) {
			continue
		}
		next = oc
		break
	}
	if next.Event.ID == "" {
		return nil
	}
	body := "Starts in " + untilLabel(next.Start) + " · " + next.Start.Format("3:04pm")
	if next.Event.Location != "" {
		body += " · " + next.Event.Location
	}
	_ = exec.Command("notify-send", "-a", "cal-tui", next.Event.Title, body).Run()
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
