//go:build windows && !server

package platform

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/RGonzalezTech/rp-companion/internal/core/overlay"
)

var _ overlay.Surface = (*OverlaySurface)(nil)

func TestNewOverlaySurface_RejectsNonWindow(t *testing.T) {
	app := &application.App{}
	for _, win := range []any{nil, "x", (*application.WebviewWindow)(nil)} {
		if s, err := NewOverlaySurface(win, app, nil); err == nil || s != nil {
			t.Errorf("NewOverlaySurface(%T): expected error and nil surface, got %v, %v", win, s, err)
		}
	}
}

func TestNewOverlaySurface_RejectsNonApp(t *testing.T) {
	win := &application.WebviewWindow{}
	for _, app := range []any{nil, "x", (*application.App)(nil)} {
		if s, err := NewOverlaySurface(win, app, nil); err == nil || s != nil {
			t.Errorf("NewOverlaySurface(app %T): expected error and nil surface, got %v, %v", app, s, err)
		}
	}
}

func TestRestoreForeground_ZeroAndDeadHandleSafe(t *testing.T) {
	s := &OverlaySurface{}
	if err := s.RestoreForeground(0); err != nil {
		t.Errorf("RestoreForeground(0) = %v, want nil", err)
	}
	if err := s.RestoreForeground(0xDEAD0); err != nil {
		t.Errorf("RestoreForeground(0xDEAD0) = %v, want nil", err)
	}
}

func TestForegroundIsOurs(t *testing.T) {
	if !isOwnProcess(42, 42) {
		t.Error("isOwnProcess(42, 42) = false, want true")
	}
	if isOwnProcess(7, 42) {
		t.Error("isOwnProcess(7, 42) = true, want false")
	}
	if isOwnProcess(0, 42) {
		t.Error("isOwnProcess(0, 42) = true, want false (unknown pid is not ours)")
	}

	pids := map[uintptr]uint32{0x100: 42, 0x200: 7}
	pidOf := func(h uintptr) uint32 { return pids[h] }
	if got := foregroundIfForeign(0x100, pidOf, 42); got != 0 {
		t.Errorf("foregroundIfForeign(our window) = %#x, want 0", got)
	}
	if got := foregroundIfForeign(0x200, pidOf, 42); got != 0x200 {
		t.Errorf("foregroundIfForeign(foreign window) = %#x, want 0x200", got)
	}
	if got := foregroundIfForeign(0, pidOf, 42); got != 0 {
		t.Errorf("foregroundIfForeign(0) = %#x, want 0", got)
	}
}

func TestForegroundWindow_NeverOurs(t *testing.T) {
	s := &OverlaySurface{}
	h := s.ForegroundWindow()
	if h == 0 {
		return
	}
	if isOwnProcess(windowPID(h), currentPID()) {
		t.Errorf("ForegroundWindow() = %#x, which belongs to this process", h)
	}
}

func TestToolWindowExStyle(t *testing.T) {
	const other = wsExLayered | wsExTopmost
	got := toolWindowExStyle(other | wsExAppWindow)
	if got != other|wsExToolWindow {
		t.Errorf("toolWindowExStyle = %#x, want %#x", got, other|wsExToolWindow)
	}

	// Restore puts back exactly the saved taskbar bits and keeps the rest.
	saved := uintptr(wsExAppWindow)
	cur := uintptr(other | wsExToolWindow | wsExNoActivate)
	want := uintptr(other | wsExNoActivate | wsExAppWindow)
	if got := restoreTaskbarExStyle(cur, saved); got != want {
		t.Errorf("restoreTaskbarExStyle = %#x, want %#x", got, want)
	}
	// A window that was a tool window to begin with stays one.
	if got := restoreTaskbarExStyle(other|wsExToolWindow, wsExToolWindow); got != other|wsExToolWindow {
		t.Errorf("restoreTaskbarExStyle(originally tool) = %#x, want %#x", got, other|wsExToolWindow)
	}
}

func TestNoActivateExStyle(t *testing.T) {
	if got := noActivateExStyle(wsExLayered, true); got != wsExLayered|wsExNoActivate {
		t.Errorf("noActivateExStyle(on) = %#x", got)
	}
	if got := noActivateExStyle(wsExLayered|wsExNoActivate, false); got != wsExLayered {
		t.Errorf("noActivateExStyle(off) = %#x", got)
	}
}

func TestRectConversions(t *testing.T) {
	r := overlay.Rect{X: -1920, Y: 10, W: 800, H: 600}
	w := toWailsRect(r)
	if w != (application.Rect{X: -1920, Y: 10, Width: 800, Height: 600}) {
		t.Errorf("toWailsRect = %+v", w)
	}
	if back := toOverlayRect(w); back != r {
		t.Errorf("toOverlayRect(toWailsRect(r)) = %+v, want %+v", back, r)
	}
}

func TestWorkAreasFrom(t *testing.T) {
	screens := []*application.Screen{
		{PhysicalWorkArea: application.Rect{X: 0, Y: 0, Width: 2560, Height: 1400}},
		nil,
		{PhysicalWorkArea: application.Rect{X: -1920, Y: 0, Width: 1920, Height: 1040}},
	}
	got := workAreasFrom(screens)
	want := []overlay.Rect{{X: 0, Y: 0, W: 2560, H: 1400}, {X: -1920, Y: 0, W: 1920, H: 1040}}
	if len(got) != len(want) {
		t.Fatalf("workAreasFrom = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("workAreasFrom[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestReapplyPassiveAlpha_OnlyWhenPassive(t *testing.T) {
	var calls []uintptr
	s := &OverlaySurface{}
	set := func(a uintptr) { calls = append(calls, a) }

	s.reapplyAlpha(set)
	if len(calls) != 0 {
		t.Fatalf("not passive: alpha calls = %v, want none", calls)
	}

	s.passive.Store(true)
	s.reapplyAlpha(set)
	if len(calls) != 1 || calls[0] != overlayAlpha {
		t.Fatalf("passive: alpha calls = %v, want [%d]", calls, overlayAlpha)
	}
}

func TestReapplyPassiveAlpha_UndoesFadeIfLeftPassiveMeanwhile(t *testing.T) {
	var calls []uintptr
	s := &OverlaySurface{}
	s.passive.Store(true)
	s.reapplyAlpha(func(a uintptr) {
		calls = append(calls, a)
		// ApplyInteractive races in between the flag check and the fade.
		s.passive.Store(false)
	})
	if len(calls) != 2 || calls[0] != overlayAlpha || calls[1] != 255 {
		t.Fatalf("alpha calls = %v, want [%d 255]", calls, overlayAlpha)
	}
}
