package app

import (
	"slices"
	"testing"
)

type activationWindowSpy struct {
	calls []string
}

func (w *activationWindowSpy) Show()    { w.calls = append(w.calls, "show") }
func (w *activationWindowSpy) Restore() { w.calls = append(w.calls, "restore") }
func (w *activationWindowSpy) Focus()   { w.calls = append(w.calls, "focus") }

func TestActivateWindowShowsHiddenWindowBeforeRestoring(t *testing.T) {
	win := &activationWindowSpy{}
	activateWindow(win)
	if want := []string{"show", "restore", "focus"}; !slices.Equal(win.calls, want) {
		t.Fatalf("window calls = %v, want %v", win.calls, want)
	}
}
