package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestPortableModeUsedWhenMarkerExists(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "portable.txt"), []byte(""), 0o644)
	resolved := DetectPathsWith(dir, "C:/AppData")
	if resolved.Root() != dir {
		t.Fatalf("root = %s", resolved.Root())
	}
}

func TestLocalModelsFolderAlsoMeansPortable(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "models"), 0o755)
	resolved := DetectPathsWith(dir, "C:/AppData")
	if resolved.Root() != dir {
		t.Fatalf("root = %s", resolved.Root())
	}
}

func TestInstalledLayoutUsesLocalAppData(t *testing.T) {
	dir := t.TempDir()
	resolved := DetectPathsWith(dir, "C:/AppData")
	if resolved.Root() != filepath.Join("C:/AppData", "mygo-translator") {
		t.Fatalf("root = %s", resolved.Root())
	}
	if filepath.Base(resolved.SettingsFile()) != "settings.json" {
		t.Fatalf("settings = %s", resolved.SettingsFile())
	}
	if filepath.Base(resolved.ModelsDir()) != "models" {
		t.Fatalf("models = %s", resolved.ModelsDir())
	}
}

func TestInstalledLayoutLeavesLegacyDataUntouched(t *testing.T) {
	local := t.TempDir()
	legacy := filepath.Join(local, "HyMT")
	if err := os.MkdirAll(legacy, 0o755); err != nil {
		t.Fatal(err)
	}
	oldSettings := filepath.Join(legacy, "settings.json")
	if err := os.WriteFile(oldSettings, []byte("legacy settings"), 0o644); err != nil {
		t.Fatal(err)
	}
	paths := DetectPathsWith(t.TempDir(), local)
	if err := paths.Ensure(); err != nil {
		t.Fatal(err)
	}
	if paths.Root() != filepath.Join(local, "mygo-translator") {
		t.Fatalf("root = %s", paths.Root())
	}
	if data, err := os.ReadFile(oldSettings); err != nil || string(data) != "legacy settings" {
		t.Fatalf("legacy settings changed: %q, %v", data, err)
	}
	if _, err := os.Stat(paths.SettingsFile()); !os.IsNotExist(err) {
		t.Fatalf("legacy settings must not be copied: %v", err)
	}
}

func TestMigrateInstalledPaths(t *testing.T) {
	local := t.TempDir()
	paths, legacy := detectPaths(t.TempDir(), local)
	old := AppPathsFromRoot(legacy)
	if err := old.Ensure(); err != nil {
		t.Fatal(err)
	}
	runtimePath := filepath.Join(old.RuntimeDir(), "llama-server.exe")
	modelPath := filepath.Join(old.ModelsDir(), "model.gguf")
	for _, path := range []string{runtimePath, modelPath, filepath.Join(legacy, "history.json")} {
		if err := os.WriteFile(path, []byte("preserve"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	data, err := json.Marshal(map[string]any{
		"server":         map[string]any{"runtime_path": runtimePath, "model_path": modelPath, "port": 9999},
		"future_setting": "keep",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(old.SettingsFile(), data, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := migratePaths(paths, legacy)
	if got != paths || err != nil {
		t.Fatalf("migration = %v, %v", got, err)
	}
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Fatalf("legacy root should be gone: %v", err)
	}
	settings, notice := LoadOrDefault(paths.SettingsFile())
	if notice != "" || settings.Server.Port != 9999 ||
		settings.Server.RuntimePath == nil || *settings.Server.RuntimePath != filepath.Join(paths.RuntimeDir(), "llama-server.exe") ||
		settings.Server.ModelPath == nil || *settings.Server.ModelPath != filepath.Join(paths.ModelsDir(), "model.gguf") {
		t.Fatalf("migrated settings: %+v, %s", settings.Server, notice)
	}
	for _, path := range []string{*settings.Server.RuntimePath, *settings.Server.ModelPath, filepath.Join(paths.Root(), "history.json")} {
		if data, err := os.ReadFile(path); err != nil || string(data) != "preserve" {
			t.Fatalf("migrated file %s = %q, %v", path, data, err)
		}
	}
	data, err = os.ReadFile(paths.SettingsFile())
	var raw map[string]json.RawMessage
	if err != nil || json.Unmarshal(data, &raw) != nil || string(raw["future_setting"]) != `"keep"` {
		t.Fatalf("additional setting not preserved: %s, %v", data, err)
	}
}

func TestMigratePathsLeavesExistingRootsAndPortableLayout(t *testing.T) {
	local := t.TempDir()
	paths, legacy := detectPaths(t.TempDir(), local)
	if err := os.Mkdir(legacy, 0o755); err != nil {
		t.Fatal(err)
	}
	portable := t.TempDir()
	if err := os.Mkdir(filepath.Join(portable, "models"), 0o755); err != nil {
		t.Fatal(err)
	}
	p, old := detectPaths(portable, local)
	if got, err := migratePaths(p, old); got.Root() != portable || err != nil || !dirExists(legacy) || dirExists(paths.Root()) {
		t.Fatalf("portable migration = %v, %v", got, err)
	}
	if err := os.Mkdir(paths.Root(), 0o755); err != nil {
		t.Fatal(err)
	}
	if got, err := migratePaths(paths, legacy); got != paths || err != nil || !dirExists(legacy) {
		t.Fatalf("migration with both roots = %v, %v", got, err)
	}
}

func TestMigratedSettingsLeavesExternalPaths(t *testing.T) {
	local := t.TempDir()
	paths, legacy := installedPaths(local, ".")
	old := AppPathsFromRoot(legacy)
	external := filepath.Join(legacy+"-backup", "model.gguf")
	settings := DefaultSettings()
	settings.Server.ModelPath = &external
	if err := settings.Save(old.SettingsFile()); err != nil {
		t.Fatal(err)
	}
	if _, err := migratePaths(paths, legacy); err != nil {
		t.Fatal(err)
	}
	settings, notice := LoadOrDefault(paths.SettingsFile())
	if notice != "" || settings.Server.ModelPath == nil || *settings.Server.ModelPath != external {
		t.Fatalf("external model path changed: %+v, %s", settings.Server, notice)
	}
}

func TestEnsureCreatesEveryDirectory(t *testing.T) {
	paths := AppPathsFromRoot(filepath.Join(t.TempDir(), "root"))
	if err := paths.Ensure(); err != nil {
		t.Fatal(err)
	}
	if !dirExists(paths.ModelsDir()) || !dirExists(paths.RuntimeDir()) || !dirExists(paths.LogsDir()) {
		t.Fatal("directories missing")
	}
}
