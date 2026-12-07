# cal-tui

Keyboard-driven calendar for the terminal. Go + Bubble Tea + Lipgloss.

```
go run .
```

## Keys

| Key | Action |
|---|---|
| `1` `2` `3` | Week / Month / Agenda view |
| `[` `]` | Previous / next period |
| `t` | Jump to today |
| `h j k l` / arrows | Move cursor (`j k` step rows in agenda) |
| `enter` | Open the selected event |
| `a` | Quick add (natural language) |
| `T` | Theme picker |
| `S` | Settings |
| `/` | Search |
| `?` | Help |
| `esc` | Close modal |
| `q` | Quit |

## Mouse

| Action | Effect |
|---|---|
| Click | Select a day, toggle a calendar, jump to an upcoming event |
| Double-click | Open an event, or add one at that slot / month cell |
| Drag in the week grid | Select a time range, then type a title |
| Wheel | Previous / next period (agenda scrolls 14 days) |

Single click selects, double click (within 600 ms) opens or creates.

## Settings

`S` toggles calendars and sets **Start week on** (Monday/Sunday) and
**Default view**. Both persist in `state.json`.

## Quick add grammar

```
coffee with Alex fri 10am
design review tomorrow 2-3pm @work
standup weekdays 9:30am 15m
flight to Lisbon nov 20 all day @personal
```

Understands `@calendar`, weekday names, `today/tomorrow/tonight/next week`,
`nov 20`, `2026-11-20`, `11/20`, `9am`, `14:30`, `noon`, ranges, `1h`/`30m`
durations and `all day`.

## Data

`~/.local/share/cal-tui/calendar.ics` (RFC 5545 subset) plus `state.json`
for theme and calendar visibility. Created with demo events on first run.
