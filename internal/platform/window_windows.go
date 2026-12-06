//go:build windows && !server

package platform

import (
	"fmt"
	"syscall"
	"unsafe"
)

const (
	hWndTopmost   = ^uintptr(0) // HWND_TOPMOST
	hWndNoTopmost = ^uintptr(1) // HWND_NOTOPMOST
	swpNoMove     = 0x0002
	swpNoSize     = 0x0001
	swpShowWindow = 0x0040
)

var (
	winUser32        = syscall.NewLazyDLL("user32.dll")
	setWindowPosProc = winUser32.NewProc("SetWindowPos")
	findWindowExProc = winUser32.NewProc("FindWindowExW")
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
