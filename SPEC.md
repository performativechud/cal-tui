# cal-tui — build contract

Goal: keyboard-driven TUI calendar. Bubble Tea v1.3.11 + Lipgloss v1.1.1 + Bubbles.
Module path: `cal-tui`. Go 1.27.

Rules for every implementer:

- Implement **only** the files you own. Do not touch `go.mod`, `SPEC.md`, or other packages.
- Match the signatures in this file exactly. Other packages are written in parallel against them.
- Render with `lipgloss` v1 API (`lipgloss.NewStyle().Foreground(lipgloss.Color(hex))`).
- Do not add dependencies.
- Keep all UI ASCII/Unicode box characters width-safe: no ANSI bleeding; pad every line of a block to the same width.
- Time is local. Day boundaries at 00:00 local.
- `gofmt -w` your files.

## Package map / ownership

| Files | Owner |
|---|---|
| `internal/model/types.go`, `internal/theme/types.go` | integrator (already written) |
| `internal/model/recurrence.go` | 1 |
| `internal/nlp/parser.go` | 1 |
| `internal/store/store.go` | 1 |
| `internal/layout/columns.go` | 2 |
| `internal/view/{week,month,agenda,sidebar,status}.go` | 2 |
| `internal/theme/themes.go` | 3 |
| `internal/ui/{quickadd,themepicker,search,settings,help}.go` | 3 |
| `internal/ui/{app.go,frame.go}`, `main.go` | integrator |
| `internal/{nlp,layout,model}/*_test.go` | 4 |

## Already-fixed types

`internal/model/types.go` — `Calendar{Name,Slot,Visible}`, `Recurrence` string enum
(`Once=""`, `Daily`, `Weekly`, `Monthly`, `Yearly`, `Weekdays`), `Event{ID,Title,Calendar,Start,End,AllDay,Location,Guests,Recurrence,RecUntil}`,
`Occurrence{Event,Start,End,AllDay}`, `Settings{Theme}`, `DB{Calendars,Events,Settings,VisibleCalendars()}`.

`internal/theme/types.go` — `Theme{Name,Dark,Bg,Fg,Dim,Border,Accent,AccentFg,Surface,Slots}`,
`Color(slot)`, `Palette()`, `SlotOrder`, `All []Theme`, `ByName(name)`, `Fallback()`, `Index(name)`.

## Subagent 1 — data, recurrence, NLP, store

### `internal/model/recurrence.go`
```go
// Occurrence expansion for [from, to). Only visible calendars are expanded.
func (d *DB) Occurrences(from, to time.Time) []Occurrence
// Expand one event into [from, to). Respects RecUntil (inclusive day) and AllDay.
func ExpandEvent(ev Event, from, to time.Time) []Occurrence
// Human label: "every weekday", "every week", "" for once.
func RecurrenceLabel(r Recurrence) string
```
Rules: `Weekly` repeats same weekday, `Monthly` same day-of-month (skip months without it),
`Yearly` same month/day, `Weekdays` Mon–Fri. Occurrence keeps event duration; AllDay events
span the whole day. Sort ascending. Never emit occurrences outside `[from,to)`, except an
occurrence starting inside the range keeps its real End even if past `to`.

### `internal/nlp/parser.go`
```go
type Result struct {
    Title    string
    Calendar string    // "" = no @tag
    Start    time.Time
    End      time.Time
    AllDay   bool
    Recurrence model.Recurrence // Once when no repeat words
    Matched  []string  // human-facing tokens that were consumed
    Valid    bool      // title non-empty
}
// Parse turns free text into an event draft. now is the reference clock.
func Parse(input string, now time.Time, calendars []string) Result
// Preview is the one-line live preview under the input, e.g.
// `"coffee with Alex" · Fri Nov 20 · 10am · Personal`
func Preview(input string, now time.Time, calendars []string) string
```
Required grammar:
- `@name` ⇒ calendar, case-insensitive match against `calendars`, token removed from title.
- Relative: `today`, `tomorrow`, `yesterday`, `tonight` (20:00), `next week`; weekday names
  (full + 3-letter, optional `next `) resolve to the next such day, today counts if time not passed.
