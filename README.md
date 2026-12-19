# cal-tui

A calendar that lives in your terminal. Fast to open, keyboard-first, and it
keeps your events in a plain `.ics` file you own.

![cal-tui demo: week, month, agenda views, natural-language quick add, help](docs/demo.gif)

Works great as a lightweight replacement for Google Calendar or Notion Calendar
on Linux: week/month/agenda views, natural-language event entry, recurring
events, all-day events, reminders, `.ics` import/export, and shell commands for
when you do not want to open the app.

---

## Install

You need Go (the project builds with Go 1.27) and `make`.

```bash
git clone https://github.com/performativechud/cal-tui.git
cd cal-tui
make install
```

This builds `cal-tui` and copies it to `~/.local/bin`, which is on the `PATH` of
most Linux systems. Then start it:

```bash
cal-tui
```

If your shell says `command not found`, add the folder to your `PATH`:

```bash
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc   # or ~/.zshrc
```

Remove it later with `make uninstall`.

<details>
<summary>Build without installing</summary>

```bash
go build -o cal-tui .
./cal-tui
```
</details>

### First run

The first time you start `cal-tui` it asks a few questions:

1. Which calendars you want (Personal, Work, Family, …)
2. Default view, week start, and color theme
3. Whether to start empty or with sample events

Everything can be changed later from inside the app.

---

## Add your first event

Press `a` and type what you mean:

```text
lunch with Sam tomorrow 12:30pm @personal
design review fri 2-3pm @work
flight to Lisbon nov 20 all day @travel
standup every weekday 9am @work
conference jun 5 - 7 all day
```

A live preview shows the title, date, time, and calendar before you press
`Enter`. Press `Tab` to open the extra fields (location, guests, repeat) and
`r` to cycle the repeat.

Supported words:

| What | Examples |
|---|---|
| Dates | `today`, `tomorrow`, `tonight`, `mon`, `friday`, `next week`, `nov 20`, `2026-11-20`, `11/20` |
| Date ranges | `jun 5 - 7`, `jun 30 - jul 2` (multi-day all-day events) |
| Times | `9am`, `9:30am`, `14:30`, `noon`, `midnight`, `2-3pm` |
| Durations | `30m`, `1h`, `1.5h` |
| All day | `all day` |
| Repeats | `every day`, `every weekday`, `every week`, `every month`, `every year`, `every monday`, `every 2 weeks` |
| Series end | `until dec 1`, `for 5 times` |
| Calendar | `@work`, `@personal` (case-insensitive) |

---

## All-day events

Yes — all-day events are fully supported.

Create one in any of these ways:

- **Type it:** `holiday all day`, `trip jun 5 - 7 all day`
- **Drag in the month view:** drag across several day cells, then type a title
- **Double-click the all-day row** in the week view, then type a title
- **Import:** an `.ics` file with all-day events imports as all-day

All-day events appear in the all-day row of the week view. In the month view
each covered day shows a chip for the event. Multi-day events stay one event;
they are not duplicated per day.

From the shell:

```bash
cal-tui add "public holiday all day @personal"
cal-tui add "conference jan 5 - 7 all day @work"
```

---

## Recurring events

Make an event repeat by saying so:

```text
gym every day 6pm
standup every weekday 9am
rent every month 5pm
sync every monday 11am
review every year 9am
payroll every 2 weeks until dec 1
standup every weekday 9am for 5 times
```

Add a series end in the same line: `until <date>` stops after that day,
`for <n> times` caps the number of occurrences. A bare `until` date without a
year picks the nearest one, so `until dec 1` written on Dec 15 ends the series
this year instead of skipping ahead.

Or press `Tab` while adding, then press `r` to cycle:

```text
once → every day → every week → every weekday → every month → every year → once
```

Recurring events show a `↻` marker. Open one and:

- Press `e` to edit, then choose **this event** (one instance) or **whole series**
- Press `d` to delete, with the same choice
- Edited single instances become exceptions; the rest of the series is untouched

