// Package store persists the calendar as an ICS file plus a state.json.
package store

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"cal-tui/internal/model"
)

// Path returns the ICS file location: $XDG_DATA_HOME or ~/.local/share.
func Path() string {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			home = "."
		}
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "cal-tui", "calendar.ics")
}

// ImportICS reads events from an external .ics file and assigns them to targetCalendar.
// The second result counts malformed or unsupported events that were skipped.
func ImportICS(path, targetCalendar string) ([]model.Event, int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, err
	}
	evs, _, skipped := parseICSReport(string(data))
	for i := range evs {
		if evs[i].ID == "" {
			evs[i].ID = ID()
		}
		if targetCalendar != "" {
			evs[i].Calendar = targetCalendar
		}
	}
	return evs, skipped, nil
}

// MergeImported adds or updates events by UID and by series override identity.
// It reports how many were added or updated.
func MergeImported(db *model.DB, evs []model.Event) (added, updated int) {
	byID := map[string]int{}
	byOverride := map[string]int{}
	for i, ev := range db.Events {
		byID[ev.ID] = i
		if ev.SeriesID != "" && !ev.RecurrenceID.IsZero() {
			byOverride[overrideKey(ev.SeriesID, ev.RecurrenceID)] = i
		}
	}
	for _, ev := range evs {
		if ev.SeriesID != "" && !ev.RecurrenceID.IsZero() {
			if i, ok := byOverride[overrideKey(ev.SeriesID, ev.RecurrenceID)]; ok {
				db.Events[i] = ev
				updated++
				continue
			}
		}
		if i, ok := byID[ev.ID]; ok {
			db.Events[i] = ev
			updated++
			continue
		}
		db.Events = append(db.Events, ev)
		added++
	}
	return added, updated
}

func overrideKey(seriesID string, start time.Time) string {
	return seriesID + "@" + strconv.FormatInt(start.UnixNano(), 10)
}

// ExportICS writes events (optionally filtered to one calendar) to a .ics file.
func ExportICS(path string, db *model.DB, calendarFilter string) error {
	sub := &model.DB{
		Calendars: db.Calendars,
	}
	for _, e := range db.Events {
		if calendarFilter == "" || e.Calendar == calendarFilter {
			sub.Events = append(sub.Events, e)
		}
	}
	return os.WriteFile(path, []byte(renderICS(sub)), 0o644)
}

func statePath() string {
	return filepath.Join(filepath.Dir(Path()), "state.json")
}

// Load reads the database. A missing file returns an empty DB so the UI can run first-time setup.
func Load() (*model.DB, error) {
	db := &model.DB{}
	data, err := os.ReadFile(Path())
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return &model.DB{
				Settings: model.Settings{Theme: "Match Omarchy (Retro Stripes)"},
			}, nil
		}
		return nil, err
	}
	evs, cals, _, foreign := parseICSFull(string(data))
	db.Events = evs
	db.Calendars = cals
	db.Foreign = foreign
	if s, err := loadState(); err == nil {
		db.Settings = s.Settings
		for name, visible := range s.Visible {
			for i := range db.Calendars {
				if db.Calendars[i].Name == name {
					db.Calendars[i].Visible = visible
				}
			}
		}
	}
	return db, nil
}

// Lock prevents two cal-tui processes from writing the same data. The returned
// func releases the lock; the OS drops it when the process exits.
// ErrLocked reports that another cal-tui already holds the lock.
var ErrLocked = errors.New("another cal-tui is already running")

func Lock() (func(), error) {
	dir := filepath.Dir(Path())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, "lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, ErrLocked
	}
	return func() {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
	}, nil
}

