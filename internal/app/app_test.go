package app

import (
	"slices"
	"testing"
)

type relaunchWindowSpy struct {
	calls []string
}

func (w *relaunchWindowSpy) Show()    { w.calls = append(w.calls, "show") }
func (w *relaunchWindowSpy) Restore() { w.calls = append(w.calls, "restore") }
func (w *relaunchWindowSpy) Focus()   { w.calls = append(w.calls, "focus") }

func TestActivateRelaunchedWindowShowsHiddenWindowBeforeRestoring(t *testing.T) {
	win := &relaunchWindowSpy{}
	activateRelaunchedWindow(win)
	if want := []string{"show", "restore", "focus"}; !slices.Equal(win.calls, want) {
		t.Fatalf("window calls = %v, want %v", win.calls, want)
	}
}
