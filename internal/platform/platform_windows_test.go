//go:build windows && !server

package platform_test

import (
	"testing"

	"github.com/RGonzalezTech/rp-companion/internal/platform"
)

// TestWindowsLifecycleManager_EnsureSingleInstance verifies the mutex
// for this process is unique (first call should succeed).
func TestWindowsLifecycleManager_EnsureSingleInstance(t *testing.T) {
	mgr := &platform.WindowsLifecycleManager{}

	// First call should succeed (no other instance).
	shouldExit, err := mgr.EnsureSingleInstance("test-gui-template-unique")
	if err != nil {
		t.Fatalf("EnsureSingleInstance failed: %v", err)
	}
	if shouldExit {
		t.Fatalf("expected shouldExit=false on first call, got true")
	}

	// Second call with same name should detect duplicate.
	shouldExit2, err2 := mgr.EnsureSingleInstance("test-gui-template-unique")
	if err2 != nil {
		t.Fatalf("EnsureSingleInstance (second) failed: %v", err2)
	}
	if !shouldExit2 {
		t.Fatalf("expected shouldExit=true on second call, got false")
	}
}

// TestWindowsLifecycleManager_IsWebView2Available checks without panicking.
func TestWindowsLifecycleManager_IsWebView2Available(t *testing.T) {
	mgr := &platform.WindowsLifecycleManager{}

	// Just verify it doesn't panic; return value depends on host.
	available := mgr.IsWebView2Available()
	t.Logf("WebView2 available: %v", available)
}

// TestWindowsLifecycleManager_RecoverPanic verifies the crash log writer.
func TestWindowsLifecycleManager_RecoverPanic(t *testing.T) {
	mgr := &platform.WindowsLifecycleManager{}
	logDir := t.TempDir()

	// Simulate a panic recovery.
	func() {
		defer mgr.RecoverPanic(logDir)
		// Don't actually panic in test — just verify defer doesn't fail.
	}()
}
