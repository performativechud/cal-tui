package store

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"cal-tui/internal/model"
)

func TestSaveBacksUpAndRestores(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	db := &model.DB{Calendars: []model.Calendar{{Name: "Personal", Slot: "peach", Visible: true}}}
	if err := Save(db); err != nil {
		t.Fatal(err)
	}
	// The second save snapshots the first (empty) calendar.
	db.Events = append(db.Events, model.Event{
		ID: "ev_1", Title: "Later", Calendar: "Personal",
		Start: time.Now(), End: time.Now().Add(time.Hour),
	})
	if err := Save(db); err != nil {
		t.Fatal(err)
	}
	names, err := Backups()
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 1 {
		t.Fatalf("backups = %v, want one daily snapshot", names)
	}
	if err := RestoreBackup("latest"); err != nil {
		t.Fatal(err)
	}
	live, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(live.Events) != 0 {
		t.Errorf("events after restore = %d, want 0", len(live.Events))
	}
	entries, err := os.ReadDir(backupsDir())
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range entries {
		if len(e.Name()) > len("pre-restore-") && e.Name()[:len("pre-restore-")] == "pre-restore-" {
			found = true
		}
	}
	if !found {
		t.Error("restore did not save a pre-restore copy")
	}
}

func TestRestoreRejectsBadName(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	for _, name := range []string{"latest", "../calendar.ics", "calendar-2026-01-01.txt"} {
		if err := RestoreBackup(name); err == nil {
			t.Errorf("RestoreBackup(%q) succeeded, want error", name)
		}
	}
}

func TestPruneBackupsKeepsNewest(t *testing.T) {
	dir := t.TempDir()
	for i := 1; i <= 9; i++ {
		name := fmt.Sprintf("calendar-2026-12-%02d.ics", i)
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pruneBackups(dir, 7)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 7 {
		t.Fatalf("kept %d backups, want 7", len(entries))
	}
	if _, err := os.Stat(filepath.Join(dir, "calendar-2026-12-03.ics")); err != nil {
		t.Error("oldest kept snapshot missing")
	}
	if _, err := os.Stat(filepath.Join(dir, "calendar-2026-12-02.ics")); !os.IsNotExist(err) {
		t.Error("pruned snapshot still exists")
	}
}

func TestBackupsListAndRestorePreRestore(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	db := &model.DB{Calendars: []model.Calendar{{Name: "Personal", Slot: "peach", Visible: true}}}
	if err := Save(db); err != nil {
		t.Fatal(err)
	}
	if err := Save(db); err != nil {
		t.Fatal(err)
	}
	if err := RestoreBackup("latest"); err != nil {
		t.Fatal(err)
	}
	names, err := Backups()
	if err != nil {
		t.Fatal(err)
	}
	var pre string
	for _, n := range names {
		if len(n) > len(preRestorePrefix) && n[:len(preRestorePrefix)] == preRestorePrefix {
			pre = n
		}
	}
	if pre == "" {
		t.Fatalf("pre-restore copy not listed: %v", names)
	}
	if err := RestoreBackup(pre); err != nil {
		t.Errorf("restoring pre-restore copy: %v", err)
	}
}
