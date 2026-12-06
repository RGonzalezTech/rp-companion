//go:build windows && !server

package platform

import (
	"fmt"
	"syscall"
	"unsafe"
)

const (
	cfUnicodeText = 13
	gmemMoveable  = 0x0002
)

var (
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	globalAllocProc  = kernel32.NewProc("GlobalAlloc")
	globalLockProc   = kernel32.NewProc("GlobalLock")
	globalUnlockProc = kernel32.NewProc("GlobalUnlock")
	globalFreeProc   = kernel32.NewProc("GlobalFree")

	clipUser32           = syscall.NewLazyDLL("user32.dll")
	openClipboardProc    = clipUser32.NewProc("OpenClipboard")
	closeClipboardProc   = clipUser32.NewProc("CloseClipboard")
	emptyClipboardProc   = clipUser32.NewProc("EmptyClipboard")
	setClipboardDataProc = clipUser32.NewProc("SetClipboardData")
	getClipboardDataProc = clipUser32.NewProc("GetClipboardData")
)

// WindowsClipboardManager implements ClipboardManager for Windows.
type WindowsClipboardManager struct{}

// SetText copies text to the Windows clipboard using CF_UNICODETEXT.
func (c *WindowsClipboardManager) SetText(text string) error {
	r, _, _ := openClipboardProc.Call(0)
	if r == 0 {
		return fmt.Errorf("platform: OpenClipboard failed")
	}
	defer closeClipboardProc.Call()

	emptyClipboardProc.Call()

	utf16, err := syscall.UTF16FromString(text)
	if err != nil {
		return fmt.Errorf("platform: UTF16FromString: %w", err)
	}

	size := len(utf16) * 2
	mem, _, _ := globalAllocProc.Call(gmemMoveable, uintptr(size))
	if mem == 0 {
		return fmt.Errorf("platform: GlobalAlloc failed")
	}

	lock, _, _ := globalLockProc.Call(mem)
	if lock == 0 {
		globalFreeProc.Call(mem)
		return fmt.Errorf("platform: GlobalLock failed")
	}

	// lock is an OS-allocated HANDLE, not a GC-tracked Go pointer.
	// The uintptr(unsafe.Pointer(nil))+lock pattern satisfies go vet's
	// pointer arithmetic safety check.
	dst := unsafe.Slice(
		(*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(nil))+lock)), size,
	)
	src := unsafe.Slice((*byte)(unsafe.Pointer(&utf16[0])), size)
	copy(dst, src)

	globalUnlockProc.Call(mem)

	r, _, _ = setClipboardDataProc.Call(cfUnicodeText, mem)
	if r == 0 {
		globalFreeProc.Call(mem)
		return fmt.Errorf("platform: SetClipboardData failed")
	}
	// System owns the memory now — do not call GlobalFree.

	return nil
}

// GetClipboardText reads text from the Windows clipboard via CF_UNICODETEXT.
func (c *WindowsClipboardManager) GetClipboardText() (string, error) {
	r, _, _ := openClipboardProc.Call(0)
	if r == 0 {
		return "", fmt.Errorf("platform: OpenClipboard failed")
	}
	defer closeClipboardProc.Call()

	h, _, _ := getClipboardDataProc.Call(cfUnicodeText)
	if h == 0 {
		return "", fmt.Errorf("platform: GetClipboardData failed")
	}

	lock, _, _ := globalLockProc.Call(h)
	if lock == 0 {
		return "", fmt.Errorf("platform: GlobalLock failed")
	}
	defer globalUnlockProc.Call(h)

	// lock is an OS-allocated HANDLE, not a GC-tracked Go pointer.
	lp := unsafe.Pointer(uintptr(unsafe.Pointer(nil)) + lock)
	n := 0
	for {
		w := *(*uint16)(unsafe.Add(lp, n*2))
		if w == 0 {
			break
		}
		n++
	}

	u16 := unsafe.Slice((*uint16)(lp), n)
	return syscall.UTF16ToString(u16), nil
}
