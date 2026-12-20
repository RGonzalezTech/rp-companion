//go:build windows && !server

package platform

import (
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"sync"
	"syscall"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	swShow         = 5    // SW_SHOW (SW_RESTORE lives in lifecycle_windows.go)
	vkMenu         = 0x12 // VK_MENU (Alt)
	keyEventfKeyUp = 0x0002
)

var (
	winUser32 = syscall.NewLazyDLL("user32.dll")

	getForegroundWindowProc      = winUser32.NewProc("GetForegroundWindow")
	getAsyncKeyStateProc         = winUser32.NewProc("GetAsyncKeyState")
	getWindowThreadProcessIDProc = winUser32.NewProc("GetWindowThreadProcessId")
	attachThreadInputProc        = winUser32.NewProc("AttachThreadInput")
	bringWindowToTopProc         = winUser32.NewProc("BringWindowToTop")
	setActiveWindowProc          = winUser32.NewProc("SetActiveWindow")
	keybdEventProc               = winUser32.NewProc("keybd_event")

	// Overlay surface (overlay_windows.go).
	isWindowProc                   = winUser32.NewProc("IsWindow")
	isWindowVisibleProc            = winUser32.NewProc("IsWindowVisible")
	setLayeredWindowAttributesProc = winUser32.NewProc("SetLayeredWindowAttributes")
	getWindowLongPtrProc           = winUser32.NewProc("GetWindowLongPtrW")
	setWindowLongPtrProc           = winUser32.NewProc("SetWindowLongPtrW")
	setWindowPosProc               = winUser32.NewProc("SetWindowPos")
	getCurrentProcessIDProc        = kernel32.NewProc("GetCurrentProcessId") // kernel32: clipboard_windows.go
)

// WindowPinner toggles the top-most state of the main window and, via an
// injected lookup, any open child windows (Settings, Character editor).
type WindowPinner struct {
	win      *application.WebviewWindow
	children func() []any

	mu    sync.Mutex
	state pinState
}

// NewWindowPinner wraps the main window. win must be a non-nil
// *application.WebviewWindow. children returns the currently open child
// windows (each something with SetAlwaysOnTop(bool), e.g. application.Window;
// nil entries are skipped). A nil children lookup is allowed and means
// main-window-only pinning.
func NewWindowPinner(win any, children func() []any) (*WindowPinner, error) {
	w, ok := win.(*application.WebviewWindow)
	if !ok || w == nil {
		return nil, fmt.Errorf("platform: NewWindowPinner needs *application.WebviewWindow, got %T", win)
	}
	return &WindowPinner{win: w, children: children}, nil
}

// SetAlwaysOnTop records the user's pin. The main window and the child
// windows are top-most if the user pinned them or an overlay hold is active.
// The main window goes through Wails (which activates it, as before overlay
// mode existed); children use the no-activate path (see pinChildren). Wails
// dispatches to the main thread itself and returns no error.
//
// The mutex is held across the state update and the window calls so
// concurrent pin/hold changes reach the windows in the same order as the
// state updates. Wails calls block on the UI thread, so this must not be
// called synchronously from a UI-thread (Wails main thread) callback.
func (p *WindowPinner) SetAlwaysOnTop(enabled bool) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.win.SetAlwaysOnTop(p.state.setUser(enabled))
	pinChildren(p.children, p.state.childrenTop())
	return nil
}

// SetOverlayHold forces the main window and the child windows top-most while
// on, regardless of the user's pin, and restores the user's pin when
// released. It never activates a window: the main window gets a raw
// SetWindowPos with SWP_NOACTIVATE (Wails' SetAlwaysOnTop activates, which
// would steal focus from WoW or Settings every time overlay mode toggles or
// goes passive). Serialized with SetAlwaysOnTop under one lock; like it, it
// must not be called synchronously from a UI-thread (Wails main thread)
// callback.
func (p *WindowPinner) SetOverlayHold(on bool) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	mainTop := p.state.setHold(on)
	if hwnd := uintptr(p.win.NativeWindow()); hwnd != 0 {
		setTopmostNoActivate(hwnd, mainTop)
	} else {
		// No native window yet: record the option so Wails applies it at
		// creation.
		p.win.SetAlwaysOnTop(mainTop)
	}
	pinChildren(p.children, p.state.childrenTop())
	return nil
}