// Save writes the ICS file and state.json atomically. Before overwriting, it
// keeps one snapshot per day so a bad edit can be undone with RestoreBackup.
func Save(db *model.DB) error {
	if err := os.MkdirAll(filepath.Dir(Path()), 0o755); err != nil {
		return err
	}
	// Best effort: never block a real save because a snapshot could not be made.
	_ = snapshotDaily()
	if err := writeAtomic(Path(), []byte(renderICS(db))); err != nil {
		return err
	}
	st := state{Settings: db.Settings, Visible: map[string]bool{}}
	for _, c := range db.Calendars {
		st.Visible[c.Name] = c.Visible
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(statePath(), data)
}

// backupsDir holds daily snapshots next to the live calendar file.
func backupsDir() string { return filepath.Join(filepath.Dir(Path()), "backups") }

// backupPrefix marks daily snapshots so pruning never touches pre-restore files.
const backupPrefix = "calendar-"

const preRestorePrefix = "pre-restore-"

const backupsKept = 7

// snapshotDaily copies the current calendar to backups/calendar-YYYY-MM-DD.ics
// once per day, keeping the newest backupsKept snapshots.
func snapshotDaily() error {
	data, err := os.ReadFile(Path())
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	dir := backupsDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	name := filepath.Join(dir, backupPrefix+time.Now().Format("2006-01-02")+".ics")
	if _, err := os.Stat(name); err == nil {
		return nil
	}
	if err := writeAtomic(name, data); err != nil {
		return err
	}
	pruneBackups(dir, backupsKept)
	return nil
}

// pruneBackups deletes the oldest daily snapshots beyond keep.
func pruneBackups(dir string, keep int) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var names []string
	for _, e := range entries {
		n := e.Name()
		if !e.IsDir() && strings.HasPrefix(n, backupPrefix) && strings.HasSuffix(n, ".ics") {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for len(names) > keep {
		_ = os.Remove(filepath.Join(dir, names[0]))
		names = names[1:]
	}
}

// Backups lists daily snapshots and pre-restore copies, newest first.
func Backups() ([]string, error) {
	entries, err := os.ReadDir(backupsDir())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	type backup struct {
		name string
		mod  time.Time
	}
	var list []backup
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".ics") {
			continue
		}
		if !strings.HasPrefix(n, backupPrefix) && !strings.HasPrefix(n, preRestorePrefix) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		list = append(list, backup{n, info.ModTime()})
	}
	sort.SliceStable(list, func(i, j int) bool {
		if !list[i].mod.Equal(list[j].mod) {
			return list[i].mod.After(list[j].mod)
		}
		return list[i].name > list[j].name
	})
	names := make([]string, len(list))
	for i, b := range list {
		names[i] = b.name
	}
	return names, nil
}

