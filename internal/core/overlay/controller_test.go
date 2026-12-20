package overlay

import (
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"
	"time"
)

// fakeSurface records every call in order. Errors and hooks are injectable.
type fakeSurface struct {
	mu     sync.Mutex
	calls  []string
	fg     uintptr
	bounds Rect
	areas  []Rect

	enterErr, exitErr, passiveErr, interactiveErr, restoreErr error

	onApplyInteractive func()
	onNotify           func()
}

func (f *fakeSurface) record(s string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, s)
}

func (f *fakeSurface) Calls() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}

func (f *fakeSurface) reset() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = nil
}

func (f *fakeSurface) ForegroundWindow() uintptr {
	f.record("ForegroundWindow")
	return f.fg
}

func (f *fakeSurface) RestoreForeground(h uintptr) error {
	f.record(fmt.Sprintf("RestoreForeground:%#x", h))
	return f.restoreErr
}

func (f *fakeSurface) Enter() error { f.record("Enter"); return f.enterErr }
func (f *fakeSurface) Exit() error  { f.record("Exit"); return f.exitErr }

func (f *fakeSurface) ApplyPassive() error { f.record("ApplyPassive"); return f.passiveErr }

func (f *fakeSurface) ApplyInteractive() error {
	f.record("ApplyInteractive")
	if f.onApplyInteractive != nil {
		f.onApplyInteractive()
	}
	return f.interactiveErr
}

func (f *fakeSurface) ShowNoActivate() { f.record("ShowNoActivate") }
func (f *fakeSurface) Bounds() Rect    { f.record("Bounds"); return f.bounds }

func (f *fakeSurface) SetBounds(r Rect) {
	f.record(fmt.Sprintf("SetBounds:%d,%d,%d,%d", r.X, r.Y, r.W, r.H))
}

func (f *fakeSurface) WorkAreas() []Rect { f.record("WorkAreas"); return f.areas }

func (f *fakeSurface) NotifyState(s State) {
	f.record("NotifyState:" + string(s))
	if f.onNotify != nil {
		f.onNotify()
	}
}

// fakeBounds is an in-memory BoundsStore.
type fakeBounds struct {
	r       Rect
	ok      bool
	saves   []Rect
	saveErr error
}

func (b *fakeBounds) SaveOverlayBounds(r Rect) error {
	b.saves = append(b.saves, r)
	if b.saveErr != nil {
		return b.saveErr
	}
	b.r, b.ok = r, true
	return nil
}

func (b *fakeBounds) OverlayBounds() (Rect, bool) { return b.r, b.ok }

// newInState builds a controller already in state st, with the surface's
// call log cleared.
func newInState(t *testing.T, st State, s *fakeSurface, b *fakeBounds) *Controller {
	t.Helper()
	c := NewController(s, b)
	switch st {
	case StateOff:
	case StatePassive:
		if err := c.SetEnabled(true); err != nil {
			t.Fatalf("SetEnabled(true): %v", err)
		}
	case StateInteractive:
		if err := c.SetEnabled(true); err != nil {
			t.Fatalf("SetEnabled(true): %v", err)
		}
		c.Summon()
	}
	if got := c.State(); got != st {
		t.Fatalf("setup state = %q, want %q", got, st)
	}
	s.reset()
	b.saves = nil
	return c
}

