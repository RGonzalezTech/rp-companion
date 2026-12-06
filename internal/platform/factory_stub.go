//go:build server || !windows

package platform

// NewLifecycleManager returns the stub implementation.
func NewLifecycleManager() LifecycleManager { return &StubLifecycleManager{} }

// NewTrayManager returns the stub implementation.
func NewTrayManager() TrayManager { return &StubTrayManager{} }

// NewClipboardManager returns the stub implementation.
func NewClipboardManager() ClipboardManager { return &StubClipboardManager{} }

// NewHotkeyManager returns the stub implementation.
func NewHotkeyManager() HotkeyManager { return &StubHotkeyManager{} }
