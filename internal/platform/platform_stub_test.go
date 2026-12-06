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

// TestStubTrayManager_IdempotentSetIcon ensures repeated SetIcon doesn't panic.
func TestStubTrayManager_IdempotentSetIcon(t *testing.T) {
	mgr := &platform.StubTrayManager{}
	for i := 0; i < 10; i++ {
		mgr.SetIcon(nil)
		mgr.SetIcon([]byte{})
		mgr.SetIcon([]byte{0xFF, 0xD8, 0xFF})
	}
}
