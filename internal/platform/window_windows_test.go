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

// TestNewWindowPinner_RejectsNonWindow verifies NewWindowPinner refuses
// anything that is not a non-nil *application.WebviewWindow.
func TestNewWindowPinner_RejectsNonWindow(t *testing.T) {
	if p, err := platform.NewWindowPinner(nil); err == nil || p != nil {
		t.Fatalf("NewWindowPinner(nil): expected error and nil pinner, got %v, %v", p, err)
	}
	if p, err := platform.NewWindowPinner("x"); err == nil || p != nil {
		t.Fatalf(`NewWindowPinner("x"): expected error and nil pinner, got %v, %v`, p, err)
	}
	if p, err := platform.NewWindowPinner((*application.WebviewWindow)(nil)); err == nil || p != nil {
		t.Fatalf("NewWindowPinner(typed nil): expected error and nil pinner, got %v, %v", p, err)
	}
}