- Explicit date: `nov 20`, `20 nov`, `2026-11-20`, `11/20`.
- Times: `9am`, `9:30am`, `10 pm`, `14:30`, `noon`, `midnight`; ranges `9-10am`, `9am-10:30am`.
- Duration words: `30m`, `1h`, `1.5h` after a start ⇒ end.
- `all day` ⇒ AllDay, one-day span.
- `every day|weekday|week|month|year` and `every <weekday>` ⇒ Recurrence
  (Daily, Weekdays, Weekly, Monthly, Yearly); weekday series start on a weekday.
- Default when only a date: 09:00–09:45. Default when nothing: next hour, 45 min.
- Title = input minus consumed tokens, whitespace-collapsed; capitalize nothing, strip trailing `·`/`-`.
- `Valid == false` when title is empty.

### `internal/store/store.go`
```go
func Path() string                      // $XDG_DATA_HOME or ~/.local/share, file cal-tui/calendar.ics
func Load() (*model.DB, error)          // missing file => empty DB (first-run setup wizard)
func Save(db *model.DB) error           // atomic write (tmp + rename); keeps one daily backup
func Backups() ([]string, error)        // daily snapshots, newest first
func RestoreBackup(name string) error   // "latest" or a snapshot name; saves pre-restore copy
func Seed(now time.Time) *model.DB      // calendars Personal/Work/Family/Holidays + ~12 demo events
func ID() string                        // random short id, e.g. "ev_" + 8 hex
```
Persistence: one `.ics` file (RFC 5545 subset: VEVENT, DTSTART/DTEND with local time `TZID`-free
`20261117T093000`, SUMMARY, LOCATION, UID, RRULE `FREQ=DAILY|WEEKLY|MONTHLY|YEARLY`,
`FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR` for weekdays, UNTIL, X-CAL-TUI-CALENDAR, X-CAL-TUI-ALLDAY,
DESCRIPTION holding guest list comma-separated). Escape `,;\n`. Parse tolerantly.
Visible-calendar flags + selected theme go in a sibling `state.json` (`Settings`).
Seed must include all-day, overlapping (two events same slot), recurring and multi-calendar events
relative to `now` so every view looks alive. Slots: Personal=peach, Work=blue, Family=green, Holidays=red.

## Subagent 2 — sidebar + three views

All in package `view`, importing `cal-tui/internal/{model,theme,layout}`.
Rendering functions return a multi-line string exactly `Width`×`Height` cells with backgrounds
applied (`lipgloss.NewStyle().Background(lipgloss.Color(t.Bg))`), so callers can join blocks.
Never exceed the box; truncate titles with `…`.

```go
type Options struct {
    Now      time.Time        // real clock
    Cursor   time.Time        // selected day
    From     time.Time        // period start (week Sunday/Monday or month grid start)
    Width    int
    Height   int
    Events   []model.Occurrence // occurrences intersecting the displayed range, pre-sorted
    Cals     []model.Calendar
    Theme    theme.Theme
    Hint     string           // transient hint text for status bar (may be "")
}

func Sidebar(o Options, width int, upcoming []model.Occurrence) string
func Week(o Options) string
func Month(o Options) string
func Agenda(o Options) string
func StatusBar(t theme.Theme, width int, left, right string) string
func PeriodLabel(kind int, o Options) string // 0 week, 1 month, 2 agenda
```
`StatusBar` renders one line: left text left-aligned, right text right-aligned, mid dots between,
truncating left first.

