//go:build windows && !server

package platform

import "testing"

type fakePinTarget struct{ calls []bool }

func (f *fakePinTarget) SetAlwaysOnTop(b bool) { f.calls = append(f.calls, b) }

func TestPinChildren_AppliesToEachTargetSkippingOthers(t *testing.T) {
	a, b := &fakePinTarget{}, &fakePinTarget{}
	var typedNil *fakePinTarget
	pinChildren(func() []any { return []any{a, nil, "not a window", typedNil, b} }, true)
	for i, f := range []*fakePinTarget{a, b} {
		if len(f.calls) != 1 || !f.calls[0] {
			t.Errorf("target %d calls = %v, want [true]", i, f.calls)
		}
	}
}

func TestPinChildren_NilLookupIsNoop(t *testing.T) {
	pinChildren(nil, true) // must not panic
}
