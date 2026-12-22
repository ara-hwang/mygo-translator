package core

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// AppPaths resolves locations for settings, models and logs.
//
// Two layouts are supported:
//
//   - Portable: if portable.txt sits next to the executable, or a models
//     folder is next to it, everything stays beside the .exe.
//   - Installed: otherwise %LOCALAPPDATA%\mygo-translator, falling back to ~/.mygo-translator
//     (and the temp folder as a last resort).
type AppPaths struct {
	root string
}

// AppPathsFromRoot uses an explicit root directory.
func AppPathsFromRoot(root string) AppPaths {
	return AppPaths{root: root}
}

// DetectPaths detects the layout for the running executable.
func DetectPaths() (AppPaths, error) {
	exeDir := ""
	if exe, err := os.Executable(); err == nil {
		if abs, err := filepath.Abs(exe); err == nil {
			exeDir = filepath.Dir(abs)
		}
	}
	paths, legacy := detectPaths(exeDir, os.Getenv("LOCALAPPDATA"))
	return migratePaths(paths, legacy)
}

// DetectPathsWith is the pure detection used by tests and DetectPaths.
func DetectPathsWith(exeDir, localAppData string) AppPaths {
	paths, _ := detectPaths(exeDir, localAppData)
	return paths
}

func detectPaths(exeDir, localAppData string) (AppPaths, string) {
	if exeDir != "" {
		if fileExists(filepath.Join(exeDir, "portable.txt")) ||
			dirExists(filepath.Join(exeDir, "models")) {
			return AppPathsFromRoot(exeDir), ""
		}
	}
	if localAppData != "" {
		return installedPaths(localAppData, "")
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return installedPaths(home, ".")
	}
	return installedPaths(os.TempDir(), "")
}

func installedPaths(parent, prefix string) (AppPaths, string) {
	return AppPathsFromRoot(filepath.Join(parent, prefix+"mygo-translator")),
		filepath.Join(parent, prefix+"offline-translator")
}

func migratePaths(paths AppPaths, legacy string) (AppPaths, error) {
	if legacy == "" {
		return paths, nil
	}
	if _, err := os.Lstat(paths.Root()); !os.IsNotExist(err) {
		return paths, err
	}
	info, err := os.Lstat(legacy)
	if os.IsNotExist(err) {
		return paths, nil
	}
	if err != nil || !info.IsDir() {
		return paths, err
	}
	oldPaths := AppPathsFromRoot(legacy)
	data, err := migratedSettings(oldPaths.SettingsFile(), legacy, paths.Root())
	if err != nil {
		return oldPaths, err
	}
	if err := os.Rename(legacy, paths.Root()); err != nil {
		return oldPaths, err
	}
	if data != nil {
		if err := writeMigratedSettings(paths, data); err != nil {
			if rollback := os.Rename(paths.Root(), legacy); rollback != nil {
				return paths, errors.Join(err, rollback)
			}
			return oldPaths, err
		}
	}
	return paths, nil
}

func migratedSettings(path, legacy, root string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var settings, server map[string]json.RawMessage
	if json.Unmarshal(data, &settings) != nil || json.Unmarshal(settings["server"], &server) != nil {
		return nil, nil
	}
	changed := false
	for _, key := range []string{"runtime_path", "model_path"} {
		var oldPath string
		if json.Unmarshal(server[key], &oldPath) != nil || !filepath.IsAbs(oldPath) {
			continue
		}
		relative, err := filepath.Rel(legacy, oldPath)
		if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			continue
		}
		server[key], _ = json.Marshal(filepath.Join(root, relative))
		changed = true
	}
	if !changed {
		return nil, nil
	}
	settings["server"], _ = json.Marshal(server)
	out, err := json.MarshalIndent(settings, "", "  ")
	return append(out, '\n'), err
}

func writeMigratedSettings(paths AppPaths, data []byte) error {
	temp, err := os.CreateTemp(paths.Root(), "settings-migration-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, writeErr := temp.Write(data)
	if err := errors.Join(writeErr, temp.Close()); err != nil {
		return err
	}
	return os.Rename(temp.Name(), paths.SettingsFile())
}

// Root is the base directory for everything else.
func (p AppPaths) Root() string { return p.root }

// SettingsFile is `settings.json`.
func (p AppPaths) SettingsFile() string {
	return filepath.Join(p.root, "settings.json")
}

// ModelsDir is the folder holding .gguf models.
func (p AppPaths) ModelsDir() string { return filepath.Join(p.root, "models") }

// OCRModelsDir holds the text recognition models. It is a subfolder so that
// ScanGGUF never offers them as translation models.
func (p AppPaths) OCRModelsDir() string { return filepath.Join(p.ModelsDir(), "ocr") }

// RuntimeDir is where a llama-server binary can be placed.
func (p AppPaths) RuntimeDir() string { return filepath.Join(p.root, "runtime") }

// LogsDir is the folder for engine logs.
func (p AppPaths) LogsDir() string { return filepath.Join(p.root, "logs") }

// EngineLog is the log file of the managed llama.cpp server.
func (p AppPaths) EngineLog() string {
	return filepath.Join(p.LogsDir(), "llama-server.log")
}

// OCRLog is the log file of the text recognition server.
func (p AppPaths) OCRLog() string {
	return filepath.Join(p.LogsDir(), "ocr-server.log")
}

// AppLog is the log file of the application itself.
func (p AppPaths) AppLog() string {
	return filepath.Join(p.LogsDir(), "mygo-translator.log")
}

// Ensure creates the directory tree. Safe to call repeatedly.
func (p AppPaths) Ensure() error {
	for _, dir := range []string{p.root, p.ModelsDir(), p.RuntimeDir(), p.LogsDir()} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
