//go:build server || !windows

package platform_test

import (
	"testing"

	"github.com/RGonzalezTech/rp-companion/internal/core/overlay"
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

// TestStubOverlaySurface_NoOp ensures the stub surface satisfies
// overlay.Surface, accepts anything and every method is a safe no-op.
func TestStubOverlaySurface_NoOp(t *testing.T) {
	s, err := platform.NewOverlaySurface(nil, nil, nil)
	if err != nil || s == nil {
		t.Fatalf("NewOverlaySurface stub: got %v, %v", s, err)
	}
	var surf overlay.Surface = s
	if h := surf.ForegroundWindow(); h != 0 {
		t.Errorf("ForegroundWindow() = %#x, want 0", h)
	}
	for name, fn := range map[string]func() error{
		"RestoreForeground": func() error { return surf.RestoreForeground(0x1234) },
		"Enter":             surf.Enter,
		"Exit":              surf.Exit,
		"ApplyPassive":      surf.ApplyPassive,
		"ApplyInteractive":  surf.ApplyInteractive,
	} {
		if err := fn(); err != nil {
			t.Errorf("%s() = %v, want nil", name, err)
		}
	}
	surf.ShowNoActivate()
	surf.SetBounds(overlay.Rect{X: 1, Y: 2, W: 3, H: 4})
	if b := surf.Bounds(); b != (overlay.Rect{}) {
		t.Errorf("Bounds() = %+v, want zero", b)
	}
	if wa := surf.WorkAreas(); wa != nil {
		t.Errorf("WorkAreas() = %+v, want nil", wa)
	}
	surf.NotifyState(overlay.StatePassive)
}

// TestStubTrayManager_SetOnShow ensures the stub tray accepts a show hook.
func TestStubTrayManager_SetOnShow(t *testing.T) {
	var mgr platform.TrayManager = &platform.StubTrayManager{}
	mgr.SetOnShow(func() {})
	mgr.SetOnShow(nil)
}

// TestOverlayStateEventName pins the frontend event name.
func TestOverlayStateEventName(t *testing.T) {
	if platform.OverlayStateEvent != "overlay:state" {
		t.Fatalf("OverlayStateEvent = %q", platform.OverlayStateEvent)
	}
}
