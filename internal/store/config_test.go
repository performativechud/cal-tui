package store

import (
	"encoding/json"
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

func TestLoadConfigImportsMatugenPalette(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	if err := os.MkdirAll(dir+"/cal-tui", 0o755); err != nil {
		t.Fatal(err)
	}
	pal := `{
  "colors": {
    "background": {"dark": {"color": "#101010"}, "default": {"color": "#101010"}, "light": {"color": "#fafafa"}},
    "on_background": {"dark": {"color": "#eeeeee"}},
    "primary": {"dark": {"color": "#aabbcc"}},
    "on_primary": {"dark": {"color": "#000000"}}
  },
  "base16": {
    "base0d": {"dark": {"color": "#1122ff"}},
    "base00": {"dark": {"color": "#0a0a0a"}}
  }
}`
	if err := os.WriteFile(dir+"/cal-tui/palette.json", []byte(pal), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := `{"palette": {"file": "palette.json", "mode": "dark"}, "reminder_minutes": 0}`
	if err := os.WriteFile(ConfigPath(), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	db := &model.DB{}
	if err := LoadConfig(db); err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	th, ok := theme.ByName(MatugenTheme)
	if !ok {
		t.Fatal("matugen theme not registered")
	}
	if th.Bg != "#101010" || th.Fg != "#eeeeee" || th.Accent != "#aabbcc" {
		t.Errorf("theme = %+v", th)
	}
	if th.Color("blue") != "#aabbcc" || th.Color("teal") != "#aabbcc" {
		t.Errorf("slot fallback = %v", th.Slots)
	}
	if !th.Dark {
		t.Error("dark mode not inferred")
	}
	if db.Settings.Theme != MatugenTheme {
		t.Errorf("theme setting = %q", db.Settings.Theme)
	}
	if db.Settings.ReminderMinutes == nil || *db.Settings.ReminderMinutes != 0 {
		t.Errorf("reminder minutes = %v, want 0", db.Settings.ReminderMinutes)
	}
}

func TestLoadConfigCreatesMissingStarter(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	if err := LoadConfig(&model.DB{}); err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if _, err := os.Stat(ConfigPath()); err != nil {
		t.Fatalf("starter config not created: %v", err)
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

func TestStarterConfigDoesNotPinTheme(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	db := &model.DB{}
	db.Settings.Theme = "Dracula"
	if err := LoadConfig(db); err != nil {
		t.Fatal(err)
	}
	db.Settings.Theme = "Matugen"
	if err := LoadConfig(db); err != nil {
		t.Fatal(err)
	}
	if db.Settings.Theme != "Matugen" {
		t.Errorf("starter config pinned theme: got %q after restart", db.Settings.Theme)
	}
}

func TestLoadConfigExpandsTildePalettePath(t *testing.T) {
	dir := t.TempDir()
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", home)
	pal := `{"colors": {"background": {"dark": {"color": "#101010"}}, "on_background": {"dark": {"color": "#eeeeee"}}}}`
	if err := os.WriteFile(home+"/palette.json", []byte(pal), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir+"/cal-tui", 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := `{"palette": {"file": "~/palette.json", "mode": "dark"}}`
	if err := os.WriteFile(ConfigPath(), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := LoadConfig(&model.DB{}); err != nil {
		t.Fatalf("LoadConfig with ~ path: %v", err)
	}
}

func TestWriteConfigRepairsBrokenFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	if err := os.MkdirAll(dir+"/cal-tui", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ConfigPath(), []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteConfig(&model.DB{}); err != nil {
		t.Fatalf("WriteConfig: %v", err)
	}
	data, err := os.ReadFile(ConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(data) {
		t.Errorf("config still invalid: %s", data)
	}
	if _, err := os.Stat(ConfigPath() + ".bak"); err != nil {
		t.Errorf("broken config not backed up: %v", err)
	}
}
