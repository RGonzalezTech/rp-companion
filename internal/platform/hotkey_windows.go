//go:build windows && !server

package platform

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"
)

// msg is the Windows MSG structure.
type msg struct {
	HWND    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

// point is a Windows POINT structure.
type point struct {
	X int32
	Y int32
}

// hkRegReq carries a hotkey registration to the pump goroutine.
type hkRegReq struct {
	id       int32
	mod      uint32
	vk       uint32
	callback func()
	resultCh chan error
}

// hkUnregReq carries a hotkey unregistration to the pump goroutine.
type hkUnregReq struct {
	id       int32
	resultCh chan error
}

const (
	modAlt   = 0x0001
	modCtrl  = 0x0002
	modShift = 0x0004
	modWin   = 0x0008
	wmHotkey = 0x0312
)

var (
	hkUser32          = syscall.NewLazyDLL("user32.dll")
	regHotKeyProc     = hkUser32.NewProc("RegisterHotKey")
	unregHotKeyProc   = hkUser32.NewProc("UnregisterHotKey")
	getMsgProc        = hkUser32.NewProc("GetMessageW")
	peekMsgProc       = hkUser32.NewProc("PeekMessageW")
	transMsgProc      = hkUser32.NewProc("TranslateMessage")
	dispMsgProc       = hkUser32.NewProc("DispatchMessageW")
	postThreadMsgProc = hkUser32.NewProc("PostThreadMessageW")

	hkKernel32             = syscall.NewLazyDLL("kernel32.dll")
	getCurrentThreadIDProc = hkKernel32.NewProc("GetCurrentThreadId")
)

// WindowsHotkeyManager implements HotkeyManager via RegisterHotKey.
type WindowsHotkeyManager struct {
	mu       sync.Mutex
	id       int32
	callback func()
}

// Global hotkey registry and pump state.
// The pump goroutine owns hkCBs; all reads and writes happen on the pump
// goroutine after the initial registration lands.
var (
	hkMu      sync.Mutex
	hkCBs     = map[int32]func(){}
	hkNextID  atomic.Int32

	hkRegCh    = make(chan hkRegReq, 10)
	hkUnregCh  = make(chan hkUnregReq, 10)
	hkPumpOnce sync.Once
	pumpReady  = make(chan struct{})
	pumpTID    atomic.Uint32
)

func init() {
	hkNextID.Store(1)
}

// Register registers a global hotkey. It sends the registration to the
// message-pump goroutine (which owns the OS thread), ensuring
// RegisterHotKey and the GetMessage loop run on the same thread so
// WM_HOTKEY messages are delivered correctly.
func (h *WindowsHotkeyManager) Register(modifiers string, key string, callback func()) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.callback != nil {
		return fmt.Errorf("platform: hotkey already registered; call Unregister first")
	}

	mod, err := parseMods(modifiers)
	if err != nil {
		return fmt.Errorf("platform: %w", err)
	}

	vk, err := parseVK(key)
	if err != nil {
		return fmt.Errorf("platform: %w", err)
	}

	// Start the pump on first use.
	hkPumpOnce.Do(func() { go runPump() })
	// Wait for the pump to lock its OS thread and create its message queue.
	<-pumpReady

	h.id = hkNextID.Add(1) - 1 // atomic fetch-and-increment
	h.callback = callback

	resultCh := make(chan error, 1)
	hkRegCh <- hkRegReq{id: h.id, mod: mod, vk: vk, callback: callback, resultCh: resultCh}

	// Wake the blocked GetMessage loop.
	if tid := pumpTID.Load(); tid != 0 {
		postThreadMsgProc.Call(uintptr(tid), 0, 0, 0) // WM_NULL
	}

	if err := <-resultCh; err != nil {
		h.callback = nil
		return err
	}
	return nil
}

// Unregister releases the hotkey via the pump goroutine.
func (h *WindowsHotkeyManager) Unregister() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.callback == nil {
		return fmt.Errorf("platform: no hotkey registered")
	}

	resultCh := make(chan error, 1)
	hkUnregCh <- hkUnregReq{id: h.id, resultCh: resultCh}

	// Wake the blocked GetMessage loop.
	if tid := pumpTID.Load(); tid != 0 {
		postThreadMsgProc.Call(uintptr(tid), 0, 0, 0)
	}

	if err := <-resultCh; err != nil {
		return err
	}

	h.callback = nil
	return nil
}

