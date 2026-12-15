package store

import (
	"os"
	"testing"

	"cal-tui/internal/model"
	"cal-tui/internal/theme"
)

func TestLoadConfigRegistersThemeAndAppliesSettings(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	cfg := `{
  "theme": "My Ocean",
  "week_start": 1,
  "default_view": 2,
  "themes": [{
    "name": "My Ocean",
    "bg": "#001122", "fg": "#eeeeee", "dim": "#555555", "border": "#223344",
    "accent": "#3399ff", "accent_fg": "#001122", "surface": "#102030",
    "slots": {"blue": "#2244ff"}
  }]
}`
	if err := os.MkdirAll(dir+"/cal-tui", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ConfigPath(), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	db := &model.DB{}
	if err := LoadConfig(db); err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if db.Settings.Theme != "My Ocean" || db.Settings.WeekStart != 1 || db.Settings.DefaultView != 2 {
		t.Errorf("settings = %+v", db.Settings)
	}
	th, ok := theme.ByName("My Ocean")
	if !ok {
		t.Fatal("custom theme not registered")
	}
	if c := th.Color("blue"); c != "#2244ff" {
		t.Errorf("custom slot = %q, want #2244ff", c)
	}
	if !th.Dark {
		t.Error("dark theme inferred as light")
	}
}

func TestLoadConfigMissingIsFine(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	db := &model.DB{}
	if err := LoadConfig(db); err != nil {
		t.Fatalf("missing config should not error: %v", err)
	}
}

func TestWriteConfigCreatesStarter(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	db := &model.DB{}
	db.Settings.Theme = "Dracula"
	path, err := WriteConfig(db)
	if err != nil {
		t.Fatalf("WriteConfig: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("config not written: %v", err)
	}
	// A second call must not overwrite the user's edits.
	if err := os.WriteFile(path, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteConfig(db); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if string(data) != "{}" {
		t.Error("WriteConfig overwrote an existing config")
	}
}
