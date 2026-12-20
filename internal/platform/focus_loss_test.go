package platform

import (
	"testing"
	"time"
)

func syncDispatch(f func()) { f() }

func TestForeignFocusLoss_CallsLostFocusWhenForegroundIsForeign(t *testing.T) {
	calls := 0
	h := foreignFocusLoss(func() uintptr { return 0x1234 }, func() { calls++ }, syncDispatch)
	h()
	if calls != 1 {
		t.Fatalf("LostFocus calls = %d, want 1", calls)
	}
}

// Focus moving to another of our windows (Settings, Character editor) or
// nowhere reports 0 and must not fade the overlay.
func TestForeignFocusLoss_IgnoresOwnOrNoForeground(t *testing.T) {
	calls := 0
	h := foreignFocusLoss(func() uintptr { return 0 }, func() { calls++ }, syncDispatch)
	h()
	if calls != 0 {
		t.Fatalf("LostFocus calls = %d, want 0", calls)
	}
}

// The handler runs on the Wails UI thread, so it must hand all work to the
// dispatcher and touch neither the foreground lookup nor the controller
// itself.
func TestForeignFocusLoss_DoesAllWorkInDispatch(t *testing.T) {
	fgCalls, lfCalls := 0, 0
	var queued []func()
	h := foreignFocusLoss(
		func() uintptr { fgCalls++; return 1 },
		func() { lfCalls++ },
		func(f func()) { queued = append(queued, f) },
	)
	h()
	if fgCalls != 0 || lfCalls != 0 {
		t.Fatalf("work ran before dispatch: foreground=%d lostFocus=%d", fgCalls, lfCalls)
	}
	if len(queued) != 1 {
		t.Fatalf("dispatched %d funcs, want 1", len(queued))
	}
	queued[0]()
	if fgCalls != 1 || lfCalls != 1 {
		t.Fatalf("after dispatch: foreground=%d lostFocus=%d, want 1/1", fgCalls, lfCalls)
	}
}

func TestForeignFocusLoss_ExportedDispatchesAsync(t *testing.T) {
	done := make(chan struct{})
	ForeignFocusLoss(func() uintptr { return 1 }, func() { close(done) })()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("LostFocus never ran")
	}
}
