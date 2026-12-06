//go:build windows && !server

package platform_test

import (
	"strings"
	"testing"

	"github.com/RGonzalezTech/rp-companion/internal/platform"
)

// TestHotkeyRegister_ValidCombos verifies Register accepts valid modifier+key
// combinations. The hotkey is not actually triggered — we just check for
// registration success.
func TestHotkeyRegister_ValidCombos(t *testing.T) {
	mgr := &platform.WindowsHotkeyManager{}

	tests := []struct {
		modifiers string
		key       string
	}{
		{"Ctrl", "A"},
		{"Ctrl+Shift", "B"},
		{"Alt", "F5"},
		{"Ctrl+Alt", "F1"},
		{"Shift", "Z"},
		{"Win", "F12"},
		{"Ctrl+Shift+Alt", "F3"},
		{"", "F5"},    // no modifier
		{"Ctrl", "0"}, // digit key
	}

	for _, tt := range tests {
		t.Run(tt.modifiers+"+"+tt.key, func(t *testing.T) {
			called := false
			err := mgr.Register(tt.modifiers, tt.key, func() { called = true })
			if err != nil {
				// Registration may fail if hotkey is already taken
				// by another app; that's not a test failure.
				if strings.Contains(err.Error(), "RegisterHotKey failed") {
					t.Skipf("hotkey %s+%s already registered by another app", tt.modifiers, tt.key)
				}
				t.Fatalf("Register(%q, %q) unexpected error: %v", tt.modifiers, tt.key, err)
			}
			_ = called // not triggered in test

			// Clean up.
			if err := mgr.Unregister(); err != nil {
				t.Logf("Unregister after %s+%s: %v", tt.modifiers, tt.key, err)
			}
		})
	}
}

// TestHotkeyRegister_InvalidModifier verifies error on unknown modifier.
func TestHotkeyRegister_InvalidModifier(t *testing.T) {
	mgr := &platform.WindowsHotkeyManager{}

	err := mgr.Register("Ctrl+Banana", "A", func() {})
	if err == nil {
		mgr.Unregister()
		t.Fatal("expected error for invalid modifier, got nil")
	}
	if !strings.Contains(err.Error(), "unknown modifier") {
		t.Fatalf("expected 'unknown modifier' error, got: %v", err)
	}
}

// TestHotkeyRegister_InvalidKey verifies error on unknown key name.
func TestHotkeyRegister_InvalidKey(t *testing.T) {
	mgr := &platform.WindowsHotkeyManager{}

	err := mgr.Register("Ctrl", "Banana", func() {})
	if err == nil {
		mgr.Unregister()
		t.Fatal("expected error for invalid key, got nil")
	}
	if !strings.Contains(err.Error(), "unknown key") {
		t.Fatalf("expected 'unknown key' error, got: %v", err)
	}
}

// TestHotkeyDoubleRegister verifies that registering a second hotkey
// without unregistering first returns an error.
func TestHotkeyDoubleRegister(t *testing.T) {
	mgr := &platform.WindowsHotkeyManager{}

	err := mgr.Register("Ctrl", "A", func() {})
	if err != nil {
		if strings.Contains(err.Error(), "RegisterHotKey failed") {
			t.Skip("Ctrl+A already taken by another app")
		}
		t.Fatalf("first Register failed: %v", err)
	}
	defer mgr.Unregister()

	err = mgr.Register("Ctrl", "B", func() {})
	if err == nil {
		t.Fatal("expected error for double-register, got nil")
	}
	if !strings.Contains(err.Error(), "already registered") {
		t.Fatalf("expected 'already registered' error, got: %v", err)
	}
}

// TestHotkeyUnregisterWithoutRegister verifies error on Unregister
// when nothing is registered.
func TestHotkeyUnregisterWithoutRegister(t *testing.T) {
	mgr := &platform.WindowsHotkeyManager{}

	err := mgr.Unregister()
	if err == nil {
		t.Fatal("expected error for unregister without register, got nil")
	}
	if !strings.Contains(err.Error(), "no hotkey registered") {
		t.Fatalf("expected 'no hotkey registered' error, got: %v", err)
	}
}