func TestController_Transitions(t *testing.T) {
	bounds := Rect{10, 20, 540, 480}
	tests := []struct {
		name      string
		from      State
		event     func(c *Controller)
		want      State
		wantCalls []string
		wantSaves int
	}{
		{"off SetEnabled(true)", StateOff, func(c *Controller) { _ = c.SetEnabled(true) }, StatePassive,
			[]string{"Enter", "ShowNoActivate", "ApplyPassive", "NotifyState:passive"}, 0},
		{"passive SetEnabled(true)", StatePassive, func(c *Controller) { _ = c.SetEnabled(true) }, StatePassive, nil, 0},
		{"interactive SetEnabled(true)", StateInteractive, func(c *Controller) { _ = c.SetEnabled(true) }, StateInteractive, nil, 0},
		{"interactive SetEnabled(false)", StateInteractive, func(c *Controller) { _ = c.SetEnabled(false) }, StateOff,
			[]string{"Bounds", "Exit", "NotifyState:off"}, 1},
		{"passive SetEnabled(false)", StatePassive, func(c *Controller) { _ = c.SetEnabled(false) }, StateOff,
			[]string{"Exit", "NotifyState:off"}, 0},
		{"off SetEnabled(false)", StateOff, func(c *Controller) { _ = c.SetEnabled(false) }, StateOff, nil, 0},
		{"passive Summon", StatePassive, (*Controller).Summon, StateInteractive,
			[]string{"ForegroundWindow", "ApplyInteractive", "NotifyState:interactive"}, 0},
		{"interactive Summon", StateInteractive, (*Controller).Summon, StateInteractive,
			[]string{"ApplyInteractive"}, 0},
		{"interactive Dismiss", StateInteractive, (*Controller).Dismiss, StatePassive,
			[]string{"Bounds", "ApplyPassive", "NotifyState:passive"}, 1},
		{"interactive LostFocus", StateInteractive, (*Controller).LostFocus, StatePassive,
			[]string{"Bounds", "ApplyPassive", "NotifyState:passive"}, 1},
		{"off Summon", StateOff, (*Controller).Summon, StateOff, nil, 0},
		{"off Dismiss", StateOff, (*Controller).Dismiss, StateOff, nil, 0},
		{"off LostFocus", StateOff, (*Controller).LostFocus, StateOff, nil, 0},
		{"passive Dismiss", StatePassive, (*Controller).Dismiss, StatePassive, nil, 0},
		{"passive LostFocus", StatePassive, (*Controller).LostFocus, StatePassive, nil, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := &fakeSurface{bounds: bounds, areas: []Rect{{0, 0, 1920, 1040}}}
			b := &fakeBounds{}
			c := newInState(t, tc.from, s, b)

			tc.event(c)

			if got := c.State(); got != tc.want {
				t.Errorf("State() = %q, want %q", got, tc.want)
			}
			if got := s.Calls(); !reflect.DeepEqual(got, tc.wantCalls) {
				t.Errorf("calls = %q, want %q", got, tc.wantCalls)
			}
			if len(b.saves) != tc.wantSaves {
				t.Errorf("saves = %v, want %d", b.saves, tc.wantSaves)
			}
			for _, r := range b.saves {
				if r != bounds {
					t.Errorf("saved %v, want %v", r, bounds)
				}
			}
		})
	}
}

func TestController_DismissRestoresRecordedForeground(t *testing.T) {
	s := &fakeSurface{fg: 0x1234}
	b := &fakeBounds{}
	c := newInState(t, StatePassive, s, b)
	c.Summon()
	s.reset()

	c.Dismiss()

	want := []string{"Bounds", "ApplyPassive", "RestoreForeground:0x1234", "NotifyState:passive"}
	if got := s.Calls(); !reflect.DeepEqual(got, want) {
		t.Errorf("calls = %q, want %q", got, want)
	}

	// prevFG is forgotten: a second round with fg=0 restores nothing.
	s.fg = 0
	c.Summon()
	s.reset()
	c.Dismiss()
	want = []string{"Bounds", "ApplyPassive", "NotifyState:passive"}
	if got := s.Calls(); !reflect.DeepEqual(got, want) {
		t.Errorf("second dismiss calls = %q, want %q", got, want)
	}
}

func TestController_DismissWhilePassiveDoesNothing(t *testing.T) {
	s := &fakeSurface{fg: 0x1234}
	b := &fakeBounds{}
	c := newInState(t, StatePassive, s, b)

	c.Dismiss()

	if got := s.Calls(); len(got) != 0 {
		t.Errorf("calls = %q, want none", got)
	}
	if len(b.saves) != 0 {
		t.Errorf("saves = %v, want none", b.saves)
	}
	if got := c.State(); got != StatePassive {
		t.Errorf("State() = %q, want passive", got)
	}
}

