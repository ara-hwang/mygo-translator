package core

import "testing"

func TestSettingsDraftDoubleTap(t *testing.T) {
	saved := DefaultSettings()
	if saved.Hotkey.DoubleTapEnabled || saved.Hotkey.DoubleTapCombo() != (HotkeyCombo{Ctrl: true, Key: "c"}) {
		t.Fatalf("unexpected defaults: %+v", saved.Hotkey)
	}
	var draft SettingsDraft
	draft.Revert(SettingsGeneral, saved)
	draft.DoubleTapEnabled = true
	if !draft.HotkeyChanged(saved.Hotkey) || draft.DirtyCount(SettingsGeneral, saved) != 1 {
		t.Fatal("new toggle should make only the general section dirty")
	}
	next, err := draft.Apply(SettingsGeneral, saved)
	if err != nil || !next.Hotkey.DoubleTapEnabled || next.Hotkey.DoubleTapCombo() != saved.Hotkey.DoubleTapCombo() {
		t.Fatalf("toggle changed the binding or was not saved: %+v (%v)", next.Hotkey, err)
	}
	draft.Revert(SettingsGeneral, saved)
	if draft.DoubleTapEnabled || draft.HotkeyChanged(saved.Hotkey) {
		t.Fatal("revert did not reset the toggle")
	}
}

func TestSettingsDraftScopesChanges(t *testing.T) {
	saved := DefaultSettings()
	var draft SettingsDraft
	for _, section := range []SettingsSection{SettingsGeneral, SettingsTranslation, SettingsEngine} {
		draft.Revert(section, saved)
		if got := draft.DirtyCount(section, saved); got != 0 {
			t.Fatalf("section %d: got %d changes after initialization", section, got)
		}
	}
	draft.Appearance = AppearanceDark
	draft.AccentColor = AccentTaki
	draft.UIScale = 125
	draft.History.Enabled = true
	draft.History.RetentionDays = 30
	draft.HotkeyCombo.Key = "x"
	draft.Prompt.Explain = true
	draft.Prompt.UseGlossary = true
	draft.ServerForm.Port = " 9999 "
	if saved.Hotkey.Combo.Key == "x" {
		t.Fatal("draft changed the current hotkey before save")
	}
	for section, want := range map[SettingsSection]int{SettingsGeneral: 6, SettingsTranslation: 2, SettingsEngine: 1} {
		if got := draft.DirtyCount(section, saved); got != want {
			t.Errorf("section %d: found %d changes, want %d", section, got, want)
		}
	}

	general, err := draft.Apply(SettingsGeneral, saved)
	if err != nil || general.Appearance != AppearanceDark || general.AccentColor != AccentTaki || general.UIScale != 125 || !general.History.Enabled ||
		general.History.RetentionDays != 30 || general.Hotkey.Combo.Key != "x" ||
		general.Prompt != saved.Prompt || general.Server != saved.Server {
		t.Fatalf("general apply: %+v (%v)", general, err)
	}
	draft.Revert(SettingsGeneral, general)
	draft.Revert(SettingsTranslation, general)
	if draft.DirtyCount(SettingsGeneral, general) != 0 || draft.DirtyCount(SettingsTranslation, general) != 0 ||
		draft.DirtyCount(SettingsEngine, general) != 1 {
		t.Fatal("reverting changed the wrong section")
	}

	draft.Prompt.Explain = true
	translation, err := draft.Apply(SettingsTranslation, general)
	if err != nil || !translation.Prompt.Explain || translation.Prompt.UseGlossary ||
		translation.Appearance != general.Appearance || translation.Server != general.Server {
		t.Fatalf("translation apply: %+v (%v)", translation, err)
	}
	model := "example.gguf"
	translation.Server.ModelPath = &model
	engine, err := draft.Apply(SettingsEngine, translation)
	if err != nil || engine.Server.Port != 9999 || engine.Server.ModelPath != &model || engine.Prompt != translation.Prompt {
		t.Fatalf("engine apply: %+v (%v)", engine, err)
	}
	draft.Revert(SettingsEngine, engine)
	if draft.DirtyCount(SettingsEngine, engine) != 0 || draft.ServerForm.Port != "9999" {
		t.Fatal("normalization left the server form dirty")
	}
	draft.ServerForm.Port = "9"
	if next, err := draft.Apply(SettingsEngine, engine); err == nil || next.Server != engine.Server {
		t.Fatal("invalid port was not rejected")
	}
}

func TestSettingsDraftResetToDefaultsScopesSection(t *testing.T) {
	var draft SettingsDraft
	saved := DefaultSettings()
	for _, section := range []SettingsSection{SettingsGeneral, SettingsTranslation, SettingsEngine} {
		draft.Revert(section, saved)
		if !draft.IsDefault(section) {
			t.Fatalf("section %d should start as default", section)
		}
	}

	draft.Appearance = AppearanceDark
	draft.UIScale = 150
	draft.Prompt.Style = "격식체"
	draft.ServerForm.Port = "9999"
	for _, section := range []SettingsSection{SettingsGeneral, SettingsTranslation, SettingsEngine} {
		if draft.IsDefault(section) {
			t.Fatalf("section %d should not be default after edits", section)
		}
	}

	draft.ResetToDefaults(SettingsTranslation)
	if !draft.IsDefault(SettingsTranslation) || draft.Prompt.Style != "" {
		t.Fatalf("translation reset failed: %+v", draft.Prompt)
	}
	if draft.Appearance != AppearanceDark || draft.UIScale != 150 || draft.ServerForm.Port != "9999" {
		t.Fatal("resetting translation touched other sections")
	}

	draft.ResetToDefaults(SettingsEngine)
	if !draft.IsDefault(SettingsEngine) || draft.ServerForm.Port != "8788" {
		t.Fatalf("engine reset failed: %+v", draft.ServerForm)
	}
}