// RestoreBackup replaces the live calendar with a snapshot name (or "latest").
// "latest" picks the newest daily snapshot, falling back to a pre-restore copy.
// The current file is saved first as pre-restore-<timestamp>.ics.
func RestoreBackup(name string) error {
	if name == "latest" {
		names, err := Backups()
		if err != nil {
			return err
		}
		if len(names) == 0 {
			return errors.New("no backups yet")
		}
		name = names[0]
		for _, n := range names {
			if strings.HasPrefix(n, backupPrefix) {
				name = n
				break
			}
		}
	}
	if strings.ContainsAny(name, `/\`) || !strings.HasSuffix(name, ".ics") ||
		(!strings.HasPrefix(name, backupPrefix) && !strings.HasPrefix(name, preRestorePrefix)) {
		return fmt.Errorf("not a backup name: %q", name)
	}
	dir := backupsDir()
	src := filepath.Join(dir, name)
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if cur, err := os.ReadFile(Path()); err == nil {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		name := preRestorePrefix + time.Now().Format("20060102-150405") + ".ics"
		if err := writeAtomic(filepath.Join(dir, name), cur); err != nil {
			return err
		}
	}
	prunePreRestore(dir, backupsKept)
	if err := writeAtomic(Path(), data); err != nil {
		return err
	}
	// Keep state.json consistent with the restored calendar's visibility.
	st := state{Visible: map[string]bool{}}
	if old, err := loadState(); err == nil {
		st.Settings = old.Settings
	}
	_, cals, _ := parseICSReport(string(data))
	for _, c := range cals {
		st.Visible[c.Name] = c.Visible
	}
	stateData, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(statePath(), stateData)
}

// prunePreRestore keeps the newest pre-restore snapshots.
func prunePreRestore(dir string, keep int) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var names []string
	for _, e := range entries {
		n := e.Name()
		if !e.IsDir() && strings.HasPrefix(n, "pre-restore-") && strings.HasSuffix(n, ".ics") {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for len(names) > keep {
		_ = os.Remove(filepath.Join(dir, names[0]))
		names = names[1:]
	}
}

// ID returns a random event id like "ev_1a2b3c4d5e6f7a8b".
func ID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("ev_%08x", time.Now().UnixNano())
	}
	return "ev_" + hex.EncodeToString(b[:])
}

// Seed builds demo data relative to now.
func Seed(now time.Time) *model.DB {
	db := &model.DB{Calendars: defaultCalendars(), Settings: model.Settings{Theme: "Match Omarchy (Retro Stripes)"}}
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	at := func(d int, h, m int) time.Time {
		return day.AddDate(0, 0, d).Add(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute)
	}
	allday := func(d int) time.Time { return day.AddDate(0, 0, d) }
	monday := day.AddDate(0, 0, -int(day.Weekday())+1)

	events := []model.Event{
		{ID: ID(), Title: "Standup", Calendar: "Work", Start: at(0, 9, 30), End: at(0, 9, 45), Recurrence: model.Weekdays, Location: "Meet"},
		{ID: ID(), Title: "Coffee with Alex", Calendar: "Personal", Start: at(0, 10, 0), End: at(0, 11, 0), Location: "Blue Bottle"},
		{ID: ID(), Title: "Design review", Calendar: "Work", Start: at(0, 10, 30), End: at(0, 11, 30), Guests: []string{"alex@example.com"}},
		{ID: ID(), Title: "Gym", Calendar: "Personal", Start: at(1, 18, 0), End: at(1, 19, 0), Recurrence: model.Daily},
		{ID: ID(), Title: "Dentist", Calendar: "Family", Start: at(2, 14, 0), End: at(2, 15, 0), Location: "Smile Clinic"},
		{ID: ID(), Title: "Project deadline", Calendar: "Work", Start: allday(3), End: allday(4), AllDay: true},
		{ID: ID(), Title: "Soccer practice", Calendar: "Family", Start: at(4, 17, 0), End: at(4, 18, 30), Recurrence: model.Weekly},
		{ID: ID(), Title: "Public holiday", Calendar: "Holidays", Start: allday(5), End: allday(6), AllDay: true},
		{ID: ID(), Title: "Book club", Calendar: "Personal", Start: at(6, 19, 0), End: at(6, 20, 30), Guests: []string{"sam@example.com", "jo@example.com"}},
		{ID: ID(), Title: "1:1 with manager", Calendar: "Work", Start: at(8, 11, 0), End: at(8, 11, 30), Recurrence: model.Weekly},
		{ID: ID(), Title: "Family dinner", Calendar: "Family", Start: at(9, 18, 30), End: at(9, 20, 0), Location: "Home"},
		{ID: ID(), Title: "Quarterly planning", Calendar: "Work", Start: at(12, 10, 0), End: at(12, 12, 0), Recurrence: model.Monthly},
	}
	// Anchor the weekly recurring events to the current week's Monday.
	for i := range events {
		if events[i].Recurrence == model.Weekly && strings.Contains(events[i].Title, "Soccer") {
			events[i].Start = monday.AddDate(0, 0, 3).Add(17 * time.Hour)
			events[i].End = events[i].Start.Add(90 * time.Minute)
		}
	}
	db.Events = events
	return db
}

// DefaultCalendars returns the built-in set created on a fresh install.
func DefaultCalendars() []model.Calendar { return defaultCalendars() }

func defaultCalendars() []model.Calendar {
	return []model.Calendar{
		{Name: "Personal", Slot: "peach", Visible: true},
		{Name: "Work", Slot: "blue", Visible: true},
		{Name: "Family", Slot: "green", Visible: true},
		{Name: "Holidays", Slot: "red", Visible: true},
	}
}

type state struct {
	Settings model.Settings  `json:"settings"`
	Visible  map[string]bool `json:"visible"`
}

func loadState() (state, error) {
	var s state
	data, err := os.ReadFile(statePath())
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(data, &s)
	return s, err
}

func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return err
	}
	if err := os.Rename(name, path); err != nil {
		os.Remove(name)
		return err
	}
	return nil
}

func renderICS(db *model.DB) string {
	var b strings.Builder
	writeLine(&b, "BEGIN:VCALENDAR")
	writeLine(&b, "VERSION:2.0")
	writeLine(&b, "PRODID:-//cal-tui//EN")
	// A calendar that has been emptied would make the app skip straight back
	// to setup, so always write at least one.
	cals := db.Calendars
	if len(cals) == 0 {
		cals = defaultCalendars()
	}
	for _, c := range cals {
		writeLine(&b, "X-CAL-TUI-CALENDAR:"+escapeText(c.Name)+";"+c.Slot+";"+boolFlag(c.Visible))
	}
	sorted := append([]model.Event(nil), db.Events...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Start.Before(sorted[j].Start) })
	for _, ev := range sorted {
		writeLine(&b, "BEGIN:VEVENT")
		writeLine(&b, "UID:"+escapeText(ev.ID))
		if ev.AllDay {
			writeLine(&b, "DTSTART:"+icsTime(ev.Start))
			writeLine(&b, "DTEND:"+icsTime(ev.End))
		} else {
			// Timed events go out as UTC: every client reads them correctly
			// without needing a VTIMEZONE block.
			writeLine(&b, "DTSTART:"+icsUTC(ev.Start))
			writeLine(&b, "DTEND:"+icsUTC(ev.End))
		}
		writeLine(&b, "SUMMARY:"+escapeText(ev.Title))
		if ev.Location != "" {
			writeLine(&b, "LOCATION:"+escapeText(ev.Location))
		}
		writeLine(&b, "X-CAL-TUI-CALENDAR:"+escapeText(ev.Calendar))
		writeLine(&b, "X-CAL-TUI-ALLDAY:"+boolFlag(ev.AllDay))
		// Imported ATTENDEE lines keep their parameters. Emit the generated
		// line only for guests the raw lines do not already cover.
		guests := make(map[string]bool, len(ev.Guests))
		for _, g := range ev.Guests {
			guests[strings.ToLower(g)] = true
		}
		rawGuests := make(map[string]bool)
		for _, r := range ev.Raw {
			if k, _, val, ok := splitProp(r); ok && k == "ATTENDEE" {
				if addr := attendeeAddress(unescapeText(val)); addr != "" && guests[strings.ToLower(addr)] {
					rawGuests[strings.ToLower(addr)] = true
				}
			}
		}
		for _, g := range ev.Guests {
			if rawGuests[strings.ToLower(g)] {
				continue
			}
			writeLine(&b, "ATTENDEE:mailto:"+escapeText(g))
		}
		if ev.Notes != "" {
			writeLine(&b, "DESCRIPTION:"+escapeText(ev.Notes))
		}
		if rule := icsRule(ev); rule != "" {
			writeLine(&b, "RRULE:"+rule)
		}
		for _, ex := range ev.ExDates {
			if ev.AllDay {
				writeLine(&b, "EXDATE:"+icsTime(ex))
			} else {
				writeLine(&b, "EXDATE:"+icsUTC(ex))
			}
		}
		if ev.SeriesID != "" {
			writeLine(&b, "X-CAL-TUI-SERIES:"+escapeText(ev.SeriesID))
			if !ev.RecurrenceID.IsZero() {
				if ev.AllDay {
					writeLine(&b, "RECURRENCE-ID:"+icsTime(ev.RecurrenceID))
				} else {
					writeLine(&b, "RECURRENCE-ID:"+icsUTC(ev.RecurrenceID))
				}
			}
		}
		for _, r := range ev.Raw {
			// Drop an imported attendee the user removed from the guest list.
			if k, _, val, ok := splitProp(r); ok && k == "ATTENDEE" {
				if addr := attendeeAddress(unescapeText(val)); addr != "" && !guests[strings.ToLower(addr)] {
					continue
				}
			}
			writeLine(&b, r)
		}
		writeLine(&b, "END:VEVENT")
	}
	// Events cal-tui cannot model are written back untouched, so a save does
	// not destroy them.
	for _, block := range db.Foreign {
		for _, line := range strings.Split(strings.TrimRight(block, "\r\n"), "\n") {
			writeLine(&b, strings.TrimSuffix(line, "\r"))
		}
	}
	writeLine(&b, "END:VCALENDAR")
	return b.String()
}

func icsRule(ev model.Event) string {
	var freq string
	switch ev.Recurrence {
	case model.Daily:
		freq = "FREQ=DAILY"
	case model.Weekly:
		freq = "FREQ=WEEKLY"
	case model.Monthly:
		freq = "FREQ=MONTHLY"
	case model.Yearly:
		freq = "FREQ=YEARLY"
	case model.Weekdays:
		freq = "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR"
	default:
		return ""
	}
	if ev.RecurInterval > 1 {
		freq += ";INTERVAL=" + strconv.Itoa(ev.RecurInterval)
	}
	if ev.Recurrence == model.Monthly && ev.RecurMonthDay != 0 {
		freq += ";BYMONTHDAY=" + strconv.Itoa(ev.RecurMonthDay)
	}
	if ev.RecurCount > 0 {
		freq += ";COUNT=" + strconv.Itoa(ev.RecurCount)
	} else if !ev.RecUntil.IsZero() {
		// DTSTART is UTC (or DATE), so UNTIL must be UTC too.
		if ev.AllDay {
			freq += ";UNTIL=" + icsTime(ev.RecUntil)
		} else {
			freq += ";UNTIL=" + icsUTC(ev.RecUntil)
		}
	}
	return freq
}

func parseICS(text string) ([]model.Event, []model.Calendar) {
	events, cals, _, _ := parseICSFull(text)
	return events, cals
}

// parseICSReport also counts malformed or unsupported events that were skipped.
func parseICSReport(text string) ([]model.Event, []model.Calendar, int) {
	events, cals, skipped, _ := parseICSFull(text)
	return events, cals, skipped
}

// parseICSFull returns the parsed events and calendars, the count of skipped
// VEVENTs, and the skipped blocks verbatim so they can be preserved on save.
func parseICSFull(text string) ([]model.Event, []model.Calendar, int, []string) {
	// Unfold continuation lines (leading space or tab).
	var lines []string
	sc := bufio.NewScanner(strings.NewReader(text))
	sc.Buffer(make([]byte, 64*1024), 4<<20) // default cap truncates long lines
	for sc.Scan() {
		line := strings.TrimSuffix(sc.Text(), "\r")
		if len(line) > 0 && (line[0] == ' ' || line[0] == '\t') && len(lines) > 0 {
			lines[len(lines)-1] += line[1:]
			continue
		}
		lines = append(lines, line)
	}
	if err := sc.Err(); err != nil {
		return nil, nil, 0, nil
	}

	var events []model.Event
	var cals []model.Calendar
	var foreign []string
	var cur *model.Event
	var raw []string
	var block []string
	inEvent := false
	unsupported := false
	cancelled := false
	skipped := 0

	for _, line := range lines {
		switch {
		case line == "BEGIN:VEVENT":
			cur = &model.Event{}
			raw = nil
			block = []string{"BEGIN:VEVENT"}
			inEvent = true
			unsupported = false
			cancelled = false
			continue
		case line == "END:VEVENT":
			if cur != nil {
				if cur.Start.IsZero() || unsupported || cancelled {
					skipped++
					if !cancelled {
						foreign = append(foreign, strings.Join(append(block, "END:VEVENT"), "\r\n"))
					}
					cur = nil
					inEvent = false
					continue
				}
				// External clients share the parent's UID on overrides. Keep
				// the series link but give the override its own id.
				if !cur.RecurrenceID.IsZero() && cur.SeriesID == "" {
					cur.SeriesID = cur.ID
					cur.ID = ID()
				}
				if cur.End.IsZero() || !cur.End.After(cur.Start) {
					if cur.AllDay {
						cur.End = cur.Start.AddDate(0, 0, 1)
					} else {
						cur.End = cur.Start.Add(45 * time.Minute)
					}
				}
				cur.Raw = raw
				events = append(events, *cur)
			}
			cur = nil
			inEvent = false
			continue
		}
		if inEvent {
			block = append(block, line)
		}
		key, params, val, ok := splitProp(line)
		if !ok {
			continue
		}
		if inEvent && cur != nil {
			switch key {
			case "UID":
				cur.ID = stripControl(unescapeText(val))
			case "SUMMARY":
				cur.Title = stripControl(unescapeText(val))
			case "LOCATION":
				cur.Location = stripControl(unescapeText(val))
			case "DESCRIPTION":
				if v := stripControl(unescapeText(val)); v != "" {
					if looksLikeGuestList(v) {
						// Older cal-tui files stored guests in DESCRIPTION.
						cur.Guests = strings.Split(v, ",")
					} else {
						cur.Notes = v
					}
				}
			case "ATTENDEE":
				// Keep the original line so CN/PARTSTAT survive a rewrite;
				// renderICS filters it against the live guest list.
				raw = append(raw, line)
				if v := attendeeAddress(unescapeText(val)); v != "" {
					cur.Guests = append(cur.Guests, stripControl(v))
				}
			case "DTSTART":
				if t, ok := parseICSDate(val, params["TZID"]); ok {
					cur.Start = t
					cur.TZID = knownZone(params["TZID"])
					if isDateValue(val, params) {
						cur.AllDay = true
					}
				}
			case "DTEND":
				if t, ok := parseICSDate(val, params["TZID"]); ok {
					cur.End = t
					if isDateValue(val, params) {
						cur.AllDay = true
					}
				}
			case "EXDATE":
				for _, part := range strings.Split(val, ",") {
					if t, ok := parseICSDate(part, params["TZID"]); ok {
						cur.ExDates = append(cur.ExDates, t)
					}
				}
			case "RECURRENCE-ID":
				if t, ok := parseICSDate(val, params["TZID"]); ok {
					cur.RecurrenceID = t
				}
			case "RRULE":
				var bad bool
				cur.Recurrence, cur.RecUntil, cur.RecurInterval, cur.RecurCount, cur.RecurMonthDay, bad = parseRule(val)
				unsupported = unsupported || bad
			case "X-CAL-TUI-CALENDAR":
				cur.Calendar = stripControl(unescapeText(val))
			case "X-CAL-TUI-ALLDAY":
				cur.AllDay = val == "1" || strings.EqualFold(val, "true")
			case "X-CAL-TUI-SERIES":
				cur.SeriesID = stripControl(unescapeText(val))
			case "STATUS":
				cancelled = strings.EqualFold(strings.TrimSpace(val), "CANCELLED")
				if !cancelled {
					raw = append(raw, line)
				}
			default:
				// Keep properties cal-tui does not model so a rewrite of an
				// imported event does not drop them.
				raw = append(raw, line)
			}
			continue
		}
		if key == "X-CAL-TUI-CALENDAR" {
			parts := splitHeader(val)
			if len(parts) >= 3 {
				cals = append(cals, model.Calendar{
					Name:    stripControl(unescapeText(parts[0])),
					Slot:    stripControl(parts[1]),
					Visible: parts[2] == "1" || strings.EqualFold(parts[2], "true"),
				})
			}
		}
	}

	// An override replaces its parent's original instance even when the source
	// calendar omitted the matching EXDATE.
	for i := range events {
		if events[i].SeriesID == "" || events[i].RecurrenceID.IsZero() {
			continue
		}
		for j := range events {
			if events[j].ID == events[i].SeriesID {
				events[j].ExDates = appendExDate(events[j].ExDates, events[i].RecurrenceID)
				break
			}
		}
	}
	return events, cals, skipped, foreign
}

// appendExDate adds start once, keeping the exception list unique.
func appendExDate(list []time.Time, start time.Time) []time.Time {
	for _, ex := range list {
		if ex.Equal(start) {
			return list
		}
	}
	return append(list, start)
}

// isDateValue reports an iCalendar DATE value (all-day) instead of DATE-TIME.
func isDateValue(val string, params map[string]string) bool {
	return strings.EqualFold(params["VALUE"], "DATE") || len(strings.TrimSpace(val)) == 8
}

// attendeeAddress strips a mailto: prefix from an ATTENDEE value.
func attendeeAddress(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 7 && strings.EqualFold(v[:7], "mailto:") {
		v = v[7:]
	}
	return strings.TrimSpace(v)
}

// looksLikeGuestList keeps old cal-tui guest data readable after guests moved
// from DESCRIPTION to ATTENDEE.
func looksLikeGuestList(s string) bool {
	// Old cal-tui wrote a bare comma-separated address list with no spaces;
	// a note containing spaces is prose, not guests.
	if strings.ContainsAny(s, " \t\r\n") {
		return false
	}
	parts := strings.Split(s, ",")
	if len(parts) == 0 {
		return false
	}
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" || !strings.Contains(p, "@") || strings.ContainsAny(p, " \n") {
			return false
		}
	}
	return true
}

// splitHeader splits a semicolon-separated header without breaking escaped ';'.
func splitHeader(s string) []string {
	var parts []string
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			b.WriteByte(s[i])
			i++
			b.WriteByte(s[i])
			continue
		}
		if s[i] == ';' {
			parts = append(parts, b.String())
			b.Reset()
			continue
		}
		b.WriteByte(s[i])
	}
	return append(parts, b.String())
}

func splitProp(line string) (string, map[string]string, string, bool) {
	idx := strings.IndexByte(line, ':')
	if idx < 0 {
		return "", nil, "", false
	}
	raw := line[:idx]
	parts := strings.Split(raw, ";")
	params := map[string]string{}
	for _, p := range parts[1:] {
		if k, v, ok := strings.Cut(p, "="); ok {
			params[strings.ToUpper(k)] = strings.Trim(v, `"`)
		}
	}
	return strings.ToUpper(parts[0]), params, line[idx+1:], true
}