// runPump locks the calling goroutine to a single OS thread, then enters a
// message loop. Hotkey registrations and unregistrations are processed from
// channels so that RegisterHotKey / UnregisterHotKey and GetMessage all
// execute on the same thread — the only thread that receives WM_HOTKEY.
func runPump() {
	runtime.LockOSThread()

	var m msg

	// Create the thread's message queue by calling a USER function.
	peekMsgProc.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, 0) // PM_NOREMOVE

	// Record the thread ID so Register / Unregister can wake us.
	tid, _, _ := getCurrentThreadIDProc.Call()
	pumpTID.Store(uint32(tid))

	// Signal that the pump is ready to accept registrations.
	close(pumpReady)

	for {
		// Drain all pending registration / unregistration requests.
		drainHotkeyReqs()

		// Block until a message arrives.
		ret, _, _ := getMsgProc.Call(
			uintptr(unsafe.Pointer(&m)),
			0, 0, 0,
		)
		// ret == 0  → WM_QUIT
		// ret == -1 → error
		if ret == 0 || int(ret) == -1 {
			return
		}

		// WM_NULL (0) is posted by Register / Unregister to wake us.
		if m.Message == 0 {
			continue
		}

		if m.Message == wmHotkey {
			id := int32(m.WParam)
			hkMu.Lock()
			cb := hkCBs[id]
			hkMu.Unlock()
			if cb != nil {
				cb()
			}
		}

		transMsgProc.Call(uintptr(unsafe.Pointer(&m)))
		dispMsgProc.Call(uintptr(unsafe.Pointer(&m)))
	}
}

// drainHotkeyReqs processes any queued registration / unregistration
// requests without blocking. Called at the top of every pump iteration.
func drainHotkeyReqs() {
	for {
		select {
		case req := <-hkRegCh:
			ret, _, _ := regHotKeyProc.Call(0, uintptr(req.id), uintptr(req.mod), uintptr(req.vk))
			if ret == 0 {
				req.resultCh <- fmt.Errorf(
					"platform: RegisterHotKey failed (mod=0x%x, vk=0x%x)", req.mod, req.vk,
				)
			} else {
				hkMu.Lock()
				hkCBs[req.id] = req.callback
				hkMu.Unlock()
				req.resultCh <- nil
			}
		case req := <-hkUnregCh:
			unregHotKeyProc.Call(0, uintptr(req.id))
			hkMu.Lock()
			delete(hkCBs, req.id)
			hkMu.Unlock()
			req.resultCh <- nil
		default:
			return
		}
	}
}

// parseMods parses a "+"-joined modifier string into RegisterHotKey flags.
func parseMods(modifiers string) (uint32, error) {
	if strings.TrimSpace(modifiers) == "" {
		return 0, nil
	}
	var mod uint32
	parts := strings.Split(modifiers, "+")
	for _, p := range parts {
		switch strings.ToLower(strings.TrimSpace(p)) {
		case "ctrl", "control":
			mod |= modCtrl
		case "alt":
			mod |= modAlt
		case "shift":
			mod |= modShift
		case "win", "windows", "super":
			mod |= modWin
		default:
			return 0, fmt.Errorf("unknown modifier %q", p)
		}
	}
	return mod, nil
}

// parseVK converts a key name to a Windows virtual-key code.
func parseVK(key string) (uint32, error) {
	key = strings.TrimSpace(key)

	if len(key) == 1 {
		c := key[0]
		if c >= 'A' && c <= 'Z' {
			return uint32(c), nil
		}
		if c >= 'a' && c <= 'z' {
			return uint32(c - 32), nil
		}
		if c >= '0' && c <= '9' {
			return uint32(c), nil
		}
	}

	upper := strings.ToUpper(key)
	if strings.HasPrefix(upper, "F") {
		var num int
		if _, err := fmt.Sscanf(upper[1:], "%d", &num); err == nil && num >= 1 && num <= 24 {
			if num <= 12 {
				return 0x70 + uint32(num) - 1, nil
			}
			return 0x7C + uint32(num) - 13, nil
		}
		return 0, fmt.Errorf("unknown key %q", key)
	}

	switch upper {
	case "SPACE", " ":
		return 0x20, nil
	case "TAB":
		return 0x09, nil
	case "ENTER", "RETURN":
		return 0x0D, nil
	case "ESCAPE", "ESC":
		return 0x1B, nil
	case "BACKSPACE", "BACK":
		return 0x08, nil
	case "DELETE", "DEL":
		return 0x2E, nil
	case "INSERT", "INS":
		return 0x2D, nil
	case "HOME":
		return 0x24, nil
	case "END":
		return 0x23, nil
	case "PAGEUP", "PGUP":
		return 0x21, nil
	case "PAGEDOWN", "PGDN":
		return 0x22, nil
	case "UP":
		return 0x26, nil
	case "DOWN":
		return 0x28, nil
	case "LEFT":
		return 0x25, nil
	case "RIGHT":
		return 0x27, nil
	default:
		return 0, fmt.Errorf("unknown key %q", key)
	}
}
