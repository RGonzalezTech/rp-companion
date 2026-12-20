package platform

// ForeignFocusLoss returns a callback for a window's WindowLostFocus event
// that calls lostFocus only when the foreground has really left the app.
// foreground must return 0 when there is no foreground window or it belongs
// to this process (OverlaySurface.ForegroundWindow does), so focus moving
// between our own windows (main, Settings, Character editor) or a WebView
// Tab-out is ignored.
//
// The callback runs on the Wails UI thread, so it does no work itself: the
// foreground check and lostFocus run on a new goroutine. The overlay
// controller holds its mutex across Wails calls that block on the UI thread,
// so calling it synchronously from here could deadlock.
//
// Register the same callback on every app window: losing focus from a child
// window (e.g. clicking Settings, then WoW) never reaches the main window.
func ForeignFocusLoss(foreground func() uintptr, lostFocus func()) func() {
	return foreignFocusLoss(foreground, lostFocus, func(f func()) { go f() })
}

func foreignFocusLoss(foreground func() uintptr, lostFocus func(), dispatch func(func())) func() {
	return func() {
		dispatch(func() {
			if foreground() != 0 {
				lostFocus()
			}
		})
	}
}
