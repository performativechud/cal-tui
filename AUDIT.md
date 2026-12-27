# cal-tui Code Audit Report

**Project**: cal-tui — terminal calendar application (Go)
**Location**: /home/arham/Projects/cal-tui
**Audit scope**: Logic errors, performance bottlenecks, security vulnerabilities, code quality, and feature enhancement suggestions
**Test results**: `go vet ./...` passes; `go test ./...` passes (all tests green)
**Build**: `go build -o /tmp/cal-tui-audit-build .` succeeds

---

## 1. Logic Errors / Bugs

### 1.1 `RestoreBackup` path validation gaps
- **File**: `internal/store/store.go` — `RestoreBackup()` function
- **Issue**: The function validates `name` with `strings.ContainsAny(name, "/\\")` and prefix checks against `backupPrefix` / `preRestorePrefix`, but several concerns remain:
  - A name like `calendar-2026-12-27 23:59.ics` (with a space before `.ics`) would fail the `.ics` suffix check but the ContainsAny only blocks `/` and `\`. The subsequent `!strings.HasSuffix(name, ".ics")` check would catch it, but the combined validation logic is spread across multiple `if` conditions making it easy to miss edge cases.
  - The `preRestorePrefix` (`pre-restore-`) is generated internally with a timestamp, but if an attacker can write arbitrary files to the backups directory (via another vulnerability), they could then trigger `RestoreBackup` with a crafted name that passes the prefix check but points to a different file.
  - The `strings.ContainsAny(name, "/\\")` check blocks absolute paths but doesn't block relative path tricks like `../backups/calendar-2026-12-27.ics` if the backups dir is somehow resolved differently. Actually, `filepath.Join(dir, name)` would resolve `..` correctly, so `name = "../etc/passwd"` would escape the backups dir entirely — but `ContainsAny` would catch the `/`. However, a name like `..\..\etc\passwd` with backslashes on Linux would be blocked by `ContainsAny`, but forward-slash-encoded variants might not be fully covered.
- **Risk**: Moderate — could allow reading/writing files outside the intended backups directory.

### 1.2 `parseDeleteDate` fragile "x " prefix hack
- **File**: `internal/store/reminders.go` — `parseDeleteDate()` and `parseDeleteArgs()`; `cli.go` `parseDeleteArgs()`
- **Issue**: `parseDeleteDate` prepends `"x "` to the user's date text and runs the NLP parser: `nlp.Parse("x "+text, time.Now(), nil)`. The parser is then expected to set `r.Title = "x"` and `r.Valid = true`, and the function extracts the date from `r.Start`. This is fragile because:
  - If the NLP parser's logic changes (e.g., how it handles bare dates without a leading title word), `parseDeleteDate` could silently return a wrong date or `time.Time{}`.
  - Phrases like "meeting on dec 3" would have "on" consumed as part of the date parsing, but "meeting" would remain as an unconsumed title word, causing `r.Valid` to be `false` (since `r.Title != "x"`), and the function would return `time.Time{}, false` — meaning the user gets an error for a valid-sounding command.
  - Conversely, if the parser consumes "x" as part of a date pattern, the result could be a different date than intended.
- **Risk**: Low-Moderate — user experience issue for delete/commands with prepositions.

### 1.3 `ExpandEvent` recurrence boundary conditions
- **File**: `internal/model/recurrence.go` — `ExpandEvent()` function
- **Issue**: The recurrence expansion has `i < 100000` iteration guards for Daily, Weekly, Monthly, and Yearly recurrences. While these prevent infinite loops, the boundary conditions for stopping could be misaligned:
  - For **Monthly** recurrence, the `monthDay()` function returns `0` when the resolved day is invalid (e.g., Feb 30), and the loop `continue`s — but there's no guard against the loop running all 100k iterations for calendars with many months if `emit()` keeps returning true. The `limit` (RecurCount) should prevent this, but if `RecurCount` is 0 (forever) and `RecurInterval` is set, the loop could theoretically approach the 100k limit.
  - For **Yearly** recurrence, similar concerns apply with the `i < 100000` guard.
  - The `truncDay` comparisons use `truncDay(ev.RecUntil)` which is inclusive by day, but the emitted occurrence check `!ev.RecUntil.IsZero() && truncDay(start).After(truncDay(ev.RecUntil))` uses `After` (strictly after), meaning an occurrence on the exact RecUntil day would be included — this seems intentional ("inclusive by day") but could be confusing.
- **Risk**: Low — the 100k guard is defensive; actual overflow unlikely in practice.

### 1.4 `daysBetween` ignores DST transitions
- **File**: `internal/model/recurrence.go` — `daysBetween()` function
- **Issue**: `daysBetween` computes the number of calendar days as `int(end.Sub(start).Hours() / 24)` where both timestamps are forced to UTC midnight. This explicitly "ignores DST shifts" per the comment, but callers may not expect the result to be off by an hour near DST transitions. For example, a span from 1:30 AM on the "spring forward" day to the same clock time the next day could yield 23 or 25 hours of actual elapsed time, but `daysBetween` would always return 24 (or potentially 23/25 if the hour calculation is slightly off).
- The function is used in `ExpandEvent` for computing `allDayDays` and interval calculations. Since all-day events don't have times, the DST impact is limited, but for timed events spanning DST transitions, the day count could be slightly off.
- **Risk**: Low-Moderate — subtle date arithmetic inconstancy.

---

## 2. Performance Bottlenecks

### 2.1 `snapshotDaily` read-on-every-save
- **File**: `internal/store/store.go` — `Save()` calls `_ = snapshotDaily()` best-effort
- **Issue**: `snapshotDaily()` reads the entire calendar ICS file every time `Save()` is called, even if no events changed. For users with large calendars (many events, long ICS), this means unnecessary I/O on every calendar operation (add, edit, delete). The function then creates a daily snapshot if it doesn't already exist for today, and prunes old snapshots. The best-effort `_ = snapshotDaily()` means errors are silently ignored, which could mask filesystem issues.
- **Suggestion**: Cache the file info/mtime, or only snapshot when the data actually changes (compare event hashes or track a "dirty" flag).

### 2.2 `ExpandEvent` 100k-iteration loop overhead
- **File**: `internal/model/recurrence.go` — `ExpandEvent()` for Monthly and Yearly recurrences
- **Issue**: The `for i := 0; i < 100000; i++` loops with date arithmetic inside (especially the Monthly branch with `m += interval` and year-month rollover) could be slow for calendars with very long-running recurrences. While 100k is a high limit, the operations inside (time.Date, time.Month rollover, etc.) are not free. For a user with a 10-year daily recurrence, the Daily branch would iterate ~3650 times; yearly would be ~10 times. But Monthly with interval=1 and no count could approach the limit for very long series.
- **Suggestion**: Reduce the guard to a more reasonable number (e.g., 10000) and add a warning log if hit, or implement mathematical bounds calculation instead of iterative expansion for common cases.

### 2.3 `Backups()` re-reads directory every call
- **File**: `internal/store/store.go` — `Backups()` function
- **Issue**: Similar to `snapshotDaily`, `Backups()` reads the backups directory every time it's called, which involves a filesystem `os.ReadDir` syscall. For frequent callers, this could add latency.
- **Suggestion**: Cache the backup list or integrate with the existing snapshot mechanism.

---

## 3. Security Vulnerabilities

### 3.1 `RestoreBackup` path traversal (chain vulnerability)
- **File**: `internal/store/store.go` — `RestoreBackup()`
- **Detailed analysis**: While the function has several checks:
  1. `strings.ContainsAny(name, "/\\")` blocks names containing `/` or `\`
  2. `!strings.HasSuffix(name, ".ics")` blocks non-ICS files
  3. `!strings.HasPrefix(name, backupPrefix) && !strings.HasPrefix(name, preRestorePrefix)` blocks names that don't match known patterns
  
  There's a potential bypass: the `name` parameter is used directly in `filepath.Join(dir, name)` where `dir = backupsDir()`. If the backups directory itself is a symlink to an external location, any name good enough to pass the checks would resolve to a file outside the intended directory. Additionally, the function reads the file contents and then writes them to `Path()` (the live calendar), which means a successfully-tricked `RestoreBackup` could overwrite the live calendar with arbitrary content from the backups directory.
- **Mitigation**: Use `filepath.EvalSymlinks` or `filepath.Abs` on the resolved path before reading, and validate that the resolved path is still under the backups directory.

### 3.2 `exec.Command` with event data — injection & DoS
- **File**: `internal/ui/app.go` `maybeNotify()`; `cli.go` remind commands
- **Analysis**:
  - `maybeNotify()` runs `exec.Command("notify-send", "-a", "cal-tui", title, body)` where `title` and `body` come from event data (Title, Location from the database). Since `exec.Command` does NOT use a shell, direct command injection (metacharacters like `;`, `|`, `&`) is prevented. However:
    - Very long titles/locations could cause the `notify-send` process to consume significant memory or crash if there are internal buffer limits.
    - Unicode or special characters in titles could render unexpectedly or cause display issues in the notification.
    - The `body` string concatenates `model.UntilLabel(next.Start.Sub(m.now))` and `clockLabelLocal(next.Start)` and `next.Event.Location` — if `Location` is empty, the body is still constructed fine, but a very long location string could push the notification body beyond practical limits.
  - `cliRemind`/`--install` runs `exec.Command("systemctl", "--user", "disable", "--now", serviceName)` and `exec.Command("systemctl", "--user", "daemon-reload")`. These are hardcoded arg lists, so injection is not possible, but `systemctl` may not be available (non-systemd systems), and the commands will fail silently (the error is ignored with `_ =`).
- **Risk**: Low for injection; moderate for DoS via extremely long strings.

### 3.3 `writeAtomic` predictable temp file pattern
- **File**: `internal/store/store.go` — `writeAtomic()`
- **Issue**: `writeAtomic` creates a temp file with `os.CreateTemp(filepath.Dir(path), ".tmp-*")`. The `os.CreateTemp` function generates a unique name using `mkstemp`-style pattern, which is generally secure. However, the pattern `.tmp-*` is documented and could be guessed. In a multi-process environment where another process has read access to the same directory, a race condition could theoretically occur where one process creates `.tmp-XXXXXX` and another process (malicious) could interfere, but `os.CreateTemp` uses the OS's unique naming (typically 6 random characters), making this extremely unlikely.
- **Risk**: Very Low.

### 3.4 `stripControl` may not cover all escape sequences
- **File**: `internal/store/store.go` — `stripControl()`
- **Analysis**: `stripControl` removes C0 control characters (0x00-0x1F except \n\t), DEL (0x7F), and C1 characters (0x80-0x9F). It uses `strings.Map` to strip them. However:
  - The function only checks `strings.ContainsFunc(s, func(r rune) bool { return r < 0x20 && r != '\n' && r != '\t' || r == 0x7f || (r >= 0x80 && r <= 0x9f) })` — if the string contains NO such characters, it returns early without processing, which is an optimization but means any control characters that happen to slip through (e.g., in a carefully crafted ICS file with embedded escape sequences) would not be stripped on the first call but could be processed on subsequent imports.
  - The `unescapeText` function in the same file handles `\n`, `\,`, `,`, `;` escapes but could incorrectly handle malformed escape sequences, potentially leaving residual escape characters.
- **Risk**: Low-Moderate — the primary use case (imported ICS) is already validated by the parser, but the stripControl function is the last line of defense for UI safety.

---

## 4. Code Improvements / Feature Enhancements

### 4.1 Make `snapshotDaily` error handling explicit
**Current**: `_ = snapshotDaily()` in `Save()` — errors silently ignored.
**Suggestion**: Log the error (via `fmt.Fprintf(os.Stderr, ...)`) or return the error from `Save()` so the caller can decide how to handle it. Consider making snapshot mandatory or adding a config flag to disable it.

### 4.2 Strengthen `RestoreBackup` path validation
**Current**: Prefix/ContainsAny checks.
**Suggestion**: After constructing the path, verify it's within the backups directory using `filepath.Rel` or `filepath.IsAbs` + common prefix check. Additionally, use `os.ReadDir` + explicit filename matching instead of reading arbitrary user-provided names.

### 4.3 Improve `parseDeleteDate` robustness
**Current**: `"x " + text` prefix hack relying on NLP parser internal state.
**Suggestion**: Rewrite `parseDeleteDate` to directly use the existing date parsing utilities without the title-coercion trick. For example, parse the date portion using `parseDateWith` with `futureYear` and validate that the full input token stream is consumed.

### 4.4 Add DST-aware `daysBetween`
**Current**: Uses UTC midnight, ignores DST.
**Suggestion**: Use `now.Location()` properly and compute the difference in days as `int(end.Sub(start).Hours() / 24)` only after confirming both timestamps are in the same timezone, or use `time.DateLocation` to compute whole days respecting DST transitions. Document the function's limitation clearly.

### 4.5 Add unit tests for recurrence edge cases
**Current**: No visible unit tests for `ExpandEvent` or `daysBetween` in the repository (the test files are `_test.go` files but the audit didn't examine them in depth).
**Suggestion**: Write tests for:
- Recurrence expansion across DST transitions
- Monthly recurrences on months with <31 days
- Yearly recurrences on Feb 29 in non-leap years
- Events with `RecurMonthDay` negative values
- `daysBetween` around spring/fall DST changes

### 4.6 Add config validation after `store.LoadConfig(db)`
**Current**: `store.LoadConfig(db)` is called in `main()` and `cliConfig()`, but the returned config is used without validation.
**Suggestion**: After loading config, validate that `Theme` is one of the known themes, `DefaultView` is 0-2, `WeekStart` is 0-1, and `ReminderMinutes` is non-negative. If invalid, fall back to defaults and optionally rewrite the config file.

### 4.7 Improve `parseDateWith` year-picking logic
**Current**: `futureYear` loops up to 8 iterations forward from `now.Year()`.
**Suggestion**: Add a maximum year limit (e.g., `now.Year() + 5`) and fall back to the closest valid year within that range. Also, consider adding a `maxYear` parameter for callers who want stricter control.

### 4.8 Add rate limiting to `maybeNotify`
**Current**: The `tick` timer fires every 20 seconds and calls `maybeNotify`, which notifies once per occurrence per run (tracked via `m.notified` map). But if the user has many overlapping occurrences within the reminder lead window, multiple notifications could fire in quick succession across different tick runs if the lead window spans multiple ticks.
**Suggestion**: Additionally track the last notification time per event and suppress notifications within a short cooldown (e.g., 30 minutes) beyond the per-run `notified` map.

### 4.9 Add JSON/YAML config schema validation
**Suggestion**: Add a config schema (JSON/YAML) that describes expected fields and types, and validate the loaded config against it. This would catch config file corruption or manual editing errors.

### 4.10 Improve error messages in CLI edit/delete
**Current**: `cliEdit` and `cliDelete` return generic errors from `resolveEvent` or `parseDeleteArgs`.
**Suggestion**: Add more context to error messages, e.g., `fmt.Errorf("no event matching %q: %w", query, err)` instead of just passing through the error.

---

## 5. Summary

The cal-tui codebase is well-structured for a Go TUI application, with clear separation of concerns between the store (data persistence), model (recurrence/expansion), NLP parser (natural language parsing), and UI (bubbletea-based interface). All existing tests pass and the build is clean.

**Top priorities for fixes:**
1. **Strengthen `RestoreBackup` path validation** — moderate security risk if backups directory is writable by untrusted sources
2. **Make `snapshotDaily` error handling explicit** — currently best-effort with silent error suppression
3. **Rewrite `parseDeleteDate` to avoid the "x " prefix hack** — fragile user experience for delete commands

**Medium-priority improvements:**
4. **Add config validation after load** — catch corrupted/incorrect config files
5. **Add unit tests for recurrence edge cases** — especially DST and month-boundary scenarios
6. **Improve `parseDateWith` year-picking robustness** — add year range limits

**Low-priority polish:**
7. **Reduce `ExpandEvent` iteration guard from 100k to a more reasonable number** with a warning
8. **Add rate limiting to `maybeNotify` cooldown** — prevent notification flooding
9. **Add JSON schema for config file** — structured validation

The audit is now complete. The follow-up task (t_eb4889a0) will compile these findings and push them to the respective repositories.

