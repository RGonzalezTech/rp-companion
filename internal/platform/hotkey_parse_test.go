package platform

import "testing"

func TestParseHotkey(t *testing.T) {
	valid := []struct{ in, mods, key string }{
		{"Ctrl+Shift+T", "Ctrl+Shift", "T"},
		{"Alt+F5", "Alt", "F5"},
		{"F9", "", "F9"},
		{"Ctrl+Win+Space", "Ctrl+Win", "Space"},
		{"Ctrl+Meta+A", "Ctrl+Meta", "A"},
		{"Ctrl+Shift+Up", "Ctrl+Shift", "Up"},
		{"Shift+F5", "Shift", "F5"},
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

	invalid := []string{"", "T", "Ctrl+", "Ctrl+!", "Hyper+A", "Ctrl++A", "Ctrl+Shift",
		"Ctrl+F5x", "Ctrl+F0", "Ctrl+F25", "Shift+T", "Shift+1", "Shift+Up"}
	for _, in := range invalid {
		t.Run("invalid/"+in, func(t *testing.T) {
			if _, _, err := ParseHotkey(in); err == nil {
				t.Errorf("ParseHotkey(%q) expected error, got nil", in)
			}
		})
	}
}

func TestParseHotkey_ShiftOnlyNonFKeyMessage(t *testing.T) {
	_, _, err := ParseHotkey("Shift+T")
	if err == nil {
		t.Fatal("expected error")
	}
	want := `invalid hotkey "Shift+T": needs Ctrl, Alt or Win`
	if err.Error() != want {
		t.Errorf("err = %q, want %q", err.Error(), want)
	}
}

func TestParseVKFKeys(t *testing.T) {
	cases := map[string]uint32{"F1": 0x70, "f12": 0x7B, "F13": 0x7C, "F24": 0x87}
	for in, want := range cases {
		got, err := parseVK(in)
		if err != nil || got != want {
			t.Errorf("parseVK(%q) = (%#x, %v), want %#x", in, got, err, want)
		}
	}
	if isFKey("F") {
		t.Error(`isFKey("F") = true; a lone F is the letter key`)
	}
	for _, in := range []string{"F0", "F25", "F5x", "F+5", "F-1", "F 5"} {
		if _, err := parseVK(in); err == nil {
			t.Errorf("parseVK(%q) expected error", in)
		}
		if isFKey(in) {
			t.Errorf("isFKey(%q) = true", in)
		}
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