// parseRule reads the RRULE fields cal-tui can represent. The final bool is
// true when the rule uses unsupported options, so the event can be skipped
// instead of silently changing its meaning.
func parseRule(val string) (model.Recurrence, time.Time, int, int, int, bool) {
	var rec model.Recurrence
	var until time.Time
	var interval, count, monthDay int
	unsupported := false
	for _, part := range strings.Split(val, ";") {
		part = strings.TrimSpace(part)
		key, value, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		switch strings.ToUpper(key) {
		case "FREQ":
			switch strings.ToUpper(value) {
			case "DAILY":
				rec = model.Daily
			case "WEEKLY":
				rec = model.Weekly
			case "MONTHLY":
				rec = model.Monthly
			case "YEARLY":
				rec = model.Yearly
			default:
				unsupported = true
			}
		case "BYDAY":
			up := strings.ToUpper(value)
			if up == "MO,TU,WE,TH,FR" {
				rec = model.Weekdays
			} else if isSingleWeekday(up) {
				if rec == model.Once {
					rec = model.Weekly
				} else if rec != model.Weekly {
					unsupported = true
				}
			} else {
				unsupported = true
			}
		case "INTERVAL":
			if n, err := strconv.Atoi(value); err == nil && n > 0 {
				interval = n
			} else {
				unsupported = true
			}
		case "COUNT":
			if n, err := strconv.Atoi(value); err == nil && n > 0 {
				count = n
			} else {
				unsupported = true
			}
		case "BYMONTHDAY":
			if n, err := strconv.Atoi(value); err == nil && n != 0 {
				monthDay = n
			} else {
				unsupported = true
			}
		case "UNTIL":
			if t, ok := parseICSDate(value, ""); ok {
				until = t
			} else {
				unsupported = true
			}
		case "WKST":
			// Our simple rules are anchored to the event start; WKST is moot.
		case "BYSETPOS", "BYMONTH", "BYYEARDAY", "BYWEEKNO",
			"BYHOUR", "BYMINUTE", "BYSECOND":
			unsupported = true
		}
	}
	if monthDay != 0 && rec != model.Monthly && rec != model.Once {
		unsupported = true
	}
	if count > 0 {
		until = time.Time{}
	}
	return rec, until, interval, count, monthDay, unsupported
}

