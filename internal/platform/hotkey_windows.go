//go:build windows && !server

package platform

import (
	"fmt"
	"strings"
	"sync"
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
	transMsgProc      = hkUser32.NewProc("TranslateMessage")
	dispMsgProc       = hkUser32.NewProc("DispatchMessageW")
)

// WindowsHotkeyManager implements HotkeyManager via RegisterHotKey.
type WindowsHotkeyManager struct {
	mu       sync.Mutex
	id       int32
	callback func()
}

// Global hotkey registry shared across all managers.
var (
	hkMu      sync.Mutex
	hkPumpMu  sync.Mutex
	pumpOn    bool
	hkCBs     = map[int32]func(){}
	hkNextID  int32 = 1
)

// Register registers a global hotkey.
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

	h.id = hkNextID
	hkNextID++
	h.callback = callback

	ret, _, _ := regHotKeyProc.Call(0, uintptr(h.id), uintptr(mod), uintptr(vk))
	if ret == 0 {
		h.callback = nil
		return fmt.Errorf("platform: RegisterHotKey failed (mod=0x%x, vk=0x%x)", mod, vk)
	}

	hkMu.Lock()
	hkCBs[h.id] = callback
	hkMu.Unlock()

	hkPumpMu.Lock()
	if !pumpOn {
		pumpOn = true
		go runPump()
	}
	hkPumpMu.Unlock()

	return nil
}

// Unregister releases the hotkey.
func (h *WindowsHotkeyManager) Unregister() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.callback == nil {
		return fmt.Errorf("platform: no hotkey registered")
	}

	unregHotKeyProc.Call(0, uintptr(h.id))

	hkMu.Lock()
	delete(hkCBs, h.id)
	hkMu.Unlock()

	h.callback = nil
	return nil
}

// runPump runs a GetMessage loop on the calling goroutine.
func runPump() {
	var m msg
	for {
		ret, _, _ := getMsgProc.Call(
			uintptr(unsafe.Pointer(&m)),
			0, 0, 0,
		)
		if ret == 0 || int(ret) == -1 {
			return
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
