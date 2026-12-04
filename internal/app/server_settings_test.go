package app

import (
	"testing"

	"offline-translator/internal/core"
)

func TestEngineSettingsBlockedWhileActive(t *testing.T) {
	for _, kind := range []core.EngineStateKind{core.EngineStarting, core.EngineReady} {
		a := &App{settings: core.DefaultSettings(), EngineState: core.EngineState{Kind: kind}, ModelSel: "/missing.gguf"}
		a.ServerForm = core.NewServerForm(a.settings.Server)
		a.ServerForm.Port = "9999"
		a.saveSettingsSection(core.SettingsEngine)
		a.applyModelSelection()
		if a.settings.Server.Port == 9999 || a.settings.Server.ModelPath != nil {
			t.Fatal("active engine configuration changed")
		}
	}
}

func TestInvalidEngineSettingsLeaveConfigurationUnchanged(t *testing.T) {
	a := &App{settings: core.DefaultSettings(), ModelSel: "/missing.gguf"}
	a.ServerForm = core.NewServerForm(a.settings.Server)
	a.ServerForm.Port = "9"
	a.saveSettingsSection(core.SettingsEngine)
	if a.settings.Server.Port != 8788 || a.Notice == "" {
		t.Fatal("invalid port was not rejected")
	}
	a.Notice = ""
	a.applyModelSelection()
	if a.settings.Server.ModelPath != nil || a.Notice == "" {
		t.Fatal("missing model was not rejected")
	}
}

func TestSettingsSavePersistsOnlyActiveSection(t *testing.T) {
	a := &App{paths: core.AppPathsFromRoot(t.TempDir()), settings: core.DefaultSettings()}
	for _, section := range []core.SettingsSection{core.SettingsGeneral, core.SettingsTranslation, core.SettingsEngine} {
		a.resetSettingsDraft(section)
	}
	a.SettingsDraft.History.Enabled = true
	a.SettingsDraft.Prompt.Explain = true
	a.ServerForm.Port = "9999"
	a.saveSettingsSection(core.SettingsEngine)

	saved, notice := core.LoadOrDefault(a.paths.SettingsFile())
	if notice != "" || saved.Server.Port != 9999 || saved.History.Enabled || saved.Prompt.Explain {
		t.Fatalf("engine save leaked settings across sections: %+v (%s)", saved, notice)
	}
	a.saveSettingsSection(core.SettingsTranslation)
	saved, notice = core.LoadOrDefault(a.paths.SettingsFile())
	if notice != "" || !saved.Prompt.Explain || saved.Server.Port != 9999 || saved.History.Enabled {
		t.Fatalf("translation save leaked settings across sections: %+v (%s)", saved, notice)
	}
	if !a.SettingsDraft.History.Enabled {
		t.Fatal("other section save discarded the general draft")
	}
}
