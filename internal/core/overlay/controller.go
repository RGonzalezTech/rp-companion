package overlay

import (
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
)

// Controller is the overlay-mode state machine. It owns the state and the
// foreground window remembered at Summon, and drives a Surface.
//
// Transitions are serialised by mu, which is held across surface calls.
// State and Enabled read an atomic copy of the state and never take mu, so
// a surface call that blocks on the UI thread cannot deadlock a reader.
type Controller struct {
	mu      sync.Mutex // serialises transitions; held across surface calls
	surface Surface
	bounds  BoundsStore
	prevFG  uintptr // guarded by mu

	state atomic.Value // State; written under mu, read lock-free
}

// NewController returns a controller in StateOff.
func NewController(s Surface, b BoundsStore) *Controller {
	c := &Controller{surface: s, bounds: b}
	c.state.Store(StateOff)
	return c
}

// State returns the current overlay state. It never blocks on a transition.
func (c *Controller) State() State { return c.load() }

// Enabled reports whether overlay mode is on (passive or interactive).
func (c *Controller) Enabled() bool { return c.State() != StateOff }

// SetEnabled turns overlay mode on or off. Turning it on from off restores
// the saved bounds (clamped to the current monitors) and enters passive; if
// the surface cannot enter, it is exited again, the state stays off and the
// error is returned. Turning it off saves the bounds if interactive and
// exits; an Exit error is returned but the state still becomes off.
func (c *Controller) SetEnabled(on bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	cur := c.load()
	switch {
	case on && cur == StateOff:
		return c.enable()
	case !on && cur != StateOff:
		if cur == StateInteractive {
			c.saveBounds()
		}
		err := c.surface.Exit()
		c.prevFG = 0
		c.set(StateOff)
		if err != nil {
			return fmt.Errorf("overlay exit: %w", err)
		}
	}
	return nil
}

func (c *Controller) enable() error {
	if r, ok := c.bounds.OverlayBounds(); ok && r.W > 0 && r.H > 0 {
		c.surface.SetBounds(Clamp(r, c.surface.WorkAreas()))
	}
	if err := c.surface.Enter(); err != nil {
		c.abortEnable()
		return fmt.Errorf("overlay enter: %w", err)
	}
	c.surface.ShowNoActivate()
	if err := c.surface.ApplyPassive(); err != nil {
		c.abortEnable()
		return fmt.Errorf("overlay apply passive: %w", err)
	}
	c.set(StatePassive)
	return nil
}

func (c *Controller) abortEnable() {
	if err := c.surface.Exit(); err != nil {
		slog.Warn("overlay: exit after failed enable", "err", err)
	}
}

// Summon makes the overlay interactive. From passive it first remembers the
// foreground window so Dismiss can hand focus back; while interactive it
// only re-focuses and keeps the remembered window. Off: no-op.
func (c *Controller) Summon() {
	c.mu.Lock()
	defer c.mu.Unlock()

	switch c.load() {
	case StatePassive:
		c.prevFG = c.surface.ForegroundWindow()
		c.warn("apply interactive", c.surface.ApplyInteractive())
		c.set(StateInteractive)
	case StateInteractive:
		c.warn("apply interactive", c.surface.ApplyInteractive())
	}
}

// Dismiss returns an interactive overlay to passive and gives focus back to
// the window that was foreground at Summon. Otherwise a no-op.
func (c *Controller) Dismiss() { c.toPassive(true) }

// LostFocus returns an interactive overlay to passive without touching the
// foreground window (the user already clicked elsewhere). Otherwise a no-op.
func (c *Controller) LostFocus() { c.toPassive(false) }

func (c *Controller) toPassive(restore bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.load() != StateInteractive {
		return
	}
	c.saveBounds()
	c.warn("apply passive", c.surface.ApplyPassive())
	if restore && c.prevFG != 0 {
		c.warn("restore foreground", c.surface.RestoreForeground(c.prevFG))
	}
	c.prevFG = 0
	c.set(StatePassive)
}

// load reads the state without taking mu.
func (c *Controller) load() State { return c.state.Load().(State) }

// set stores s and then notifies the surface, so a listener calling State()
// sees s. Callers hold mu.
func (c *Controller) set(s State) {
	c.state.Store(s)
	c.surface.NotifyState(s)
}

func (c *Controller) saveBounds() {
	if err := c.bounds.SaveOverlayBounds(c.surface.Bounds()); err != nil {
		slog.Warn("overlay: save bounds", "err", err)
	}
}

func (c *Controller) warn(op string, err error) {
	if err != nil {
		slog.Warn("overlay: "+op, "err", err)
	}
}
