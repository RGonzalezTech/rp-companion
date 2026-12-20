package platform

import "testing"

func TestPinState_NoHold(t *testing.T) {
	var p pinState
	if got := p.setUser(true); !got {
		t.Fatal("setUser(true) without hold: want main top-most")
	}
	if got := p.setUser(false); got {
		t.Fatal("setUser(false) without hold: want main not top-most")
	}
}

func TestPinState_HoldKeepsMainTopWhenUserUnpins(t *testing.T) {
	var p pinState
	if got := p.setHold(true); !got {
		t.Fatal("setHold(true): want main top-most")
	}
	if got := p.setUser(false); !got {
		t.Fatal("user unpins while held: main must stay top-most")
	}
	if got := p.setHold(false); got {
		t.Fatal("hold released with user unpinned: main must drop top-most")
	}
}

func TestPinState_ReleaseRestoresUserPin(t *testing.T) {
	var p pinState
	p.setUser(true)
	if got := p.setHold(true); !got {
		t.Fatal("hold on with user pin: want top-most")
	}
	if got := p.setHold(false); !got {
		t.Fatal("hold released: main must return to user's pin (true)")
	}
}

// Child windows (Settings, Character editor) must stay above the top-most
// overlay, so they follow user || hold, not the user's pin alone (I1).
func TestPinState_ChildrenFollowUserOrHold(t *testing.T) {
	var p pinState
	if p.childrenTop() {
		t.Fatal("no pin, no hold: children must not be top-most")
	}
	p.setHold(true)
	if !p.childrenTop() {
		t.Fatal("hold on, user unpinned: children must be top-most")
	}
	p.setUser(true)
	p.setHold(false)
	if !p.childrenTop() {
		t.Fatal("hold released, user pinned: children must stay top-most")
	}
	p.setUser(false)
	if p.childrenTop() {
		t.Fatal("user unpins with no hold: children must drop top-most")
	}
}
