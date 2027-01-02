package app

import (
	"errors"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"mygo-translator/internal/core"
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

func TestGeneralSettingsSaveCommitsUIScale(t *testing.T) {
	a := &App{paths: core.AppPathsFromRoot(t.TempDir()), settings: core.DefaultSettings()}
	a.resetSettingsDraft(core.SettingsGeneral)
	if a.uiScale() != core.UIScaleDefault {
		t.Fatalf("initial ui scale = %d", a.uiScale())
	}
	a.SettingsDraft.UIScale = 150
	if a.uiScale() != core.UIScaleDefault {
		t.Fatal("unsaved draft scale leaked into the active scale")
	}
	saved, err := a.commitSettingsSection(core.SettingsGeneral, func(core.HotkeySettings) error {
		t.Fatal("unchanged hotkey was registered again")
		return nil
	})
	if !saved || err != nil {
		t.Fatalf("scale was not saved: %v", err)
	}
	if a.uiScale() != 150 || core.UIScaleZoom(a.uiScale()) != 1.5 {
		t.Fatalf("active ui scale = %d, zoom = %v", a.uiScale(), core.UIScaleZoom(a.uiScale()))
	}
	loaded, notice := core.LoadOrDefault(a.paths.SettingsFile())
	if notice != "" || loaded.UIScale != 150 {
		t.Fatalf("persisted ui scale = %d (%s)", loaded.UIScale, notice)
	}
	a.settings.UIScale = 0
	if a.uiScale() != core.UIScaleDefault {
		t.Fatalf("zero scale should stay at 100%%, got %d", a.uiScale())
	}
}

func TestUIScaleControlEditsDraftInSettingsTab(t *testing.T) {
	a := workspaceApp()
	a.paths = core.AppPathsFromRoot(t.TempDir())
	a.resetSettingsDraft(core.SettingsGeneral)
	a.Tab = tabSettings
	view := ui.NewTester(a.view, 920, 601)
	if !view.HasText("100%") {
		t.Fatal("default scale is not shown")
	}
	if err := view.Click("화면 배율 키우기"); err != nil {
		t.Fatal(err)
	}
	if a.SettingsDraft.UIScale != 105 || !view.HasText("105%") {
		t.Fatalf("draft scale = %d after +", a.SettingsDraft.UIScale)
	}
	if err := view.Click("화면 배율 줄이기"); err != nil {
		t.Fatal(err)
	}
	if a.SettingsDraft.UIScale != 100 {
		t.Fatalf("draft scale = %d after -", a.SettingsDraft.UIScale)
	}
	for range 5 {
		if err := view.Click("화면 배율 줄이기"); err != nil {
			t.Fatal(err)
		}
	}
	if a.SettingsDraft.UIScale != core.UIScaleMin {
		t.Fatalf("draft scale = %d at minimum", a.SettingsDraft.UIScale)
	}
	if err := view.Click("화면 배율 줄이기"); err != nil {
		t.Fatal(err)
	}
	if a.SettingsDraft.UIScale != core.UIScaleMin {
		t.Fatalf("draft scale = %d after clicking a disabled decrease", a.SettingsDraft.UIScale)
	}
	if err := view.Click("초기화"); err != nil {
		t.Fatal(err)
	}
	if a.SettingsDraft.UIScale != core.UIScaleDefault {
		t.Fatalf("draft scale = %d after reset", a.SettingsDraft.UIScale)
	}
	if a.settings.UIScale != core.UIScaleDefault {
		t.Fatal("draft edits must not change saved settings")
	}
}

func TestSettingsSaveButtonUsesSameLabelInEverySection(t *testing.T) {
	a := workspaceApp()
	a.paths = core.AppPathsFromRoot(t.TempDir())
	a.Tab = tabSettings
	for _, tc := range []struct {
		name    string
		section core.SettingsSection
		engine  core.EngineState
	}{
		{"일반", core.SettingsGeneral, core.EngineState{}},
		{"번역 · 용어집", core.SettingsTranslation, core.EngineState{}},
		{"고급 · 엔진", core.SettingsEngine, core.EngineState{}},
		{"고급 · 엔진 (실행 중)", core.SettingsEngine, core.EngineState{Kind: core.EngineReady}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a.settingsSection = tc.section
			a.EngineState = tc.engine
			a.resetSettingsDraft(tc.section)
			view := ui.NewTester(a.view, 920, 640)
			saveButtons := 0
			for _, info := range view.AccessAll() {
				if info.Role != ui.RoleButton {
					continue
				}
				if info.Name == "저장" {
					saveButtons++
					continue
				}
				if strings.Contains(info.Name, "저장") && !strings.Contains(info.Name, "히스토리 저장") {
					t.Fatalf("unexpected save button label %q", info.Name)
				}
			}
			if saveButtons != 1 {
				t.Fatalf("save buttons = %d, want 1", saveButtons)
			}
		})
	}
}
