package app

import (
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"offline-translator/internal/core"
)

// startHotkeyRecording releases the existing binding so it can be recorded again.
func (a *App) startHotkeyRecording() {
	if a.hotkeyReq != "" {
		mygo.GlobalShortcut.Unregister(a.hotkeyReq)
		a.hotkeyReq = ""
	}
	a.HotkeyRecording = true
	a.Invalidate()
}

func (a *App) cancelHotkeyRecording() {
	a.HotkeyRecording = false
	a.applyHotkey()
	a.Invalidate()
}

// recordHotkeyInput captures one key with modifiers while the recorder has focus.
func (a *App) recordHotkeyInput(event ui.InputEvent) bool {
	if !a.HotkeyRecording || event.Kind != ui.InputKeyDown {
		return false
	}
	if event.Repeat {
		return true
	}
	if event.Key == ui.KeyEscape {
		a.cancelHotkeyRecording()
		return true
	}
	combo, ok := recordedHotkey(event)
	if !ok {
		a.Mu.Lock()
		a.Notice = "Ctrl·Shift·Alt·Win과 지원되는 키를 함께 눌러 주세요."
		a.Mu.Unlock()
		a.Invalidate()
		return true
	}

	a.SettingsDraft.HotkeyCombo = &combo
	a.cancelHotkeyRecording()
	return true
}

func recordedHotkey(event ui.InputEvent) (core.HotkeyCombo, bool) {
	key := event.Key
	if event.PhysicalKey != ui.KeyUnknown {
		key = event.PhysicalKey
	}
	var name string
	switch {
	case key >= ui.KeyA && key <= ui.KeyZ:
		name = string(rune('a' + key - ui.KeyA))
	case key >= ui.Key0 && key <= ui.Key9:
		name = string(rune('0' + key - ui.Key0))
	case key >= ui.KeyF1 && key <= ui.KeyF12:
		name = fmt.Sprintf("f%d", key-ui.KeyF1+1)
	default:
		name = map[ui.Key]string{
			ui.KeySpace: "space", ui.KeyTab: "tab", ui.KeyEnter: "enter",
			ui.KeyMinus: "-", ui.KeyEqual: "=", ui.KeyComma: ",", ui.KeyPeriod: ".",
			ui.KeySlash: "/", ui.KeySemicolon: ";", ui.KeyQuote: "'",
			ui.KeyBracketLeft: "[", ui.KeyBracketRight: "]", ui.KeyBackslash: "\\", ui.KeyBackquote: "`",
		}[key]
	}
	combo := core.HotkeyCombo{Key: name, Ctrl: event.Mods&ui.Ctrl != 0, Shift: event.Mods&ui.Shift != 0,
		Alt: event.Mods&ui.Alt != 0, Win: event.Mods&ui.Super != 0}
	return combo, combo.IsValid()
}
