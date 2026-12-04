package core

const doubleTapWindowMS = 400

type DoubleTapEvent struct {
	Target       bool
	Modifier     bool
	Down         bool
	MatchMods    bool
	Milliseconds uint32
}

type DoubleTapDetector struct {
	held    bool
	waiting bool
	firstAt uint32
}

// Observe reports whether the event starts a new pair or completes one.
func (d *DoubleTapDetector) Observe(event DoubleTapEvent) (started, fired bool) {
	if !event.MatchMods || (event.Down && !event.Target && !event.Modifier) {
		d.waiting = false
	}
	if !event.Target {
		return false, false
	}
	if !event.Down {
		d.held = false
		return false, false
	}
	if d.held {
		return false, false
	}
	d.held = true
	if !event.MatchMods {
		return false, false
	}
	if d.waiting && event.Milliseconds-d.firstAt <= doubleTapWindowMS {
		d.waiting = false
		return false, true
	}
	d.waiting, d.firstAt = true, event.Milliseconds
	return true, false
}
