//go:build windows && !server

package platform

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/RGonzalezTech/rp-companion/internal/core/overlay"
)

// overlayAlpha is the passive overlay opacity (0–255): about 43%.
const overlayAlpha = 110

const (
	gwlExStyle = ^uintptr(19) // GWL_EXSTYLE (-20)

	wsExTopmost    = 0x00000008
	wsExToolWindow = 0x00000080
	wsExAppWindow  = 0x00040000
	wsExLayered    = 0x00080000
	wsExNoActivate = 0x08000000

	lwaAlpha = 0x2

	swHide           = 0
	swShowNoActivate = 4

	swpNoSize     = 0x0001
	swpNoMove     = 0x0002
	swpNoActivate = 0x0010

	hwndTopmost   = ^uintptr(0) // HWND_TOPMOST (-1)
	hwndNoTopmost = ^uintptr(1) // HWND_NOTOPMOST (-2)

	taskbarExBits = wsExToolWindow | wsExAppWindow
)

// OverlaySurface implements overlay.Surface on Win32 + Wails v3: layered
// alpha, click-through via SetIgnoreMouseEvents, WS_EX_NOACTIVATE, frameless,
// tool window, and top-most through the WindowPinner's overlay hold.
//
// The overlay controller serializes calls to the overlay.Surface methods.
// The move/resize/DPI handlers registered by NewOverlaySurface run as Wails
// callbacks: they only read the atomic passive flag and make raw Win32 calls,
// never take mu and never touch the pinner.
type OverlaySurface struct {
	win    *application.WebviewWindow
	app    *application.App
	pinner *WindowPinner

	// passive is true while the window should be faded. Read lock-free by
	// the Wails window-event handlers.
	passive atomic.Bool

	mu sync.Mutex
	// savedTaskbarBits holds the original WS_EX_TOOLWINDOW|WS_EX_APPWINDOW
	// bits while toolApplied is true.
	savedTaskbarBits uintptr
	toolApplied      bool
}

var _ overlay.Surface = (*OverlaySurface)(nil)

// NewOverlaySurface builds the Windows overlay surface. win must be a non-nil
// *application.WebviewWindow and app a non-nil *application.App. pinner may
// be nil: the surface then sets the window's top-most state directly, still
// without activating it.
//
// It registers WindowDidMove, WindowDidResize and WindowDPIChanged handlers
// that re-apply the passive alpha, because Wails resets a layered window's
// alpha to 255 on any of them.
func NewOverlaySurface(win any, app any, pinner *WindowPinner) (*OverlaySurface, error) {
	w, ok := win.(*application.WebviewWindow)
	if !ok || w == nil {
		return nil, fmt.Errorf("platform: NewOverlaySurface needs *application.WebviewWindow, got %T", win)
	}
	a, ok := app.(*application.App)
	if !ok || a == nil {
		return nil, fmt.Errorf("platform: NewOverlaySurface needs *application.App, got %T", app)
	}
	s := &OverlaySurface{win: w, app: a, pinner: pinner}
	onGeometry := func(*application.WindowEvent) { s.reapplyAlpha(s.setAlpha) }
	w.OnWindowEvent(events.Common.WindowDidMove, onGeometry)
	w.OnWindowEvent(events.Common.WindowDidResize, onGeometry)
	w.OnWindowEvent(events.Common.WindowDPIChanged, onGeometry)
	return s, nil
}

// ForegroundWindow returns the foreground window, or 0 if there is none or
// it belongs to this process.
func (s *OverlaySurface) ForegroundWindow() uintptr {
	fg, _, _ := getForegroundWindowProc.Call()
	return foregroundIfForeign(fg, windowPID, currentPID())
}

