package store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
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

// lockReminded serializes the read-modify-write of the reminded file. A
// separate lock file is used because the caller may already hold the data lock.
func lockReminded() (func(), error) {
	path := reminderSeenPath() + ".lock"
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	for i := 0; i < 50; i++ {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return func() {
				_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
				f.Close()
			}, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) {
			f.Close()
			return nil, err
		}
		time.Sleep(20 * time.Millisecond)
	}
	f.Close()
	return nil, errors.New("reminded file is busy")
}

// MarkReminderSeen records key, keeping the file small.
func MarkReminderSeen(key string) error {
	unlock, err := lockReminded()
	if err != nil {
		return err
	}
	defer unlock()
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
