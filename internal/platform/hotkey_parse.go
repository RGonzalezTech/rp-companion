package platform

import (
	"fmt"
	"strconv"
	"strings"
)

// FocusInputEvent is the event emitted to the frontend to focus the
// translate input when the window is summoned.
const FocusInputEvent = "translate:focus-input"

// OverlayStateEvent is the event emitted to the frontend when the overlay
// state changes. Its payload is a single string: "off", "passive" or
// "interactive".
const OverlayStateEvent = "overlay:state"

// RegisterHotKey modifier flags.
const (
	modAlt   = 0x0001
	modCtrl  = 0x0002
	modShift = 0x0004
	modWin   = 0x0008
)

// ParseHotkey splits a combo such as "Ctrl+Shift+T" into its modifiers and
// key parts and validates both. A non-F-key needs Ctrl, Alt or Win: Shift
// alone is rejected because RegisterHotKey swallows the key system-wide, so
// e.g. Shift+T would stop users typing a capital T anywhere. F-keys may be
// used bare or with Shift only. The returned strings are trimmed but not
// re-cased.
func ParseHotkey(combo string) (modifiers string, key string, err error) {
	combo = strings.TrimSpace(combo)
	if combo == "" {
		return "", "", fmt.Errorf("invalid hotkey %q: empty", combo)
	}
	if i := strings.LastIndex(combo, "+"); i >= 0 {
		modifiers = strings.TrimSpace(combo[:i])
		key = strings.TrimSpace(combo[i+1:])
	} else {
		key = combo
	}
	mod, err := parseMods(modifiers)
	if err != nil {
		return "", "", fmt.Errorf("invalid hotkey %q: %w", combo, err)
	}
	if _, err := parseVK(key); err != nil {
		return "", "", fmt.Errorf("invalid hotkey %q: %w", combo, err)
	}
	if mod&(modCtrl|modAlt|modWin) == 0 && !isFKey(key) {
		return "", "", fmt.Errorf("invalid hotkey %q: needs Ctrl, Alt or Win", combo)
	}
	return modifiers, key, nil
}

// isFKey reports whether key names F1–F24.
func isFKey(key string) bool {
	_, ok := fKeyNumber(key)
	return ok
}

// fKeyNumber returns n for a key named "Fn" (case-insensitive) with n in
// 1–24. Everything after the "F" must be decimal digits.
func fKeyNumber(key string) (int, bool) {
	upper := strings.ToUpper(strings.TrimSpace(key))
	if len(upper) < 2 || upper[0] != 'F' {
		return 0, false
	}
	digits := upper[1:]
	for i := 0; i < len(digits); i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return 0, false
		}
	}
	num, err := strconv.Atoi(digits)
	if err != nil || num < 1 || num > 24 {
		return 0, false
	}
	return num, true
}

// parseMods parses a "+"-joined modifier string into RegisterHotKey flags.
func parseMods(modifiers string) (uint32, error) {
	if strings.TrimSpace(modifiers) == "" {
		return 0, nil
	}
	var mod uint32
	parts := strings.Split(modifiers, "+")
	for _, p := range parts {
		if strings.TrimSpace(p) == "" {
			return 0, fmt.Errorf("empty modifier in %q", modifiers)
		}
		switch strings.ToLower(strings.TrimSpace(p)) {
		case "ctrl", "control":
			mod |= modCtrl
		case "alt":
			mod |= modAlt
		case "shift":
			mod |= modShift
		case "win", "windows", "super", "meta":
			mod |= modWin
		default:
			return 0, fmt.Errorf("unknown modifier %q", p)
		}
	}
	return mod, nil
}

// parseVK converts a key name to a Windows virtual-key code.
func parseVK(key string) (uint32, error) {
	key = strings.TrimSpace(key)

	if len(key) == 1 {
		c := key[0]
		if c >= 'A' && c <= 'Z' {
			return uint32(c), nil
		}
		if c >= 'a' && c <= 'z' {
			return uint32(c - 32), nil
		}
		if c >= '0' && c <= '9' {
			return uint32(c), nil
		}
	}

	upper := strings.ToUpper(key)
	if strings.HasPrefix(upper, "F") {
		num, ok := fKeyNumber(upper)
		if !ok {
			return 0, fmt.Errorf("unknown key %q", key)
		}
		if num <= 12 {
			return 0x70 + uint32(num) - 1, nil
		}
		return 0x7C + uint32(num) - 13, nil
	}

	switch upper {
	case "SPACE":
		return 0x20, nil
	case "TAB":
		return 0x09, nil
	case "ENTER", "RETURN":
		return 0x0D, nil
	case "ESCAPE", "ESC":
		return 0x1B, nil
	case "BACKSPACE", "BACK":
		return 0x08, nil
	case "DELETE", "DEL":
		return 0x2E, nil
	case "INSERT", "INS":
		return 0x2D, nil
	case "HOME":
		return 0x24, nil
	case "END":
		return 0x23, nil
	case "PAGEUP", "PGUP":
		return 0x21, nil
	case "PAGEDOWN", "PGDN":
		return 0x22, nil
	case "UP", "ARROWUP":
		return 0x26, nil
	case "DOWN", "ARROWDOWN":
		return 0x28, nil
	case "LEFT", "ARROWLEFT":
		return 0x25, nil
	case "RIGHT", "ARROWRIGHT":
		return 0x27, nil
	default:
		return 0, fmt.Errorf("unknown key %q", key)
	}
}
