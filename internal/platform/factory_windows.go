//go:build windows && !server

package platform

// NewLifecycleManager returns the Windows implementation.
func NewLifecycleManager() LifecycleManager { return &WindowsLifecycleManager{} }

// NewTrayManager returns the Windows implementation.
func NewTrayManager() TrayManager { return &WindowsTrayManager{} }
