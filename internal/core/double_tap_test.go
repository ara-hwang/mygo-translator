package core

import "testing"

func TestDoubleTapDetector(t *testing.T) {
	press := func(at uint32) DoubleTapEvent {
		return DoubleTapEvent{Target: true, Down: true, MatchMods: true, Milliseconds: at}
	}
	up := DoubleTapEvent{Target: true, MatchMods: true}
	for _, tc := range []struct {
		name   string
		events []DoubleTapEvent
		fires  int
	}{
		{"single", []DoubleTapEvent{press(0), up}, 0},
		{"window boundary", []DoubleTapEvent{press(0), up, press(400)}, 1},
		{"too slow starts a new pair", []DoubleTapEvent{press(0), up, press(401), up, press(450)}, 1},
		{"repeat is not a tap", []DoubleTapEvent{press(0), press(100), press(200)}, 0},
		{"repeat does not change first tap time", []DoubleTapEvent{press(0), press(390), up, press(401)}, 0},
		{"no overlapping pairs", []DoubleTapEvent{press(0), up, press(100), up, press(200)}, 1},
		{"other key interrupts", []DoubleTapEvent{press(0), up, {Down: true, MatchMods: true}, press(100)}, 0},
		{"modifier release interrupts", []DoubleTapEvent{press(0), up, {Modifier: true}, {Modifier: true, Down: true, MatchMods: true}, press(100)}, 0},
		{"wrong modifiers", []DoubleTapEvent{{Target: true, Down: true}, up, press(100)}, 0},
		{"timestamp wraps", []DoubleTapEvent{press(^uint32(0) - 5), up, press(5)}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var detector DoubleTapDetector
			count := 0
			for _, event := range tc.events {
				if _, fired := detector.Observe(event); fired {
					count++
				}
			}
			if count != tc.fires {
				t.Errorf("fired %d times, want %d", count, tc.fires)
			}
		})
	}
}
