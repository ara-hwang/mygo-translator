package app

import (
	"errors"
	"testing"

	"offline-translator/internal/core"
)

func TestGeneralSettingsSaveWithUnregisteredHotkey(t *testing.T) {
	a := &App{paths: core.AppPathsFromRoot(t.TempDir()), settings: core.DefaultSettings()}
	a.settings.Hotkey.Enabled = true
	a.resetSettingsDraft(core.SettingsGeneral)
	a.SettingsDraft.Appearance = core.AppearanceDark
	a.SettingsDraft.AccentColor = core.AccentRana
	saved, err := a.commitSettingsSection(core.SettingsGeneral, func(core.HotkeySettings) error {
		t.Fatal("unchanged hotkey was registered again")
		return nil
	})
	if !saved || err != nil {
		t.Fatalf("theme was not saved: %v", err)
	}
	if a.settings.AccentColor != core.AccentRana {
		t.Fatalf("accent color = %q, want %q", a.settings.AccentColor, core.AccentRana)
	}

	a.SettingsDraft.History.Enabled = true
	a.SettingsDraft.HotkeyCombo.Key = "x"
	conflict := errors.New("shortcut is already registered")
	var attempts []string
	saved, err = a.commitSettingsSection(core.SettingsGeneral, func(hotkey core.HotkeySettings) error {
		attempts = append(attempts, hotkey.Combo.Key)
		if hotkey.Combo.Key == "x" {
			return conflict
		}
		return nil
	})
	if !saved || !errors.Is(err, conflict) {
		t.Fatalf("save did not persist the unrelated change and report the shortcut conflict: saved=%t, err=%v", saved, err)
	}
	if len(attempts) != 2 || attempts[0] != "x" || attempts[1] != "c" {
		t.Fatalf("expected new shortcut then restore previous shortcut; got %v", attempts)
	}
	settings, notice := core.LoadOrDefault(a.paths.SettingsFile())
	if notice != "" || settings.Appearance != core.AppearanceDark || !settings.History.Enabled ||
		!settings.Hotkey.Enabled || settings.Hotkey.Combo.Key != "c" {
		t.Fatalf("unexpected persisted settings: %+v (%s)", settings, notice)
	}
	if a.SettingsDraft.HotkeyCombo.Key != "x" || a.SettingsDraft.DirtyCount(core.SettingsGeneral, a.settings) != 1 {
		t.Fatal("the failed shortcut edit should be the only remaining draft change")
	}
}
