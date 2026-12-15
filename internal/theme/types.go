// Package theme defines the color theme data model.
package theme

// Slot is a named color role used by calendars and events.
type Slot string

const (
	SlotPeach  Slot = "peach"
	SlotBlue   Slot = "blue"
	SlotGreen  Slot = "green"
	SlotRed    Slot = "red"
	SlotYellow Slot = "yellow"
	SlotMauve  Slot = "mauve"
	SlotTeal   Slot = "teal"
	SlotPink   Slot = "pink"
)

// SlotOrder is the canonical order used by pickers and previews.
var SlotOrder = []Slot{
	SlotPeach, SlotBlue, SlotGreen, SlotRed, SlotYellow, SlotMauve, SlotTeal, SlotPink,
}

// Theme is a full color palette.
type Theme struct {
	Name     string
	Dark     bool
	Bg       string
	Fg       string
	Dim      string
	Border   string
	Accent   string
	AccentFg string
	Surface  string
	Slots    map[Slot]string
}

// Color returns the hex for a slot, falling back to the accent color.
func (t Theme) Color(slot string) string {
	if c, ok := t.Slots[Slot(slot)]; ok {
		return c
	}
	return t.Accent
}

// Palette returns slots in canonical order with their hex values.
func (t Theme) Palette() []Slot {
	out := make([]Slot, 0, len(SlotOrder))
	for _, s := range SlotOrder {
		if _, ok := t.Slots[s]; ok {
			out = append(out, s)
		}
	}
	return out
}

// All holds every theme. Defined in themes.go.
var All []Theme

// ByName finds a theme by name.
func ByName(name string) (Theme, bool) {
	for _, t := range All {
		if t.Name == name {
			return t, true
		}
	}
	return Theme{}, false
}

// Register adds or replaces a theme in All, for user themes from the config
// file. The fallback stays at index 0.
func Register(t Theme) {
	if t.Name == "" {
		return
	}
	for i := range All {
		if All[i].Name == t.Name {
			All[i] = t
			return
		}
	}
	All = append(All, t)
}

// Fallback returns the default theme.
func Fallback() Theme {
	if len(All) == 0 {
		return Theme{Name: "Match Omarchy (Retro Stripes)", Dark: true,
			Bg: "#1c1714", Fg: "#e8d5b7", Dim: "#7a6a58", Border: "#3d3129",
			Accent: "#d7875f", AccentFg: "#1c1714", Surface: "#251e19",
			Slots: map[Slot]string{}}
	}
	return All[0]
}

// Index returns the position of a theme name in All, or 0.
func Index(name string) int {
	for i, t := range All {
		if t.Name == name {
			return i
		}
	}
	return 0
}