// pinTarget is satisfied by application.Window (return value ignored via
// the adapter below) and by test fakes.
type pinTarget interface{ SetAlwaysOnTop(bool) }

// pinChildren applies enabled to every window the lookup returns, skipping
// nil values and values that can't be pinned. A nil lookup is a no-op.
// Webview windows with a native handle get the raw no-activate top-most call
// so re-pinning a child never activates it; anything else falls back to its
// SetAlwaysOnTop.
func pinChildren(children func() []any, enabled bool) {
	if children == nil {
		return
	}
	for _, c := range children() {
		if c == nil {
			continue
		}
		if v := reflect.ValueOf(c); v.Kind() == reflect.Ptr && v.IsNil() {
			continue
		}
		switch t := c.(type) {
		case *application.WebviewWindow:
			if hwnd := uintptr(t.NativeWindow()); hwnd != 0 {
				setTopmostNoActivate(hwnd, enabled)
			} else {
				t.SetAlwaysOnTop(enabled)
			}
		case pinTarget:
			t.SetAlwaysOnTop(enabled)
		case interface{ SetAlwaysOnTop(bool) application.Window }:
			t.SetAlwaysOnTop(enabled)
		}
	}
}

// BringToFront restores (if minimised), shows, raises and activates the
// given window, working around Windows' foreground-lock rules.
// win must be *application.WebviewWindow on Windows; stubs accept anything
// and return nil.
//
// It temporarily attaches the calling thread's input queue to the current
// foreground window's thread so SetForegroundWindow is honoured, and falls
// back to a synthetic Alt tap (which lifts the foreground lock) if that
// still fails. IsIconic, ShowWindow and SetForegroundWindow reuse the procs
// declared in lifecycle_windows.go.
//
// It may run off the Wails main thread (e.g. on the global-hotkey
// message-pump thread): NativeWindow only reads the stored HWND and these
// user32 calls accept a window owned by another thread. The goroutine is
// pinned to its OS thread for the duration so the attach/detach pair uses
// the same thread ID (LockOSThread nests, so a caller already locked to its
// thread stays locked).
func BringToFront(win any) error {
	w, ok := win.(*application.WebviewWindow)
	if !ok || w == nil {
		return fmt.Errorf("platform: BringToFront needs *application.WebviewWindow, got %T", win)
	}
	hwnd := uintptr(w.NativeWindow())
	if hwnd == 0 {
		return errors.New("platform: window has no native handle")
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if iconic, _, _ := isIconicProc.Call(hwnd); iconic != 0 {
		showWindow.Call(hwnd, SW_RESTORE)
	} else {
		showWindow.Call(hwnd, swShow)
	}

	fg, _, _ := getForegroundWindowProc.Call()
	if fg == hwnd {
		return nil
	}

	if fg != 0 {
		fgTID, _, _ := getWindowThreadProcessIDProc.Call(fg, 0)
		curTID, _, _ := getCurrentThreadIDProc.Call()
		if fgTID != 0 && fgTID != curTID {
			if attached, _, _ := attachThreadInputProc.Call(curTID, fgTID, 1); attached != 0 {
				defer attachThreadInputProc.Call(curTID, fgTID, 0)
			}
		}
	}

	bringWindowToTopProc.Call(hwnd)
	setForegroundWindow.Call(hwnd)
	// Best-effort: SetActiveWindow is a no-op when hwnd belongs to another
	// thread's input queue that is not attached to ours.
	setActiveWindowProc.Call(hwnd)

	if fg, _, _ := getForegroundWindowProc.Call(); fg != hwnd {
		// Fallback: a synthetic Alt tap counts as recent input for this
		// process, which lifts the foreground lock for the next call.
		// Skip it while Alt is physically held (e.g. the user pressed an
		// Alt+… hotkey): the injected key-up would release the user's Alt
		// mid-chord and could open the target app's menu bar.
		if state, _, _ := getAsyncKeyStateProc.Call(vkMenu); state&0x8000 == 0 {
			keybdEventProc.Call(vkMenu, 0, 0, 0)
			keybdEventProc.Call(vkMenu, 0, keyEventfKeyUp, 0)
		}
		setForegroundWindow.Call(hwnd)
	}

	if fg, _, _ := getForegroundWindowProc.Call(); fg != hwnd {
		return errors.New("platform: window could not be brought to the foreground")
	}
	return nil
}
