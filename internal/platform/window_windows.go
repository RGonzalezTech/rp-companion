//go:build windows && !server

package platform

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	hWndTopmost   = ^uintptr(0) // HWND_TOPMOST
	hWndNoTopmost = ^uintptr(1) // HWND_NOTOPMOST
	swpNoMove     = 0x0002
	swpNoSize     = 0x0001
	swpShowWindow = 0x0040

	swShow         = 5    // SW_SHOW (SW_RESTORE lives in lifecycle_windows.go)
	vkMenu         = 0x12 // VK_MENU (Alt)
	keyEventfKeyUp = 0x0002
)

var (
	winUser32        = syscall.NewLazyDLL("user32.dll")
	setWindowPosProc = winUser32.NewProc("SetWindowPos")
	findWindowExProc = winUser32.NewProc("FindWindowExW")

	getForegroundWindowProc      = winUser32.NewProc("GetForegroundWindow")
	getAsyncKeyStateProc         = winUser32.NewProc("GetAsyncKeyState")
	getWindowThreadProcessIDProc = winUser32.NewProc("GetWindowThreadProcessId")
	attachThreadInputProc        = winUser32.NewProc("AttachThreadInput")
	bringWindowToTopProc         = winUser32.NewProc("BringWindowToTop")
	setActiveWindowProc          = winUser32.NewProc("SetActiveWindow")
	keybdEventProc               = winUser32.NewProc("keybd_event")
)

// AlwaysOnTop sets or removes the top-most window style for every
// WailsWebView window owned by this process, using SetWindowPos.
func AlwaysOnTop(app any, enabled bool) error {
	className, _ := syscall.UTF16PtrFromString("WailsWebView")

	insertAfter := hWndNoTopmost
	if enabled {
		insertAfter = hWndTopmost
	}
	flags := uintptr(swpNoMove | swpNoSize | swpShowWindow)

	var hwnd uintptr
	found := 0
	for {
		hwnd, _, _ = findWindowExProc.Call(0, hwnd, uintptr(unsafe.Pointer(className)), 0)
		if hwnd == 0 {
			break
		}
		found++
		ret, _, _ := setWindowPosProc.Call(
			hwnd,
			insertAfter,
			0, 0, 0, 0,
			flags,
		)
		if ret == 0 {
			return fmt.Errorf("platform: SetWindowPos failed for HWND 0x%x", hwnd)
		}
	}

	if found == 0 {
		return fmt.Errorf("platform: no WailsWebView windows found")
	}
	return nil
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
