//go:build windows && !server

package platform_test

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/RGonzalezTech/rp-companion/internal/platform"
)

// TestBringToFront_RejectsNonWindow verifies BringToFront refuses anything
// that is not a *application.WebviewWindow instead of panicking.
func TestBringToFront_RejectsNonWindow(t *testing.T) {
	if err := platform.BringToFront(nil); err == nil {
		t.Fatal("BringToFront(nil): expected error, got nil")
	}
	if err := platform.BringToFront("x"); err == nil {
		t.Fatal(`BringToFront("x"): expected error, got nil`)
	}
	if err := platform.BringToFront((*application.WebviewWindow)(nil)); err == nil {
		t.Fatal("BringToFront(typed nil *WebviewWindow): expected error, got nil")
	}
}
