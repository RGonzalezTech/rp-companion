//go:build windows && !server

package platform

// NewLifecycleManager returns the Windows implementation.
func NewLifecycleManager() LifecycleManager { return &WindowsLifecycleManager{} }

// NewTrayManager returns the Windows implementation.
func NewTrayManager() TrayManager { return &WindowsTrayManager{} }

// NewClipboardManager returns the Windows implementation.
func NewClipboardManager() ClipboardManager { return &WindowsClipboardManager{} }

// NewHotkeyManager returns the Windows implementation.
func NewHotkeyManager() HotkeyManager { return &WindowsHotkeyManager{} }
