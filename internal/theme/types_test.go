package theme

import "testing"

func TestByNameAndFallback(t *testing.T) {
	if len(All) == 0 {
		t.Fatal("no built-in themes")
	}
	fb := Fallback()
	if fb.Name != All[0].Name {
		t.Errorf("Fallback = %q, want %q", fb.Name, All[0].Name)
	}
	got, ok := ByName(fb.Name)
	if !ok || got.Name != fb.Name {
		t.Errorf("ByName(%q) = %v, %v", fb.Name, got.Name, ok)
	}
	if _, ok := ByName("definitely-not-a-theme"); ok {
		t.Error("ByName matched a missing theme")
	}
}

func TestColorFallsBackToAccent(t *testing.T) {
	th := Theme{Accent: "#abcdef", Slots: map[Slot]string{SlotBlue: "#123456"}}
	if c := th.Color("blue"); c != "#123456" {
		t.Errorf("known slot = %q, want #123456", c)
	}
	if c := th.Color("nope"); c != "#abcdef" {
		t.Errorf("unknown slot = %q, want accent #abcdef", c)
	}
}

func TestRegisterAddsAndReplaces(t *testing.T) {
	before := len(All)
	Register(Theme{Name: "Test Ocean", Accent: "#0000ff"})
	if len(All) != before+1 {
		t.Fatalf("Register append = %d themes, want %d", len(All), before+1)
	}
	Register(Theme{Name: "Test Ocean", Accent: "#ff0000"})
	if len(All) != before+1 {
		t.Fatalf("Register replace = %d themes, want %d", len(All), before+1)
	}
	got, _ := ByName("Test Ocean")
	if got.Accent != "#ff0000" {
		t.Errorf("replaced accent = %q, want #ff0000", got.Accent)
	}
	Register(Theme{Name: ""})
	if len(All) != before+1 {
		t.Error("Register with empty name should be ignored")
	}
}

func TestPaletteOrder(t *testing.T) {
	th := Theme{Slots: map[Slot]string{SlotGreen: "g", SlotBlue: "b"}}
	got := th.Palette()
	if len(got) != 2 || got[0] != SlotBlue || got[1] != SlotGreen {
		t.Errorf("Palette = %v, want [blue green] in canonical order", got)
	}
}
