package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"offline-translator/internal/core"
)

func TestEngineStatusColor(t *testing.T) {
	for _, theme := range []*ui.Theme{ui.LightTheme(), ui.DarkTheme()} {
		for _, tc := range []struct {
			kind core.EngineStateKind
			want ui.Color
		}{
			{core.EngineReady, theme.Success},
			{core.EngineStarting, theme.Warning},
			{core.EngineFailed, theme.Danger},
			{core.EngineStopped, theme.TextMuted},
			{core.EngineStateKind(-1), theme.TextMuted},
		} {
			if got := engineStatusColor(tc.kind, theme); got != tc.want {
				t.Errorf("dark=%v kind=%v: got %v, want %v", theme.Dark, tc.kind, got, tc.want)
			}
		}
	}
}

func TestMissingPrerequisitesOpenSetup(t *testing.T) {
	t.Setenv("PATH", "")
	a := &App{paths: core.AppPathsFromRoot(t.TempDir())}
	a.StartEngine()
	if !a.guidedSetup || a.Tab != tabModels || a.EngineState.Kind != core.EngineStopped {
		t.Fatalf("missing prerequisites must open setup without failing the engine: guided=%v tab=%d state=%v", a.guidedSetup, a.Tab, a.EngineState)
	}
}

func TestReadyEngineFinishesSetup(t *testing.T) {
	a := &App{guidedSetup: true, Tab: tabModels}
	state := core.EngineState{Kind: core.EngineReady}
	a.engineEventSink(core.EngineEvent{State: &state})
	if a.guidedSetup || a.Tab != tabTranslate {
		t.Fatalf("setup should return to translation: guided=%v tab=%d", a.guidedSetup, a.Tab)
	}
}

func TestFailedSetupOffersCatalogWithExistingModel(t *testing.T) {
	t.Setenv("PATH", "")
	a := &App{guidedSetup: true, Tab: tabModels, paths: core.AppPathsFromRoot(t.TempDir())}
	if err := a.paths.Ensure(); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		filepath.Join(a.paths.RuntimeDir(), core.ServerBinary()),
		filepath.Join(a.paths.ModelsDir(), "corrupt.gguf"),
	} {
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	a.EngineState = core.EngineState{Kind: core.EngineFailed, Detail: "could not load model"}
	view := ui.NewTester(a.view, 920, 601)
	if err := view.Click("다른 모델 선택"); err != nil {
		t.Fatal(err)
	}
	if _, ok := view.Find("선택한 모델 내려받기 · " + core.RecommendedModel().SizeLabel()); !ok {
		t.Fatal("model catalog is not accessible after engine startup fails")
	}
	if err := view.Click("현재 모델로 돌아가기"); err != nil {
		t.Fatal(err)
	}
	if _, ok := view.Find("엔진 시작"); !ok {
		t.Fatal("current model can no longer be retried")
	}
}
