# cal-tui

A fast, keyboard-first terminal calendar TUI built with Go, Bubble Tea, and Lipgloss.

## Features

- **Three views:** Week (7-day time grid), Month (overview), and Agenda (upcoming event list)
- **First-run setup wizard:** Interactive 5-step interview to pick your calendars, default view, week start, theme (with live preview), and whether to start clean or with sample events
- **Natural-language quick add:** Type events like `coffee with Alex fri 10am @personal`
- **In-app calendar manager (`c`):** Add, rename, recolor, and delete calendars without editing files by hand
- **Undo (`u`):** In-memory undo stack for event and calendar changes
- **`.ics` Import / Export (`I`):** Import external `.ics` invites into any calendar or export your calendars
- **Mouse support:** Click, double-click, drag-to-select time ranges, and scroll wheel navigation
- **Themes (`T`):** Multiple built-in color themes persisted across sessions

---

## Quick Start

```bash
go run .
```

Or build a binary:

```bash
go build -o cal-tui .
./cal-tui
```

On first launch (when no calendar file exists yet), `cal-tui` opens a step-by-step setup wizard so you only create the calendars and settings you actually want.

---

## Keyboard Shortcuts

| Key | Action |
|---|---|
| `1` `2` `3` | Switch to Week / Month / Agenda view |
| `[` `]` | Previous / next period |
| `t` | Jump to today |
| `h j k l` / Arrows | Move cursor (`j`/`k` step rows in Agenda) |
| `enter` | Open selected event |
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
- **Dates:** weekday names (`mon`, `friday`), `today`, `tomorrow`, `tonight`, `next week`, `nov 20`, `2026-11-20`, `11/20`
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
