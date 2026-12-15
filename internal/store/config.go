package store

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"cal-tui/internal/model"
	"cal-tui/internal/theme"
)

// ConfigPath returns the optional config file location: $XDG_CONFIG_HOME or
// ~/.config, then cal-tui/config.json.
func ConfigPath() string {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			home = "."
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "cal-tui", "config.json")
}

// fileTheme is the JSON shape of one theme inside the config file. Colors are
// "#rrggbb" hex strings.
type fileTheme struct {
	Name     string            `json:"name"`
	Bg       string            `json:"bg"`
	Fg       string            `json:"fg"`
	Dim      string            `json:"dim"`
	Border   string            `json:"border"`
	Accent   string            `json:"accent"`
	AccentFg string            `json:"accent_fg"`
	Surface  string            `json:"surface"`
	Slots    map[string]string `json:"slots"`
}

// configFile is the user-editable config. Every field is optional.
type configFile struct {
	Theme       string      `json:"theme"`
	Themes      []fileTheme `json:"themes"`
	WeekStart   *int        `json:"week_start"`
	DefaultView *int        `json:"default_view"`
}

// LoadConfig reads the config file, registers any custom themes, and applies
// settings the file sets. A missing file is not an error.
func LoadConfig(db *model.DB) error {
	data, err := os.ReadFile(ConfigPath())
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	var cf configFile
	if err := json.Unmarshal(data, &cf); err != nil {
		return err
	}
	for _, ft := range cf.Themes {
		theme.Register(toTheme(ft))
	}
	if cf.Theme != "" {
		db.Settings.Theme = cf.Theme
	}
	if cf.WeekStart != nil && (*cf.WeekStart == 0 || *cf.WeekStart == 1) {
		db.Settings.WeekStart = *cf.WeekStart
	}
	if cf.DefaultView != nil && *cf.DefaultView >= 0 && *cf.DefaultView <= 2 {
		db.Settings.DefaultView = *cf.DefaultView
	}
	return nil
}

// toTheme converts the config form to a palette. Dark is inferred from the
// background brightness.
func toTheme(ft fileTheme) theme.Theme {
	t := theme.Theme{
		Name: ft.Name, Dark: isDark(ft.Bg), Bg: ft.Bg, Fg: ft.Fg,
		Dim: ft.Dim, Border: ft.Border, Accent: ft.Accent,
		AccentFg: ft.AccentFg, Surface: ft.Surface, Slots: map[theme.Slot]string{},
	}
	for _, s := range theme.SlotOrder {
		if c, ok := ft.Slots[string(s)]; ok {
			t.Slots[s] = c
		}
	}
	return t
}

// isDark reports whether a #rrggbb background is closer to black than white.
func isDark(hex string) bool {
	r, g, b, ok := parseHex(hex)
	if !ok {
		return true
	}
	// Rec. 601 luma, compare against mid grey.
	return 0.299*float64(r)+0.587*float64(g)+0.114*float64(b) < 128
}

// parseHex parses "#rrggbb" or "rrggbb" into 0-255 channels.
func parseHex(s string) (int, int, int, bool) {
	if len(s) == 7 && s[0] == '#' {
		s = s[1:]
	}
	if len(s) != 6 {
		return 0, 0, 0, false
	}
	var out [3]int
	for i := 0; i < 3; i++ {
		hi, ok1 := hexVal(s[i*2])
		lo, ok2 := hexVal(s[i*2+1])
		if !ok1 || !ok2 {
			return 0, 0, 0, false
		}
		out[i] = hi*16 + lo
	}
	return out[0], out[1], out[2], true
}

func hexVal(c byte) (int, bool) {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0'), true
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10, true
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10, true
	}
	return 0, false
}

// WriteConfig writes a starter config with the current theme and the default
// theme palette as a commented template to copy. It never overwrites an
// existing file.
func WriteConfig(db *model.DB) (string, error) {
	path := ConfigPath()
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return path, err
	}
	th, ok := theme.ByName(db.Settings.Theme)
	if !ok {
		th = theme.Fallback()
	}
	slots := map[string]string{}
	for _, s := range theme.SlotOrder {
		slots[string(s)] = th.Color(string(s))
	}
	cf := configFile{
		Theme: th.Name,
		Themes: []fileTheme{{
			Name: "My Theme", Bg: th.Bg, Fg: th.Fg, Dim: th.Dim,
			Border: th.Border, Accent: th.Accent, AccentFg: th.AccentFg,
			Surface: th.Surface, Slots: slots,
		}},
	}
	data, err := json.MarshalIndent(cf, "", "  ")
	if err != nil {
		return path, err
	}
	return path, writeAtomic(path, append(data, '\n'))
}