---

## Views and keys

| Key | Action |
|---|---|
| `1` `2` `3` | Week / Month / Agenda view |
| `[` `]` | Previous / next period |
| `t` | Jump to today |
| `g` | Go to a date (`dec 25`, `next monday`) |
| `pgup` / `pgdn` | Scroll hours in the week view |
| `h j k l` or arrows | Move around |
| `Enter` | Open the selected event |
| `a` | Add an event |
| `e` / `d` | Edit / delete the open event |
| `o` / `a` | In a recurring event: this instance / whole series |
| `c` | Calendar manager |
| `I` | Import / export `.ics` |
| `/` | Search |
| `T` | Change theme |
| `S` | Settings (calendars, week start, default view, reminder lead) |
| `u` | Undo the last change |
| `?` | Help |
| `Esc` | Close a dialog |
| `q` | Quit |

`/` searches event titles, calendars, and locations. Recurring events show
their next occurrence even when the series started years ago. An ended series
still appears, sorted last as `no upcoming occurrence`; pressing `Enter` shows
that message instead of jumping.

### Mouse

- Click a day, a calendar in the sidebar, or an upcoming event
- Double-click an event to open it, or an empty slot to add one there
- Drag in the week grid to select a time range
- Drag in the month grid to select days for an all-day event
- Scroll to move the visible hours in the week view, page months in the month
  view, and step the agenda rows

---

## Shell commands

`cal-tui` also works as a normal command, reading and writing the same data as
the app:

```bash
cal-tui add "coffee with alex tomorrow 10am @work"
cal-tui add "standup every weekday 9am"
cal-tui add "holiday all day"
cal-tui today
cal-tui tomorrow
cal-tui next
cal-tui next 30
cal-tui search alex
cal-tui calendars
cal-tui edit "coffee" "coffee with alex thu 11am @work"
cal-tui delete dentist
cal-tui delete "gym on dec 3"
```

`edit` and `delete` need a query that matches exactly one event, or an event id
printed by `search`. By default they act on the whole recurring series. Add
`on <date>` to `delete` to drop just one occurrence of a series, and pass
`once` (or `never repeat`) to `edit` to turn a series back into a single event.
`next [days]` lists the next 5 events within a window (default 90 days).

Commands that write (`add`, `edit`, `delete`, `restore`) need the interactive
calendar closed. The app holds the data lock while it runs; the command tells
you so if the lock is busy.

`cal-tui help` lists every command and `cal-tui --version` prints the version.

<details>
<summary>Handy aliases</summary>

```bash
alias cale='cal-tui add'
alias caln='cal-tui next'
```
</details>

---

## Reminders

While the app is open, `cal-tui` sends a desktop notification before timed
events (Linux `notify-send`). Set the lead time in `S`: off, 5, 10, 15, or 30
minutes. You can also set `reminder_minutes` in `config.json`; the
`cal-tui remind` timer uses that setting too.

To get reminders while the app is closed, install the timer once:

```bash
cal-tui remind --install
```

This adds a systemd user timer that runs `cal-tui remind` every 5 minutes. Each
event is announced once. Without systemd, the command prints an equivalent cron
line. Remove it with `cal-tui remind --uninstall`.

---

## Backups

`cal-tui` keeps one snapshot per day you change something (the newest 7) in
`~/.local/share/cal-tui/backups/`.

```bash
cal-tui backups                  # list snapshots, newest first
cal-tui restore                  # restore the latest daily snapshot
cal-tui restore calendar-2026-12-01.ics
cal-tui restore pre-restore-20261201-120000.ics
```

`cal-tui backups` lists daily snapshots and `pre-restore-*` copies. `restore`
with no name picks the newest daily snapshot, falling back to a pre-restore copy
if none exist. Restoring saves the current calendar first as
`pre-restore-<timestamp>.ics`, so the restore itself can be undone by restoring
that file.

---

## Import and export

Press `I` to open the import/export dialog.

