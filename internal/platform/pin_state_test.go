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
