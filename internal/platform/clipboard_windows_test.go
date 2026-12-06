//go:build windows && !server

package platform_test

import (
	"testing"

	"github.com/RGonzalezTech/rp-companion/internal/platform"
)

// TestClipboardSetText_RoundTrip sets text via SetText and reads it back
// through GetClipboardText, verifying the round-trip.
func TestClipboardSetText_RoundTrip(t *testing.T) {
	mgr := &platform.WindowsClipboardManager{}

	const input = "Hello, RP Companion!"
	if err := mgr.SetText(input); err != nil {
		t.Fatalf("SetText failed: %v", err)
	}

	got, err := mgr.GetClipboardText()
	if err != nil {
		t.Fatalf("GetClipboardText failed: %v", err)
	}

	if got != input {
		t.Fatalf("round-trip mismatch: set %q, got %q", input, got)
	}
}

// TestClipboardSetText_Unicode verifies UTF-8 text survives the clipboard.
func TestClipboardSetText_Unicode(t *testing.T) {
	mgr := &platform.WindowsClipboardManager{}

	input := "Thrall 🐺 — Lok'tar ogar! 你好世界"
	if err := mgr.SetText(input); err != nil {
		t.Fatalf("SetText failed: %v", err)
	}

	got, err := mgr.GetClipboardText()
	if err != nil {
		t.Fatalf("GetClipboardText failed: %v", err)
	}

	if got != input {
		t.Fatalf("unicode round-trip mismatch:\n  set: %q\n  got: %q", input, got)
	}
}

// TestClipboardSetText_Empty verifies empty string works.
func TestClipboardSetText_Empty(t *testing.T) {
	mgr := &platform.WindowsClipboardManager{}

	if err := mgr.SetText(""); err != nil {
		t.Fatalf("SetText(empty) failed: %v", err)
	}

	got, err := mgr.GetClipboardText()
	if err != nil {
		t.Fatalf("GetClipboardText failed: %v", err)
	}

	if got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}
}
