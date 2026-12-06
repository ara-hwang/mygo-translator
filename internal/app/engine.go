package app

import (
	"os"
	"path/filepath"
	"strings"

	"offline-translator/internal/core"
)

// StartEngine starts the managed server for the selected model.
func (a *App) StartEngine() {
	a.Mu.Lock()
	if a.EngineState.IsReady() || a.EngineState.IsBusy() {
		a.Mu.Unlock()
		return
	}
	setup := a.resolveSetup()
	if setup.Step() != core.SetupStart {
		a.guidedSetup = true
		a.Tab = tabModels
		a.Mu.Unlock()
		a.Invalidate()
		return
	}
	config := setup.LaunchConfig(a.settings.Server)
	a.runningModel = setup.Model
	a.EngineState = core.EngineState{Kind: core.EngineStarting}
	changed := a.reconcileLanguagesLocked()
	a.Mu.Unlock()
	if changed {
		go a.persistSettings()
	}
	a.Invalidate()
	a.supervisor.Start(config)
}

func (a *App) resolveSetup() core.EngineSetup {
	return core.ResolveEngineSetup(exeDir(), a.paths, a.settings.Server)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func exeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return filepath.Dir(exe)
}

// StopEngine stops the managed server.
func (a *App) StopEngine() { a.supervisor.Stop() }

// RestartEngine restarts the managed server with the latest persisted settings.
func (a *App) RestartEngine() {
	a.Mu.Lock()
	if a.Streaming {
		a.Mu.Unlock()
		return
	}
	setup := a.resolveSetup()
	if setup.Step() != core.SetupStart {
		a.guidedSetup = true
		a.Tab = tabModels
		a.Mu.Unlock()
		if a.supervisor != nil {
			a.supervisor.Stop()
		}
		a.Invalidate()
		return
	}
	config := setup.LaunchConfig(a.settings.Server)
	a.runningModel = setup.Model
	a.EngineState = core.EngineState{Kind: core.EngineStarting}
	changed := a.reconcileLanguagesLocked()
	a.Mu.Unlock()
	if changed {
		go a.persistSettings()
	}
	a.Invalidate()
	if a.supervisor != nil {
		a.supervisor.Start(config)
	}
}

// engineEventSink publishes supervisor events into app state.
func (a *App) engineEventSink(event core.EngineEvent) {
	if event.State != nil {
		changed := false
		a.Mu.Lock()
		a.EngineState = *event.State
		if !a.EngineState.IsReady() && !a.EngineState.IsBusy() {
			a.runningModel = ""
			changed = a.reconcileLanguagesLocked()
		}
		if a.EngineState.IsReady() && a.guidedSetup {
			a.guidedSetup = false
			if a.Tab == tabModels {
				a.Tab = tabTranslate
			}
		}
		a.Mu.Unlock()
		if changed {
			go a.persistSettings()
		}
	}
	if event.Log != "" {
		a.Mu.Lock()
		a.EngineLinesRaw = append(a.EngineLinesRaw, event.Log)
		if len(a.EngineLinesRaw) > 400 {
			a.EngineLinesRaw = a.EngineLinesRaw[len(a.EngineLinesRaw)-400:]
		}
		a.Mu.Unlock()
	}
	a.Invalidate()
}

// pumpEvents drains the supervisor channel.
func (a *App) pumpEvents() {
	for event := range a.supervisor.Events() {
		a.engineEventSink(event)
	}
}

// EngineLabel is the status bar engine text.
func (a *App) EngineLabel() string {
	a.Mu.Lock()
	defer a.Mu.Unlock()
	switch a.EngineState.Kind {
	case core.EngineStarting:
		return "모델 불러오는 중…"
	case core.EngineFailed:
		trimmed := strings.TrimSpace(a.EngineState.Detail)
		if trimmed == "" {
			return "오류"
		}
		runes := []rune(trimmed)
		if len(runes) > 60 {
			trimmed = string(runes[:60]) + "…"
		}
		return trimmed
	default:
		return a.EngineState.Label()
	}
}

// refreshLocalModels rescans the models folder and updates available disk space.
func (a *App) refreshLocalModels() {
	dir := a.paths.ModelsDir()
	files := core.ScanGGUF(dir)
	freeDisk, diskOK := core.DetectFreeDiskBytes(dir)
	a.Mu.Lock()
	a.ModelFiles = files
	if diskOK {
		a.SystemSpecs.FreeDiskBytes = freeDisk
		a.SystemSpecs.FreeDiskDetected = true
	}
	changed := a.reconcileLanguagesLocked()
	a.Mu.Unlock()
	if changed {
		go a.persistSettings()
	}
}
