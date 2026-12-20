// Package overlay holds the overlay-mode state machine's types and pure
// geometry. It has no Wails or OS imports; the platform layer implements
// Surface.
package overlay

// State is the overlay mode state.
type State string

const (
	// StateOff means overlay mode is not active.
	StateOff State = "off"
	// StatePassive means faded and click-through over the game.
	StatePassive State = "passive"
	// StateInteractive means opaque, clickable and focused.
	StateInteractive State = "interactive"
)

// Rect is a rectangle in physical pixels.
type Rect struct{ X, Y, W, H int }

// Surface is the port the controller drives; the platform layer implements it.
type Surface interface {
	// ForegroundWindow returns the current foreground window handle, or 0
	// if there is none or it is one of ours.
	ForegroundWindow() uintptr
	// RestoreForeground gives focus back to h. A 0 or dead handle is a
	// no-op returning nil.
	RestoreForeground(h uintptr) error
	// Enter switches into overlay mode: frameless, holding top-most.
	Enter() error
	// Exit leaves overlay mode: opaque, clickable, framed, with the
	// user's pin restored.
	Exit() error
	// ApplyPassive fades the window and makes it click-through.
	ApplyPassive() error
	// ApplyInteractive makes the window opaque, clickable, foreground
	// and focuses input.
	ApplyInteractive() error
	// ShowNoActivate shows the window without stealing focus.
	ShowNoActivate()
	// Bounds returns the window's current bounds.
	Bounds() Rect
	// SetBounds moves and resizes the window.
	SetBounds(Rect)
	// WorkAreas returns every monitor's usable work area.
	WorkAreas() []Rect
	// NotifyState tells the frontend the new overlay state.
	NotifyState(State)
}

// BoundsStore persists the overlay window bounds.
type BoundsStore interface {
	// SaveOverlayBounds persists r as the overlay bounds.
	SaveOverlayBounds(Rect) error
	// OverlayBounds returns the saved bounds; false if none are saved.
	OverlayBounds() (Rect, bool)
}