func isSingleWeekday(s string) bool {
	switch s {
	case "MO", "TU", "WE", "TH", "FR", "SA", "SU":
		return true
	}
	return false
}

// parseICSDate parses an ICS date/time value. A trailing Z is UTC; a TZID
// parameter names the wall-clock zone. Both are converted to the local clock.
func parseICSDate(s, tzid string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	utc := strings.HasSuffix(s, "Z")
	if utc {
		s = strings.TrimSuffix(s, "Z")
	}
	loc := time.Local
	if !utc && tzid != "" {
		// shortcut: unknown or non-IANA TZIDs (e.g. "Eastern Standard Time")
		// fall back to the local zone silently. Add a TZID alias table when a
		// real import shows shifted times.
		if l, err := time.LoadLocation(tzid); err == nil {
			loc = l
		}
	}
	layouts := []string{"20060102T150405", "20060102T1504", "20060102"}
	for _, layout := range layouts {
		if utc {
			if t, err := time.ParseInLocation(layout, s, time.UTC); err == nil {
				return t.In(time.Local), true
			}
			continue
		}
		if t, err := time.ParseInLocation(layout, s, loc); err == nil {
			return t.In(time.Local), true
		}
	}
	return time.Time{}, false
}

// knownZone reports tzid when the host knows that zone, else "".
func knownZone(tzid string) string {
	if tzid == "" {
		return ""
	}
	if _, err := time.LoadLocation(tzid); err != nil {
		return ""
	}
	return tzid
}

