//go:build server || !windows

package platform_test

import (
	"testing"

	"github.com/RGonzalezTech/rp-companion/internal/platform"
)

// TestStubTrayManager_SatisfiesInterface ensures StubTrayManager satisfies TrayManager.
func TestStubTrayManager_SatisfiesInterface(t *testing.T) {
	var mgr platform.TrayManager = &platform.StubTrayManager{}

	if err := mgr.Setup(nil); err != nil {
		t.Fatalf("StubTrayManager.Setup returned error: %v", err)
	}

	mgr.SetIcon([]byte{0x89, 0x50, 0x4E, 0x47}) // PNG header
}

// TestStubLifecycleManager_SatisfiesInterface ensures StubLifecycleManager satisfies LifecycleManager.
func TestStubLifecycleManager_SatisfiesInterface(t *testing.T) {
	var mgr platform.LifecycleManager = &platform.StubLifecycleManager{}

	shouldExit, err := mgr.EnsureSingleInstance("test-app")
	if err != nil {
		t.Fatalf("StubLifecycleManager.EnsureSingleInstance returned error: %v", err)
	}
	if shouldExit {
		t.Fatalf("StubLifecycleManager.EnsureSingleInstance: expected shouldExit=false, got true")
	}

	if !mgr.IsWebView2Available() {
		t.Fatalf("StubLifecycleManager.IsWebView2Available: expected true, got false")
	}
}

// TestStubClipboardManager_SatisfiesInterface ensures StubClipboardManager satisfies ClipboardManager.
func TestStubClipboardManager_SatisfiesInterface(t *testing.T) {
	var mgr platform.ClipboardManager = &platform.StubClipboardManager{}

	if err := mgr.SetText("hello"); err != nil {
		t.Fatalf("StubClipboardManager.SetText returned error: %v", err)
	}

	got, err := mgr.GetClipboardText()
	if err != nil {
		t.Fatalf("StubClipboardManager.GetClipboardText returned error: %v", err)
	}
	if got != "" {
		t.Fatalf("StubClipboardManager.GetClipboardText: expected empty string, got %q", got)
	}
}

// TestStubHotkeyManager_SatisfiesInterface ensures StubHotkeyManager satisfies HotkeyManager.
func TestStubHotkeyManager_SatisfiesInterface(t *testing.T) {
	var mgr platform.HotkeyManager = &platform.StubHotkeyManager{}

	err := mgr.Register("Ctrl", "A", func() {})
	if err == nil {
		t.Fatal("StubHotkeyManager.Register: expected error, got nil")
	}

	err = mgr.Unregister()
	if err == nil {
		t.Fatal("StubHotkeyManager.Unregister: expected error, got nil")
	}
}

// TestStubTrayManager_IdempotentSetIcon ensures repeated SetIcon doesn't panic.
func TestStubTrayManager_IdempotentSetIcon(t *testing.T) {
	mgr := &platform.StubTrayManager{}
	for i := 0; i < 10; i++ {
		mgr.SetIcon(nil)
		mgr.SetIcon([]byte{})
		mgr.SetIcon([]byte{0xFF, 0xD8, 0xFF})
	}
}

// TestStubBringToFront_NoOp ensures the stub BringToFront accepts anything
// and reports success.
func TestStubBringToFront_NoOp(t *testing.T) {
	if err := platform.BringToFront(nil); err != nil {
		t.Fatalf("BringToFront(nil) stub: expected nil, got %v", err)
	}
}

// TestNewWindowPinner_StubIsNoop ensures the stub pinner accepts anything and
// does nothing.
func TestNewWindowPinner_StubIsNoop(t *testing.T) {
	p, err := platform.NewWindowPinner(nil, nil)
	if err != nil {
		t.Fatalf("NewWindowPinner returned error: %v", err)
	}
	if err := p.SetAlwaysOnTop(true); err != nil {
		t.Fatalf("SetAlwaysOnTop(true) returned error: %v", err)
	}
}