`internal/layout/columns.go` (package `layout`):
```go
type Block struct {
    Occ       model.Occurrence
    Col, Cols int // 0-based column, total columns in the cluster
    Lane      int // vertical lane for equal-time stacking (unused ok, keep 0)
}
// Columns assigns side-by-side slots for timed (non-all-day) occurrences on one day.
// Overlap = start < other.End && end > other.Start. Touching events do NOT overlap.
// Output preserves input order; every block gets Col/Cols.
func Columns(occs []model.Occurrence) []Block
```

### Sidebar (left pane, fixed width supplied by app)
- `Calendars` header.
- Mini month: `November 2026` header, `Mo Tu We Th Fr Sa Su`, weeks, selected day in solid
  accent box (Accent bg / AccentFg fg), today marked with the accent dot or underline when not
  selected, dim other-month days.
- Calendars list: `● Personal` with slot color, hidden ones dim with `○`, counts optional.
- `Upcoming`: next ≤5 occurrences: `● Standup` + right-aligned `9:30am`, then dim `Mon`.
- Separator lines use `Border` color.

### Week
- Header line: `Week 47 · Nov 16 - 22, 2026` left; right hint `1 week  2 month  3 agenda`.
- Day header row: gutter blank then 7 columns: `Mon` on top, `16` below, today column gets
  accent background on the number cell (or full header), cursor day gets a subtle surface bg.
- `all day` label in the gutter, a 1–2 line band under the day header with event pills
  (`● Title`, colored dot, truncated), overflow trims.
- Hour grid 8:00–18:00 (11 rows min, +1 row each 1h if space allows; always include 18:00 bottom edge).
  Left gutter shows `8am` … `6pm` in Dim.
- Event blocks: positioned by minutes, height proportional (`max(1, minutes/60 * rowsPerHour)`),
  title + time if height ≥ 2, truncated; background = slot color at low emphasis
  (use the slot hex as bg with `Fg`… keep readable: bg slot, fg `Theme.Bg` for dark themes).
- Overlaps: side-by-side using `layout.Columns`, each column `colWidth/Cols`.
- Current-time indicator: a `─` line with a dot across today's column when visible and not all-day.
- Horizontal grid lines dim, vertical day separators border-colored.
- Empty cells still filled with Bg.

### Month
- Header: `November 2026` + right hints `a add  enter open  [ prev  ] next  t today`.
- Weekday row `Mon`…`Sun`.
- 6 rows × 7 cols grid, each cell: day number top-left (today on accent square), up to 2–3 event
  pills (`● Title`, 1 line), then `+N more` in Dim if more. Cursor day cell framed/ringed.
- Sized to Width/Height; cells share leftover space evenly.

### Agenda
- Header: `Agenda · Nov 17 - Nov 30, 2026` + right hints `a add  enter open  / search`.
- Section per day with events: title line `Today · Tuesday, November 17` (Today/Tomorrow names),
  then rows: `9:30am - 9:45am` in a fixed 17-cell column, `●`, title, `↻` if recurring,
  `· Location` dim. All-day rows show `all day`.
- Scrolling is handled by the app: render from the first section fitting in height.

## Subagent 3 — themes + modals

### `internal/theme/themes.go`
Define `All` in this exact order, with names exactly:
`Match Omarchy (Retro Stripes)`, `Catppuccin Mocha`, `Catppuccin Macchiato`, `Catppuccin Frappé`,
`Catppuccin Latte`, `Tokyo Night`, `Tokyo Night Storm`, `Tokyo Night Day`, `Rosé Pine`,
`Rosé Pine Moon`, `Rosé Pine Dawn`, `Gruvbox Dark`, `Gruvbox Light`, `Nord`, `Dracula`,
`One Dark`, `Solarized Dark`, `Solarized Light`.
Real palettes (use upstream hex values), every theme fills all `SlotOrder` slots. Dark/Light flag.
`Match Omarchy` = ANSI-flavoured warm retro: bg `#1c1714`, accent `#d7875f`. `All[0]` must be
`Match Omarchy (Retro Stripes)` and `Fallback()` returns it.

