package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveEngineSetup(t *testing.T) {
	t.Setenv("PATH", "")
	exeDir := t.TempDir()
	paths := AppPathsFromRoot(t.TempDir())
	if err := paths.Ensure(); err != nil {
		t.Fatal(err)
	}
	modelsDir := paths.ModelsDir()
	write := func(path string) string {
		t.Helper()
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	assert := func(settings ServerSettings, step SetupStep, runtime, model string) {
		t.Helper()
		got := ResolveEngineSetup(exeDir, paths, settings)
		if got.Step() != step || got.Runtime != runtime || got.Model != model {
			t.Fatalf("ResolveEngineSetup: got %+v (step %d), want %q, %q (step %d)", got, got.Step(), runtime, model, step)
		}
	}
	assert(ServerSettings{}, SetupRuntime, "", "")
	write(filepath.Join(modelsDir, RecommendedModel().FileName()+".part"))
	runtime := write(filepath.Join(exeDir, ServerBinary()))
	assert(ServerSettings{}, SetupModel, runtime, "")
	write(filepath.Join(modelsDir, "other.gguf"))
	defaultModel := write(filepath.Join(modelsDir, RecommendedModel().FileName()))
	assert(ServerSettings{}, SetupStart, runtime, defaultModel)
	external := write(filepath.Join(t.TempDir(), "external.GGUF"))
	assert(ServerSettings{ModelPath: &external}, SetupStart, runtime, external)
	customRuntime := write(filepath.Join(t.TempDir(), ServerBinary()))
	assert(ServerSettings{RuntimePath: &customRuntime, ModelPath: &external}, SetupStart, customRuntime, external)
	if err := os.Remove(runtime); err != nil {
		t.Fatal(err)
	}
	assert(ServerSettings{}, SetupRuntime, "", defaultModel)
	if err := os.Remove(external); err != nil {
		t.Fatal(err)
	}
	assert(ServerSettings{ModelPath: &external}, SetupRuntime, "", defaultModel)
	installed := write(filepath.Join(paths.RuntimeDir(), ServerBinary()))
	assert(ServerSettings{}, SetupStart, installed, defaultModel)
}

func TestSetupModels(t *testing.T) {
	options := SetupModels()
	if len(options) != 3 || options[0] != RecommendedModel() {
		t.Fatalf("unexpected recommendations: %+v", options)
	}
	seen := map[string]bool{}
	for _, option := range options {
		if catalog, ok := ModelByID(option.ID); !ok || catalog != option || seen[option.ID] {
			t.Fatalf("setup model is not a unique catalog option: %+v", option)
		}
		seen[option.ID] = true
	}
}
