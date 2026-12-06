package platform_test

import (
	"testing"

	"github.com/RGonzalezTech/rp-companion/internal/platform"
)

// TestInterfacesExist verifies the two exported interface types compile.
func TestInterfacesExist(t *testing.T) {
	// Compile-time assertions that these interface types are defined.
	var _ platform.TrayManager
	var _ platform.LifecycleManager
	var _ platform.ClipboardManager
	var _ platform.HotkeyManager
}
