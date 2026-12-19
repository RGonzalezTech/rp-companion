package platform

import (
	"errors"
	"strings"
	"sync"
	"testing"
)

type fakeHotkeyManager struct {
	mu       sync.Mutex
	calls    []string
	failKeys map[string]bool
	cbs      []func()
}

func (f *fakeHotkeyManager) Register(modifiers, key string, cb func()) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, "register:"+modifiers+"+"+key)
	f.cbs = append(f.cbs, cb)
	if f.failKeys[key] {
		return errors.New("already registered")
	}
	return nil
}

func (f *fakeHotkeyManager) Unregister() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, "unregister")
	return nil
}

func (f *fakeHotkeyManager) snapshot() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}

func equalCalls(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestHotkeyBinder_FirstBind(t *testing.T) {
	m := &fakeHotkeyManager{}
	b := NewHotkeyBinder(m, func() {})
	if err := b.Bind("Ctrl+Shift+T"); err != nil {
		t.Fatal(err)
	}
	if b.Current() != "Ctrl+Shift+T" {
		t.Errorf("Current = %q", b.Current())
	}
	if got := m.snapshot(); !equalCalls(got, []string{"register:Ctrl+Shift+T"}) {
		t.Errorf("calls = %v", got)
	}
}

func TestHotkeyBinder_RebindUnregistersOldThenRegistersNew(t *testing.T) {
	m := &fakeHotkeyManager{}
	b := NewHotkeyBinder(m, func() {})
	_ = b.Bind("Ctrl+Shift+T")
	if err := b.Bind("Alt+F5"); err != nil {
		t.Fatal(err)
	}
	want := []string{"register:Ctrl+Shift+T", "unregister", "register:Alt+F5"}
	if got := m.snapshot(); !equalCalls(got, want) {
		t.Errorf("calls = %v, want %v", got, want)
	}
	if b.Current() != "Alt+F5" {
		t.Errorf("Current = %q", b.Current())
	}
}

func TestHotkeyBinder_SameComboIsNoop(t *testing.T) {
	m := &fakeHotkeyManager{}
	b := NewHotkeyBinder(m, func() {})
	_ = b.Bind("Ctrl+Shift+T")
	if err := b.Bind("Ctrl+Shift+T"); err != nil {
		t.Fatal(err)
	}
	if got := m.snapshot(); len(got) != 1 {
		t.Errorf("calls = %v, want only the first register", got)
	}
}

func TestHotkeyBinder_InvalidComboLeavesStateAndMakesNoCalls(t *testing.T) {
	m := &fakeHotkeyManager{}
	b := NewHotkeyBinder(m, func() {})
	_ = b.Bind("Ctrl+Shift+T")
	if err := b.Bind("Ctrl+!"); err == nil {
		t.Fatal("expected error")
	}
	if b.Current() != "Ctrl+Shift+T" {
		t.Errorf("Current = %q", b.Current())
	}
	if got := m.snapshot(); len(got) != 1 {
		t.Errorf("calls = %v, want only the first register", got)
	}
}

func TestHotkeyBinder_FailedRegisterRollsBack(t *testing.T) {
	m := &fakeHotkeyManager{failKeys: map[string]bool{"F5": true}}
	b := NewHotkeyBinder(m, func() {})
	_ = b.Bind("Ctrl+Shift+T")
	err := b.Bind("Alt+F5")
	if err == nil || !strings.Contains(err.Error(), "could not be registered") {
		t.Fatalf("err = %v", err)
	}
	if b.Current() != "Ctrl+Shift+T" {
		t.Errorf("Current = %q", b.Current())
	}
	want := []string{"register:Ctrl+Shift+T", "unregister", "register:Alt+F5", "unregister", "register:Ctrl+Shift+T"}
	if got := m.snapshot(); !equalCalls(got, want) {
		t.Errorf("calls = %v, want %v", got, want)
	}
}

func TestHotkeyBinder_FailedFirstBindLeavesEmpty(t *testing.T) {
	m := &fakeHotkeyManager{failKeys: map[string]bool{"T": true}}
	b := NewHotkeyBinder(m, func() {})
	if err := b.Bind("Ctrl+Shift+T"); err == nil {
		t.Fatal("expected error")
	}
	if b.Current() != "" {
		t.Errorf("Current = %q", b.Current())
	}
	if got := m.snapshot(); !equalCalls(got, []string{"register:Ctrl+Shift+T"}) {
		t.Errorf("calls = %v", got)
	}
}

func TestHotkeyBinder_PassesBinderCallback(t *testing.T) {
	m := &fakeHotkeyManager{}
	n := 0
	b := NewHotkeyBinder(m, func() { n++ })
	_ = b.Bind("Ctrl+Shift+T")
	if len(m.cbs) != 1 {
		t.Fatalf("callbacks = %d", len(m.cbs))
	}
	m.cbs[0]()
	if n != 1 {
		t.Errorf("callback not invoked, n = %d", n)
	}
}

func TestHotkeyBinder_ConcurrentBind(t *testing.T) {
	m := &fakeHotkeyManager{}
	b := NewHotkeyBinder(m, func() {})
	combos := []string{"Ctrl+Shift+T", "Alt+F5", "Ctrl+Alt+K", "Ctrl+Win+Space"}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_ = b.Bind(combos[i%len(combos)])
			_ = b.Current()
		}(i)
	}
	wg.Wait()
	cur := b.Current()
	ok := false
	for _, c := range combos {
		ok = ok || c == cur
	}
	if !ok {
		t.Errorf("Current = %q, not one of the combos", cur)
	}
}

func TestHotkeyBinder_FailedRegisterAndFailedRestore(t *testing.T) {
	m := &fakeHotkeyManager{}
	b := NewHotkeyBinder(m, func() {})
	if err := b.Bind("Ctrl+Shift+T"); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	m.failKeys = map[string]bool{"F5": true, "T": true}
	m.mu.Unlock()

	err := b.Bind("Alt+F5")
	if err == nil {
		t.Fatal("expected error")
	}
	msg := err.Error()
	if !strings.Contains(msg, `"Alt+F5" could not be registered`) {
		t.Errorf("err = %q, want mention of the new combo", msg)
	}
	if !strings.Contains(msg, `previous hotkey "Ctrl+Shift+T" could not be restored`) {
		t.Errorf("err = %q, want mention of the unrestored previous combo", msg)
	}
	if b.Current() != "" {
		t.Errorf("Current = %q, want empty", b.Current())
	}
}
