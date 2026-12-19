package platform

import "testing"

func TestParseHotkey(t *testing.T) {
	valid := []struct{ in, mods, key string }{
		{"Ctrl+Shift+T", "Ctrl+Shift", "T"},
		{"Alt+F5", "Alt", "F5"},
		{"F9", "", "F9"},
		{"Ctrl+Win+Space", "Ctrl+Win", "Space"},
		{"Ctrl+Meta+A", "Ctrl+Meta", "A"},
		{"Shift+Up", "Shift", "Up"},
		{"Ctrl+ArrowLeft", "Ctrl", "ArrowLeft"},
		{"Ctrl+0", "Ctrl", "0"},
		{"ctrl+shift+t", "ctrl+shift", "t"},
		{"  Ctrl+A  ", "Ctrl", "A"},
	}
	for _, tc := range valid {
		t.Run(tc.in, func(t *testing.T) {
			mods, key, err := ParseHotkey(tc.in)
			if err != nil {
				t.Fatalf("ParseHotkey(%q) unexpected error: %v", tc.in, err)
			}
			if mods != tc.mods || key != tc.key {
				t.Errorf("ParseHotkey(%q) = (%q, %q), want (%q, %q)", tc.in, mods, key, tc.mods, tc.key)
			}
		})
	}

	invalid := []string{"", "T", "Ctrl+", "Ctrl+!", "Hyper+A", "Ctrl++A", "Ctrl+Shift"}
	for _, in := range invalid {
		t.Run("invalid/"+in, func(t *testing.T) {
			if _, _, err := ParseHotkey(in); err == nil {
				t.Errorf("ParseHotkey(%q) expected error, got nil", in)
			}
		})
	}
}

func TestParseVKArrowAliases(t *testing.T) {
	cases := map[string]uint32{
		"ArrowUp": 0x26, "ARROWDOWN": 0x28, "arrowleft": 0x25, "ArrowRight": 0x27,
		"Up": 0x26, "Down": 0x28, "Left": 0x25, "Right": 0x27,
	}
	for in, want := range cases {
		got, err := parseVK(in)
		if err != nil || got != want {
			t.Errorf("parseVK(%q) = (%#x, %v), want %#x", in, got, err, want)
		}
	}
}

func TestParseModsMetaAndEmptySegments(t *testing.T) {
	if got, err := parseMods("Meta"); err != nil || got != modWin {
		t.Errorf("parseMods(Meta) = (%#x, %v), want modWin", got, err)
	}
	if got, err := parseMods("Ctrl+Meta"); err != nil || got != modCtrl|modWin {
		t.Errorf("parseMods(Ctrl+Meta) = (%#x, %v)", got, err)
	}
	for _, in := range []string{"Ctrl+", "+Ctrl", "Ctrl++Alt"} {
		if _, err := parseMods(in); err == nil {
			t.Errorf("parseMods(%q) expected error", in)
		}
	}
}

func TestFocusInputEventName(t *testing.T) {
	if FocusInputEvent != "translate:focus-input" {
		t.Errorf("FocusInputEvent = %q", FocusInputEvent)
	}
}