### Modals — package `ui`
Every modal is a value with `Update(tea.Msg) (T, tea.Cmd)` and `View(t theme.Theme, w, h int) string`.
`View` returns the modal *body only* (no frame): the app wraps it in `Frame`. All bodies are
`w` wide and ≤`h` tall; use `Frame`'s inner width (`w-4`).

```go
type QuickAdd struct {
    Input   textinput.Model
    Parsed  nlp.Result
    Preview string
    Cals    []string
    Now     time.Time
    Expanded bool // tab pressed => show "more details" fields (guests, location, calendar, recurrence)
    Recurrence model.Recurrence // r key cycles Once/Daily/Weekly/Weekdays/Monthly/Yearly
    RecurrenceSet bool          // true once r was pressed; wins over parsed text
}
func NewQuickAdd(now time.Time, cals []model.Calendar) QuickAdd
func (q QuickAdd) Update(msg tea.Msg) (QuickAdd, tea.Cmd)
func (q QuickAdd) View(t theme.Theme, w, h int) string
func (q QuickAdd) Draft() nlp.Result   // live re-parse of current input
```
Body: text input line prefixed `› `, live preview line (accent-colored, dim separators), helper
`@name picks the calendar · tab opens the full form (guests, calendar...)`. Expanded mode adds
location/guests/recurrence lines (static labels, values from parsed draft; editing not required —
fields are display-only placeholders showing what will be saved).

```go
type ThemePicker struct { Sel int; Original string }
func NewThemePicker(current string) ThemePicker
func (t ThemePicker) Update(msg tea.Msg) (ThemePicker, tea.Cmd) // up/down/j/k, PgUp/PgDn, home/end
func (t ThemePicker) View(th theme.Theme, w, h int) string
func (t ThemePicker) ThemeName() string
```
Body: two columns. Left: scrollable list of all theme names, selected row accent bg, mark current
`●`. Right: swatch grid — 6×3 grid of colored cells labelled with slot names, then a preview strip
(top bar / event pill / status bar) rendered with the *hovered* theme's colors. App applies the
hovered theme live.

```go
type Search struct { Input textinput.Model; Results []model.Event; Sel int; Query string }
func NewSearch(db *model.DB, now time.Time) Search
func (s Search) Update(msg tea.Msg) (Search, tea.Cmd)  // typing filters titles/calendar/location, up/down
func (s Search) View(t theme.Theme, w, h int) string
func (s Search) Selected() (model.Event, bool)
```
Body: `› query`, then result rows `● Title  ·  Mon Nov 16, 9:30am` with selected row accent.

```go
type Settings struct { Row int; Items []string; Values []string }
func NewSettings(db *model.DB, themeName string) Settings
func (s Settings) Update(msg tea.Msg) (Settings, tea.Cmd) // up/down, space toggles visible cal / default view
func (s Settings) View(t theme.Theme, w, h int) string
```
Rows: visible-calendar toggles for each calendar (`● Work  on`), `Start week on`, `Show hidden`,
`Default view`. Changes are presentation-level; app reads toggles from `Values` as `on`/`off`.

```go
type Help struct { Off int }
func NewHelp() Help
func (h Help) Update(msg tea.Msg) (Help, tea.Cmd) // scroll
func (h Help) View(t theme.Theme, w, h int) string
```
Key table grouped Navigation / Views / Events / App, in `k`-`desc` rows, dim keys.

## Integrator (me)

`internal/ui/frame.go` (modal frame), `internal/ui/app.go` (root model, key routing, layout join),
`main.go`. Shared `Frame(t, title, hints, body, width, height)`.
Keys: `1 2 3` views, `[ ]` period, `t` today, `a` add, `T` themes, `S` settings, `/` search,
`?` help, `h j k l`/arrows move cursor, `q`/`ctrl+c` quit, `esc` close modal, `enter` open event.
