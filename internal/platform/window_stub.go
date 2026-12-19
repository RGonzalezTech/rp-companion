//go:build server || !windows

package platform

// AlwaysOnTop is a no-op on server / non-Windows builds.
func AlwaysOnTop(app any, enabled bool) error { return nil }

// BringToFront is a no-op on server / non-Windows builds.
func BringToFront(win any) error { return nil }
