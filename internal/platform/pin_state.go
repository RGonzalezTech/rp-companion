package platform

// pinState tracks the user's saved pin and the overlay hold separately, so
// the main window can be forced top-most while overlay mode is on without
// losing what the user asked for. It is not goroutine-safe; WindowPinner
// guards it with a mutex.
type pinState struct{ user, hold bool }

// setUser records the user's pin and returns whether the main window should
// be top-most.
func (p *pinState) setUser(on bool) (mainTop bool) {
	p.user = on
	return p.user || p.hold
}

// setHold records the overlay hold and returns whether the main window
// should be top-most.
func (p *pinState) setHold(on bool) (mainTop bool) {
	p.hold = on
	return p.user || p.hold
}

// childrenTop reports whether child windows (Settings, Character editor)
// should be top-most. They follow user || hold so they never open or sit
// behind the top-most overlay.
func (p *pinState) childrenTop() bool {
	return p.user || p.hold
}