- `Tab` switches between import and export
- `↑` / `↓` picks the target calendar or export filter
- Type a path (supports `~/...`) and press `Enter`

Imported `.ics` files work with Google Calendar, Apple Calendar, Fastmail, and
anything else that speaks iCalendar. Time zones are converted to your local
clock; exports use UTC so other apps read them correctly.

Imported events keep properties cal-tui does not edit, so a round trip through
cal-tui does not drop them. Attendee lines keep their `CN`, `PARTSTAT`, and
other parameters, and a non-cancelled `STATUS` survives. Removing a guest in
the app removes that attendee from the exported file.

---

## Where your data lives

```text
~/.local/share/cal-tui/calendar.ics   events and calendars (plain iCalendar)
~/.local/share/cal-tui/state.json     theme, visible calendars, week start, default view
~/.local/share/cal-tui/backups/       daily snapshots and pre-restore copies
```

If `XDG_DATA_HOME` is set, the files live under that directory instead. Nothing
is sent anywhere; there is no account and no network access.

You can edit `calendar.ics` by hand or copy it between machines. Do it while
`cal-tui` is closed so the app does not overwrite your changes.

---

## Config file

The config file is created automatically the first time `cal-tui` starts, with a
starter palette you can edit. `cal-tui config` creates it if missing. A valid
existing file is left untouched; a broken one is renamed to `config.json.bak`
and a fresh starter is written. The file lives at:

```text
~/.config/cal-tui/config.json        (or $XDG_CONFIG_HOME/cal-tui/config.json)
```

Everything in it is optional. Restart the app after editing.

```json
{
  "theme": "My Ocean",
  "week_start": 1,
  "default_view": 0,
  "reminder_minutes": 10,
  "palette": { "file": "palette.json", "mode": "dark" },
  "themes": [
    {
      "name": "My Ocean",
      "bg": "#001122", "fg": "#eeeeee", "dim": "#555555", "border": "#223344",
      "accent": "#3399ff", "accent_fg": "#001122", "surface": "#102030",
      "slots": { "blue": "#2244ff", "red": "#ff5566" }
    }
  ]
}
```

- `themes` adds palettes to the `T` theme picker. Pick any `name`.
- `theme` sets the active theme at startup.
- `week_start`: `0` Monday, `1` Sunday.
- `default_view`: `0` week, `1` month, `2` agenda.
- `reminder_minutes`: minutes before an event to notify. `0` disables
  reminders. Default is `10`.
- Slot names: `peach`, `blue`, `green`, `red`, `yellow`, `mauve`, `teal`,
  `pink`. A calendar uses a slot color; event colors come from the palette.

Changes you make in the app (theme, week start, view) are saved to
`state.json`. A value set in `config.json` wins on the next start, so remove a
config key if you want to keep changing that setting inside the app. The
starter file leaves `theme` unset, so theme changes made with `T` persist.

### Theming with matugen

If you use [matugen](https://github.com/InioX/matugen), point `palette` at its
JSON output (the file you also feed to other matugen templates). cal-tui maps
the Material You roles to its own palette and registers it as the `Matugen`
theme. `mode` picks `default`, `dark`, or `light`; omit it to use whichever
matugen generated.

```json
{ "palette": { "file": "~/.config/matugen/colors.json", "mode": "dark" } }
```

Generate the file however you already run matugen, for example:

```bash
matugen image ~/wallpaper.png --json hex > ~/.config/matugen/colors.json
```

`file` resolves relative to the config directory, or use an absolute path or
`~/...`.
Leave `theme` unset to follow the palette automatically. Set `"theme": "Matugen"`
explicitly if you also define other themes. Changing `mode` or the palette file
and restarting re-themes the whole app.




---

## Development

```bash
make test     # go test ./...
make build    # build ./cal-tui
make run      # go run .
```

The code is Go with Bubble Tea and Lipgloss. `SPEC.md` describes the internal
layout. Contributions and issue reports are welcome.

## License

MIT — see [LICENSE](LICENSE).
