package platform

import (
	"fmt"
	"sync"
)

// HotkeyBinder owns the single global "summon" hotkey and lets it be
// changed at runtime. Safe for concurrent use.
type HotkeyBinder struct {
	mgr      HotkeyManager
	callback func()

	mu      sync.Mutex
	current string
}

// NewHotkeyBinder returns a binder that registers hotkeys on mgr and invokes
// callback when one fires. No hotkey is bound until Bind is called.
func NewHotkeyBinder(mgr HotkeyManager, callback func()) *HotkeyBinder {
	return &HotkeyBinder{mgr: mgr, callback: callback}
}

// Bind parses combo and makes it the active hotkey. An invalid combo leaves
// the current binding untouched. If the new hotkey cannot be registered, the
// previous one (if any) is restored so the user keeps a working hotkey.
func (b *HotkeyBinder) Bind(combo string) error {
	mods, key, err := ParseHotkey(combo)
	if err != nil {
		return err
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	if combo == b.current {
		return nil
	}

	prev := b.current
	if prev != "" {
		// The Windows manager rejects Register without an Unregister in
		// between, so always release first. The error is irrelevant: we are
		// replacing the binding either way.
		_ = b.mgr.Unregister()
		b.current = ""
	}

	if err := b.mgr.Register(mods, key, b.callback); err != nil {
		if prev != "" {
			b.restore(prev)
		}
		return fmt.Errorf("hotkey %q could not be registered (it may be in use by another app): %w", combo, err)
	}
	b.current = combo
	return nil
}

// restore re-registers a previously active combo after a failed rebind.
// Must be called with b.mu held.
func (b *HotkeyBinder) restore(prev string) {
	mods, key, err := ParseHotkey(prev)
	if err != nil {
		return
	}
	_ = b.mgr.Unregister()
	if b.mgr.Register(mods, key, b.callback) == nil {
		b.current = prev
	}
}

// Current returns the active hotkey combo, or "" if none is bound.
func (b *HotkeyBinder) Current() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.current
}
