package app

import (
	"os"
	"path/filepath"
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

func TestSaveEngineSettingsAndRestart(t *testing.T) {
	a := &App{
		paths:       core.AppPathsFromRoot(t.TempDir()),
		settings:    core.DefaultSettings(),
		EngineState: core.EngineState{Kind: core.EngineReady},
	}
	a.resetSettingsDraft(core.SettingsEngine)
	a.ServerForm.Port = "9123"
	a.saveEngineSettingsAndRestart()

	if a.settings.Server.Port != 9123 {
		t.Fatalf("port = %d, want 9123", a.settings.Server.Port)
	}
	saved, notice := core.LoadOrDefault(a.paths.SettingsFile())
	if notice != "" || saved.Server.Port != 9123 {
		t.Fatalf("persisted port = %d (%s), want 9123", saved.Server.Port, notice)
	}

	// While streaming, saveEngineSettingsAndRestart must reject changes.
	a.Streaming = true
	a.ServerForm.Port = "9456"
	a.saveEngineSettingsAndRestart()
	if a.settings.Server.Port != 9123 || a.Notice == "" {
		t.Fatalf("streaming did not block engine restart save: port=%d notice=%q", a.settings.Server.Port, a.Notice)
	}
}

func TestApplyRecommendedServerTuningAndResetDefaults(t *testing.T) {
	a := &App{
		paths:    core.AppPathsFromRoot(t.TempDir()),
		settings: core.DefaultSettings(),
		SystemSpecs: core.SystemSpecs{
			VRAMDetected: true,
			VRAMBytes:    8 * 1024 * 1024 * 1024,
		},
	}
	a.resetSettingsDraft(core.SettingsEngine)
	a.applyRecommendedServerTuning()
	if a.ServerForm.GPULayers != "-1" {
		t.Fatalf("recommended gpu layers = %q, want -1", a.ServerForm.GPULayers)
	}

	a.resetSettingsDraft(core.SettingsGeneral)
	a.SettingsDraft.Appearance = core.AppearanceDark
	a.AppearanceSel = 2
	a.resetSettingsDraftToDefaults(core.SettingsGeneral)
	if a.SettingsDraft.Appearance != core.AppearanceSystem || a.AppearanceSel != 0 {
		t.Fatalf("general defaults reset failed: appearance=%q sel=%d", a.SettingsDraft.Appearance, a.AppearanceSel)
	}
}

func TestApplyBrowsedRuntimePathValidation(t *testing.T) {
	dir := t.TempDir()
	wrong := filepath.Join(dir, "llama-cli.exe")
	if err := os.WriteFile(wrong, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	valid := filepath.Join(dir, core.ServerBinary())
	if err := os.WriteFile(valid, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	a := &App{settings: core.DefaultSettings()}
	a.applyBrowsedRuntimePath(wrong)
	if a.ServerForm.RuntimePath != "" || a.Notice == "" {
		t.Fatalf("wrong runtime should be rejected: path=%q notice=%q", a.ServerForm.RuntimePath, a.Notice)
	}

	a.applyBrowsedRuntimePath(valid)
	if a.ServerForm.RuntimePath != valid || a.Notice != "" {
		t.Fatalf("valid runtime should be accepted: path=%q notice=%q", a.ServerForm.RuntimePath, a.Notice)
	}
}