func TestController_LostFocusDoesNotRestoreForeground(t *testing.T) {
	s := &fakeSurface{fg: 0x1234}
	b := &fakeBounds{}
	c := newInState(t, StatePassive, s, b)
	c.Summon()
	s.reset()

	c.LostFocus()

	want := []string{"Bounds", "ApplyPassive", "NotifyState:passive"}
	if got := s.Calls(); !reflect.DeepEqual(got, want) {
		t.Errorf("calls = %q, want %q", got, want)
	}

	// LostFocus forgot prevFG: a later Summon with fg=0 then Dismiss restores nothing.
	s.fg = 0
	c.Summon()
	s.reset()
	c.Dismiss()
	want = []string{"Bounds", "ApplyPassive", "NotifyState:passive"}
	if got := s.Calls(); !reflect.DeepEqual(got, want) {
		t.Errorf("dismiss after LostFocus calls = %q, want %q", got, want)
	}
}

func TestController_SummonWhileInteractiveKeepsPrevFG(t *testing.T) {
	s := &fakeSurface{fg: 0x1234}
	b := &fakeBounds{}
	c := newInState(t, StatePassive, s, b)
	c.Summon()
	s.fg = 0
	c.Summon()
	s.reset()

	c.Dismiss()

	want := []string{"Bounds", "ApplyPassive", "RestoreForeground:0x1234", "NotifyState:passive"}
	if got := s.Calls(); !reflect.DeepEqual(got, want) {
		t.Errorf("calls = %q, want %q", got, want)
	}
}

func TestController_EnableRestoresClampedBounds(t *testing.T) {
	t.Run("saved bounds are clamped and applied", func(t *testing.T) {
		s := &fakeSurface{areas: []Rect{{0, 0, 1920, 1040}}}
		b := &fakeBounds{r: Rect{5000, 3000, 540, 480}, ok: true}
		c := NewController(s, b)

		if err := c.SetEnabled(true); err != nil {
			t.Fatalf("SetEnabled(true): %v", err)
		}

		want := []string{"WorkAreas", "SetBounds:1380,560,540,480", "Enter", "ShowNoActivate", "ApplyPassive", "NotifyState:passive"}
		if got := s.Calls(); !reflect.DeepEqual(got, want) {
			t.Errorf("calls = %q, want %q", got, want)
		}
	})
	t.Run("no saved bounds means no SetBounds", func(t *testing.T) {
		s := &fakeSurface{areas: []Rect{{0, 0, 1920, 1040}}}
		b := &fakeBounds{}
		c := NewController(s, b)

		if err := c.SetEnabled(true); err != nil {
			t.Fatalf("SetEnabled(true): %v", err)
		}

		want := []string{"Enter", "ShowNoActivate", "ApplyPassive", "NotifyState:passive"}
		if got := s.Calls(); !reflect.DeepEqual(got, want) {
			t.Errorf("calls = %q, want %q", got, want)
		}
	})
	t.Run("zero-size saved bounds means no SetBounds", func(t *testing.T) {
		s := &fakeSurface{areas: []Rect{{0, 0, 1920, 1040}}}
		b := &fakeBounds{r: Rect{10, 10, 0, 0}, ok: true}
		c := NewController(s, b)

		if err := c.SetEnabled(true); err != nil {
			t.Fatalf("SetEnabled(true): %v", err)
		}

		want := []string{"Enter", "ShowNoActivate", "ApplyPassive", "NotifyState:passive"}
		if got := s.Calls(); !reflect.DeepEqual(got, want) {
			t.Errorf("calls = %q, want %q", got, want)
		}
	})
}