// icsUTC renders a timed instant in UTC, which needs no VTIMEZONE block.
func icsUTC(t time.Time) string {
	return t.UTC().Format("20060102T150405") + "Z"
}

func icsTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	if t.Hour() == 0 && t.Minute() == 0 && t.Second() == 0 {
		return t.Format("20060102")
	}
	return t.Format("20060102T150405")
}

func boolFlag(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

// writeLine writes one content line, folded at 75 octets per RFC 5545.
// Continuation lines start with a space.
func writeLine(b *strings.Builder, s string) {
	for len(s) > 75 {
		cut := 75
		for cut > 0 && !utf8.RuneStart(s[cut]) {
			cut--
		}
		b.WriteString(s[:cut])
		b.WriteString("\r\n ")
		s = s[cut:]
	}
	b.WriteString(s)
	b.WriteString("\r\n")
}

// stripControl removes terminal control bytes (C0, DEL, C1) from imported
// text so a malicious .ics cannot inject ANSI escapes into the UI.
func stripControl(s string) string {
	if !strings.ContainsFunc(s, func(r rune) bool { return r < 0x20 && r != '\n' && r != '\t' || r == 0x7f || (r >= 0x80 && r <= 0x9f) }) {
		return s
	}
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return ' '
		}
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
			return -1
		}
		return r
	}, s)
}

func escapeText(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, ";", "\\;")
	s = strings.ReplaceAll(s, ",", "\\,")
	s = strings.ReplaceAll(s, "\n", "\\n")
	return s
}

func unescapeText(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			switch s[i] {
			case 'n', 'N':
				b.WriteByte('\n')
			case ',', ';', '\\':
				b.WriteByte(s[i])
			default:
				b.WriteByte('\\')
				b.WriteByte(s[i])
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
