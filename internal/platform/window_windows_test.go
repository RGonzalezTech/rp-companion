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
	if p, err := platform.NewWindowPinner(nil, nil); err == nil || p != nil {
		t.Fatalf("NewWindowPinner(nil, nil): expected error and nil pinner, got %v, %v", p, err)
	}
	if p, err := platform.NewWindowPinner("x", nil); err == nil || p != nil {
		t.Fatalf(`NewWindowPinner("x", nil): expected error and nil pinner, got %v, %v`, p, err)
	}
	if p, err := platform.NewWindowPinner((*application.WebviewWindow)(nil), nil); err == nil || p != nil {
		t.Fatalf("NewWindowPinner(typed nil): expected error and nil pinner, got %v, %v", p, err)
	}
}

// TestNewWindowPinner_NilChildrenAllowed documents that a nil children lookup
// is accepted (main-window-only pinning).
func TestNewWindowPinner_NilChildrenAllowed(t *testing.T) {
	if _, err := platform.NewWindowPinner(nil, nil); err == nil {
		t.Fatal("nil window must still be rejected")
	}
	w := &application.WebviewWindow{}
	if p, err := platform.NewWindowPinner(w, nil); err != nil || p == nil {
		t.Fatalf("NewWindowPinner(window, nil children): got %v, %v", p, err)
	}
}