func TestController_EnableFailureStaysOff(t *testing.T) {
	t.Run("ApplyPassive fails", func(t *testing.T) {
		boom := errors.New("boom")
		s := &fakeSurface{passiveErr: boom}
		c := NewController(s, &fakeBounds{})

		err := c.SetEnabled(true)

		if !errors.Is(err, boom) {
			t.Errorf("SetEnabled(true) err = %v, want %v", err, boom)
		}
		if got := c.State(); got != StateOff {
			t.Errorf("State() = %q, want off", got)
		}
		if c.Enabled() {
			t.Error("Enabled() = true, want false")
		}
		want := []string{"Enter", "ShowNoActivate", "ApplyPassive", "Exit"}
		if got := s.Calls(); !reflect.DeepEqual(got, want) {
			t.Errorf("calls = %q, want %q", got, want)
		}
	})
	t.Run("Enter fails", func(t *testing.T) {
		boom := errors.New("boom")
		s := &fakeSurface{enterErr: boom}
		c := NewController(s, &fakeBounds{})

		err := c.SetEnabled(true)

		if !errors.Is(err, boom) {
			t.Errorf("SetEnabled(true) err = %v, want %v", err, boom)
		}
		if got := c.State(); got != StateOff {
			t.Errorf("State() = %q, want off", got)
		}
		want := []string{"Enter", "Exit"}
		if got := s.Calls(); !reflect.DeepEqual(got, want) {
			t.Errorf("calls = %q, want %q", got, want)
		}
	})
}

func TestController_DisableExitFailureStillTurnsOff(t *testing.T) {
	boom := errors.New("boom")
	s := &fakeSurface{}
	c := newInState(t, StatePassive, s, &fakeBounds{})
	s.exitErr = boom

	err := c.SetEnabled(false)

	if !errors.Is(err, boom) {
		t.Errorf("SetEnabled(false) err = %v, want %v", err, boom)
	}
	if got := c.State(); got != StateOff {
		t.Errorf("State() = %q, want off", got)
	}
	want := []string{"Exit", "NotifyState:off"}
	if got := s.Calls(); !reflect.DeepEqual(got, want) {
		t.Errorf("calls = %q, want %q", got, want)
	}
}

func TestController_SaveFailureDoesNotStopDismiss(t *testing.T) {
	s := &fakeSurface{fg: 0x1234}
	b := &fakeBounds{saveErr: errors.New("disk full")}
	c := newInState(t, StateInteractive, s, b)

	c.Dismiss()

	if got := c.State(); got != StatePassive {
		t.Errorf("State() = %q, want passive", got)
	}
	want := []string{"Bounds", "ApplyPassive", "RestoreForeground:0x1234", "NotifyState:passive"}
	if got := s.Calls(); !reflect.DeepEqual(got, want) {
		t.Errorf("calls = %q, want %q", got, want)
	}
}

func TestController_EnabledTracksState(t *testing.T) {
	s := &fakeSurface{}
	c := NewController(s, &fakeBounds{})
	if c.Enabled() {
		t.Error("new controller Enabled() = true")
	}
	_ = c.SetEnabled(true)
	if !c.Enabled() {
		t.Error("after enable Enabled() = false")
	}
	c.Summon()
	if !c.Enabled() {
		t.Error("interactive Enabled() = false")
	}
	_ = c.SetEnabled(false)
	if c.Enabled() {
		t.Error("after disable Enabled() = true")
	}
}

func TestController_NotifyStateSeesNewState(t *testing.T) {
	s := &fakeSurface{}
	c := NewController(s, &fakeBounds{})
	var seen []State
	s.onNotify = func() { seen = append(seen, c.State()) }

	_ = c.SetEnabled(true)
	c.Summon()
	c.Dismiss()
	_ = c.SetEnabled(false)

	want := []State{StatePassive, StateInteractive, StatePassive, StateOff}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("State() seen in NotifyState = %q, want %q", seen, want)
	}
}

func TestController_SurfaceReentryDoesNotDeadlock(t *testing.T) {
	s := &fakeSurface{}
	c := NewController(s, &fakeBounds{})
	if err := c.SetEnabled(true); err != nil {
		t.Fatalf("SetEnabled(true): %v", err)
	}
	timedOut := false
	s.onApplyInteractive = func() {
		done := make(chan struct{})
		go func() {
			_ = c.State()
			_ = c.Enabled()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(time.Second):
			timedOut = true
		}
	}

	c.Summon()

	if timedOut {
		t.Fatal("State()/Enabled() blocked while a surface call held the transition lock")
	}
}
