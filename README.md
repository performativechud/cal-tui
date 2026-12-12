# cal-tui

A fast, keyboard-first terminal calendar TUI built with Go, Bubble Tea, and Lipgloss.

![cal-tui demo: week, month, agenda views, natural-language quick add, help](docs/demo.gif)

## Features

- **Three views:** Week (7-day time grid), Month (overview), and Agenda (upcoming event list)
- **First-run setup wizard:** Interactive 5-step interview to pick your calendars, default view, week start, theme (with live preview), and whether to start clean or with sample events
- **Natural-language quick add:** Type events like `coffee with Alex fri 10am @personal`
- **In-app calendar manager (`c`):** Add, rename, recolor, and delete calendars without editing files by hand
- **Undo (`u`):** In-memory undo for event add/edit/delete, calendar changes, and `.ics` imports
- **Per-occurrence changes:** Edit or delete one instance of a recurring event without touching the rest ("this event" vs "whole series")
- **`.ics` Import / Export (`I`):** Import external `.ics` invites into any calendar or export your calendars. `TZID` and UTC times are converted to your local clock; exports use UTC so any client reads them correctly without a `VTIMEZONE` block.
- **Desktop reminders:** `notify-send` fires before the next timed event. Set the lead in `S` (off/5/10/15/30 min; default 10).
- **Overlap warning:** Quick add and edits report the first event that clashes
- **Mouse support:** Click, double-click, drag-to-select time ranges, drag month cells for multi-day all-day events, and scroll wheel navigation
- **Themes (`T`):** Multiple built-in color themes persisted across sessions

---

## Install

Install `cal-tui` onto your `PATH` so you can run it from anywhere:

```bash
git clone https://github.com/performativechud/cal-tui.git
cd cal-tui
make install
```

`make install` builds the binary and copies it to `~/.local/bin` (already on the
`PATH` of most Linux systems). Then just type:

```bash
cal-tui
```

If `cal-tui: command not found`, add `~/.local/bin` to your `PATH`:

```bash
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc   # or ~/.zshrc
```

To remove it later: `make uninstall`.

### Build without installing

```bash
go build -o cal-tui .
./cal-tui
```

On first launch (when no calendar file exists yet), `cal-tui` opens a
step-by-step setup wizard so you only create the calendars and settings you
actually want.

---

## Command line (no TUI needed)

`cal-tui` doubles as a set of quick shell commands that read and write the same
data file as the app, so you can add an event without opening the calendar:

```bash
cal-tui add "coffee with alex tomorrow 10am @work"
cal-tui add "flight to lisbon nov 20 all day @personal"
cal-tui today        # today's events
cal-tui tomorrow     # tomorrow's events
cal-tui next         # next 5 upcoming events
cal-tui --version
cal-tui help
```

Handy aliases:

```bash
alias cale='cal-tui add'
alias caln='cal-tui next'
```

### Background reminders

The TUI shows desktop reminders while it is open. To get reminders even when
the app is closed, run `cal-tui remind` on a timer — it fires a `notify-send`
for any event starting inside your reminder lead and exits. Example cron entry
(every 5 minutes):

```cron
*/5 * * * * /home/YOU/.local/bin/cal-tui remind
```

---

## Keyboard Shortcuts

| Key | Action |
|---|---|
| `1` `2` `3` | Switch to Week / Month / Agenda view |
| `[` `]` | Previous / next period |
| `t` | Jump to today |
| `h j k l` / Arrows | Move cursor (`j`/`k` step rows in Agenda) |
| `enter` | Open selected event |
| `e` / `d` | Edit / delete the open event |
| `o` / `a` | Recurring event: this instance / whole series |
| `a` | Quick add event (natural language) |
| `c` | Open Calendar Manager (add, rename, recolor, delete) |
| `I` | Import / Export `.ics` files |
| `u` | Undo last event or calendar change |
| `/` | Search events |
| `T` | Theme picker |
| `S` | Settings (calendar visibility, week start, default view) |
| `?` | Help |
| `esc` | Close modal |
| `q` | Quit |

---

## Mouse Controls

| Action | Effect |
|---|---|
| Click | Select a day, toggle a calendar in the sidebar, or jump to an upcoming event |
| Double-click | Open an event, or create one at that time slot / month cell |
| Drag in week grid | Select a time range, then type a title |
| Drag in month grid | Select several days, then type a title for an all-day event |
| Scroll wheel | Previous / next period (Agenda scrolls 14 days) |

Single click selects; double-click (within 600 ms) opens or creates.

---

## Quick Add Grammar

Press `a` and type naturally:

```text
coffee with Alex fri 10am
design review tomorrow 2-3pm @work
standup weekdays 9:30am 15m
flight to Lisbon nov 20 all day @personal
```

Supported tokens:
- **Calendars:** `@calendar` (e.g. `@work`, `@personal`)
- **Dates:** weekday names (`mon`, `friday`), `today`, `tomorrow`, `tonight`, `next week`, `nov 20`, `2026-11-20`, `11/20`, and ranges (`jun 5 - 7`, `jun 30 - jul 2`) for multi-day all-day events
- **Times & durations:** `9am`, `14:30`, `noon`, ranges (`2-3pm`), durations (`1h`, `30m`), and `all day`
- **Recurrence:** `daily`, `weekly`, `weekdays`, `monthly`

---

## Calendar Manager (`c`)

Manage your calendars directly inside the app:
- `a` — Add a new calendar
- `r` — Rename the selected calendar (updates existing events automatically)
- `Space` / `c` — Cycle the calendar's color
- `d` — Delete the selected calendar

## Import / Export `.ics` (`I`)

- Press `I` to open the Import/Export modal
- `Tab` switches between **Import** and **Export**
- `↑` / `↓` selects the target calendar (for import) or filter (for export)
- Enter a file path (supports `~/...`) and press `Enter`

---

## Data Storage

- `~/.local/share/cal-tui/calendar.ics` — Events and calendars (RFC 5545 subset)
- `~/.local/share/cal-tui/state.json` — Theme, calendar visibility, week start, and default view
