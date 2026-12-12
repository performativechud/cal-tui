package store

import (
	"os"
	"path/filepath"
	"strings"
)

// reminderSeenPath is shared by the TUI and `cal-tui remind` so an occurrence
// is announced only once across restarts and processes.
func reminderSeenPath() string {
	return filepath.Join(filepath.Dir(Path()), "reminded")
}

// ReminderSeen reports whether key was already announced.
func ReminderSeen(key string) bool {
	for _, seen := range readReminders() {
		if seen == key {
			return true
		}
	}
	return false
}

// MarkReminderSeen records key, keeping the file small.
func MarkReminderSeen(key string) error {
	keys := readReminders()
	for _, seen := range keys {
		if seen == key {
			return nil
		}
	}
	keys = append(keys, key)
	if len(keys) > 500 {
		keys = keys[len(keys)-500:]
	}
	if err := os.MkdirAll(filepath.Dir(reminderSeenPath()), 0o755); err != nil {
		return err
	}
	return writeAtomic(reminderSeenPath(), []byte(strings.Join(keys, "\n")+"\n"))
}

func readReminders() []string {
	data, err := os.ReadFile(reminderSeenPath())
	if err != nil {
		return nil
	}
	var keys []string
	for _, line := range strings.Split(string(data), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			keys = append(keys, line)
		}
	}
	return keys
}