// RestoreForeground hands the foreground back to h. A 0 or dead handle is a
// no-op. A plain SetForegroundWindow is tried first; if the foreground did
// not move, it retries with this thread's input attached to h's thread.
func (s *OverlaySurface) RestoreForeground(h uintptr) error {
	if h == 0 {
		return nil
	}
	if alive, _, _ := isWindowProc.Call(h); alive == 0 {
		return nil
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	setForegroundWindow.Call(h)
	if fg, _, _ := getForegroundWindowProc.Call(); fg == h {
		return nil
	}

	hTID, _, _ := getWindowThreadProcessIDProc.Call(h, 0)
	curTID, _, _ := getCurrentThreadIDProc.Call()
	if hTID != 0 && hTID != curTID {
		if attached, _, _ := attachThreadInputProc.Call(curTID, hTID, 1); attached != 0 {
			defer attachThreadInputProc.Call(curTID, hTID, 0)
		}
	}
	bringWindowToTopProc.Call(h)
	setForegroundWindow.Call(h)

	if fg, _, _ := getForegroundWindowProc.Call(); fg != h {
		return errors.New("platform: could not restore the foreground window")
	}
	return nil
}

// Enter switches into overlay mode: frameless, tool window (off the
// taskbar), holding top-most.
func (s *OverlaySurface) Enter() error {
	hwnd := s.hwnd()
	if hwnd == 0 {
		return errors.New("platform: window has no native handle")
	}
	s.win.SetFrameless(true)
	s.setToolWindow(hwnd, true)
	return s.hold(true)
}

// Exit leaves overlay mode: opaque, activatable, clickable, framed, back on
// the taskbar, with the user's pin restored.
func (s *OverlaySurface) Exit() error {
	s.passive.Store(false)
	hwnd := s.hwnd()
	if hwnd != 0 {
		setAlphaOn(hwnd, 255)
		setNoActivate(hwnd, false)
	}
	s.win.SetIgnoreMouseEvents(false)
	s.win.SetFrameless(false)
	if hwnd != 0 {
		s.setToolWindow(hwnd, false)
	}
	return s.hold(false)
}

// ApplyPassive fades the window, makes it click-through and non-activating,
// and holds it top-most. SetIgnoreMouseEvents alone leaves it opaque; the
// explicit alpha is what fades it.
func (s *OverlaySurface) ApplyPassive() error {
	hwnd := s.hwnd()
	if hwnd == 0 {
		return errors.New("platform: window has no native handle")
	}
	s.win.SetIgnoreMouseEvents(true)
	s.passive.Store(true)
	setAlphaOn(hwnd, overlayAlpha)
	setNoActivate(hwnd, true)
	return s.hold(true)
}

// ApplyInteractive makes the window opaque, activatable and clickable,
// brings it to the foreground, re-asserts top-most (tiling window managers
// drop WS_EX_TOPMOST on activation), focuses it and tells the frontend to
// focus the input. A BringToFront failure is returned after the remaining
// steps have run.
func (s *OverlaySurface) ApplyInteractive() error {
	s.passive.Store(false)
	hwnd := s.hwnd()
	if hwnd != 0 {
		setAlphaOn(hwnd, 255)
		setNoActivate(hwnd, false)
	}
	s.win.SetIgnoreMouseEvents(false)
	err := BringToFront(s.win)
	if hwnd != 0 {
		setTopmostNoActivate(hwnd, true)
	}
	s.win.Focus()
	s.app.Event.Emit(FocusInputEvent)
	return err
}

// ShowNoActivate shows the window without activating it.
func (s *OverlaySurface) ShowNoActivate() {
	if hwnd := s.hwnd(); hwnd != 0 {
		showWindow.Call(hwnd, swShowNoActivate)
	}
}

// Bounds returns the window's physical bounds.
func (s *OverlaySurface) Bounds() overlay.Rect {
	return toOverlayRect(s.win.PhysicalBounds())
}

// SetBounds moves and resizes the window in physical pixels. Wails resets
// the alpha to 255 here, so the passive alpha is re-applied when passive.
func (s *OverlaySurface) SetBounds(r overlay.Rect) {
	s.win.SetPhysicalBounds(toWailsRect(r))
	s.reapplyAlpha(s.setAlpha)
}

// WorkAreas returns every screen's physical work area.
func (s *OverlaySurface) WorkAreas() []overlay.Rect {
	return workAreasFrom(s.app.Screen.GetAll())
}

// NotifyState emits OverlayStateEvent with the state as its payload.
func (s *OverlaySurface) NotifyState(st overlay.State) {
	s.app.Event.Emit(OverlayStateEvent, string(st))
}

// hwnd returns the native window handle, or 0 before the window exists.
// NativeWindow only reads the stored handle, so it is safe on any thread.
func (s *OverlaySurface) hwnd() uintptr {
	if s.win == nil {
		return 0
	}
	return uintptr(s.win.NativeWindow())
}

// hold forces top-most on or releases it, through the pinner when there is
// one so the user's pin survives. Neither path activates the window.
func (s *OverlaySurface) hold(on bool) error {
	if s.pinner != nil {
		return s.pinner.SetOverlayHold(on)
	}
	if hwnd := s.hwnd(); hwnd != 0 {
		setTopmostNoActivate(hwnd, on)
		return nil
	}
	s.win.SetAlwaysOnTop(on)
	return nil
}

// setAlpha sets the window's layered alpha. Safe from any thread.
func (s *OverlaySurface) setAlpha(a uintptr) {
	if hwnd := s.hwnd(); hwnd != 0 {
		setAlphaOn(hwnd, a)
	}
}

// reapplyAlpha re-fades the window if it is passive. If the surface left
// passive between the check and the fade (ApplyInteractive/Exit racing a
// move event), the fade is undone so the window never stays faded while
// interactive. Takes no lock: it runs from Wails window-event callbacks.
func (s *OverlaySurface) reapplyAlpha(set func(alpha uintptr)) {
	if !s.passive.Load() {
		return
	}
	set(overlayAlpha)
	if !s.passive.Load() {
		set(255)
	}
}

// setToolWindow switches the window to a tool window (off the taskbar and
// Alt-Tab) or restores its original taskbar bits. The taskbar only notices
// an ex-style change on show, so a visible window is hidden and re-shown
// without activation around the change.
//
// The #41 spike only verified a tool window set at creation; this runtime
// toggle is on the manual checklist.
func (s *OverlaySurface) setToolWindow(hwnd uintptr, on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if on == s.toolApplied {
		return
	}
	cur, _, _ := getWindowLongPtrProc.Call(hwnd, gwlExStyle)
	var next uintptr
	if on {
		s.savedTaskbarBits = cur & taskbarExBits
		next = toolWindowExStyle(cur)
	} else {
		next = restoreTaskbarExStyle(cur, s.savedTaskbarBits)
	}
	s.toolApplied = on
	if next == cur {
		return
	}
	visible, _, _ := isWindowVisibleProc.Call(hwnd)
	if visible != 0 {
		showWindow.Call(hwnd, swHide)
	}
	setWindowLongPtrProc.Call(hwnd, gwlExStyle, next)
	if visible != 0 {
		showWindow.Call(hwnd, swShowNoActivate)
	}
}

// setTopmostNoActivate puts hwnd in (on) or out of (off) the top-most band
// without moving, resizing or activating it. Wails' SetAlwaysOnTop omits
// SWP_NOACTIVATE and so activates the window; the overlay paths use this
// instead. Safe from any thread.
func setTopmostNoActivate(hwnd uintptr, on bool) {
	after := hwndNoTopmost
	if on {
		after = hwndTopmost
	}
	setWindowPosProc.Call(hwnd, after, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)
}

// setAlphaOn sets hwnd's layered-window alpha. It never changes the style:
// a window that is not WS_EX_LAYERED is opaque already, and the passive path
// gets WS_EX_LAYERED from Wails' SetIgnoreMouseEvents(true) first. Safe from
// any thread, including Wails window-event callbacks.
func setAlphaOn(hwnd, alpha uintptr) {
	if ex, _, _ := getWindowLongPtrProc.Call(hwnd, gwlExStyle); ex&wsExLayered == 0 {
		return
	}
	setLayeredWindowAttributesProc.Call(hwnd, 0, alpha, lwaAlpha)
}

// setNoActivate sets or clears WS_EX_NOACTIVATE. No SWP_FRAMECHANGED is
// needed (#41 spike).
func setNoActivate(hwnd uintptr, on bool) {
	ex, _, _ := getWindowLongPtrProc.Call(hwnd, gwlExStyle)
	if next := noActivateExStyle(ex, on); next != ex {
		setWindowLongPtrProc.Call(hwnd, gwlExStyle, next)
	}
}

// noActivateExStyle returns ex with WS_EX_NOACTIVATE set or cleared.
func noActivateExStyle(ex uintptr, on bool) uintptr {
	if on {
		return ex | wsExNoActivate
	}
	return ex &^ wsExNoActivate
}

// toolWindowExStyle returns ex as a tool window: WS_EX_TOOLWINDOW set,
// WS_EX_APPWINDOW cleared.
func toolWindowExStyle(ex uintptr) uintptr {
	return ex&^wsExAppWindow | wsExToolWindow
}

// restoreTaskbarExStyle puts back the saved WS_EX_TOOLWINDOW|WS_EX_APPWINDOW
// bits and keeps every other bit of cur.
func restoreTaskbarExStyle(cur, saved uintptr) uintptr {
	return cur&^taskbarExBits | saved&taskbarExBits
}

// isOwnProcess reports whether pid is this process. An unknown pid (0) is
// never ours.
func isOwnProcess(pid, ourPID uint32) bool {
	return pid != 0 && pid == ourPID
}

// foregroundIfForeign returns h, or 0 if h is 0 or belongs to ourPID.
func foregroundIfForeign(h uintptr, pidOf func(uintptr) uint32, ourPID uint32) uintptr {
	if h == 0 || isOwnProcess(pidOf(h), ourPID) {
		return 0
	}
	return h
}

// windowPID returns the process ID that owns h, or 0.
func windowPID(h uintptr) uint32 {
	var pid uint32
	getWindowThreadProcessIDProc.Call(h, uintptr(unsafe.Pointer(&pid)))
	return pid
}

// currentPID returns this process's ID.
func currentPID() uint32 {
	pid, _, _ := getCurrentProcessIDProc.Call()
	return uint32(pid)
}

func toWailsRect(r overlay.Rect) application.Rect {
	return application.Rect{X: r.X, Y: r.Y, Width: r.W, Height: r.H}
}

func toOverlayRect(r application.Rect) overlay.Rect {
	return overlay.Rect{X: r.X, Y: r.Y, W: r.Width, H: r.Height}
}

// workAreasFrom returns each non-nil screen's physical work area.
func workAreasFrom(screens []*application.Screen) []overlay.Rect {
	var out []overlay.Rect
	for _, sc := range screens {
		if sc == nil {
			continue
		}
		out = append(out, toOverlayRect(sc.PhysicalWorkArea))
	}
	return out
}
