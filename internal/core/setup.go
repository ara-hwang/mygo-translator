package core

import "path/filepath"

type SetupStep int

const (
	SetupRuntime SetupStep = iota + 1
	SetupModel
	SetupStart
)

type EngineSetup struct {
	Runtime string
	Model   string
}

func ResolveEngineSetup(exeDir string, paths AppPaths, settings ServerSettings) EngineSetup {
	setup := EngineSetup{Runtime: DiscoverServer(exeDir, setupPath(settings.RuntimePath))}
	if setup.Runtime == "" {
		if path := filepath.Join(paths.RuntimeDir(), ServerBinary()); fileExists(path) {
			setup.Runtime = path
		}
	}
	if path := setupPath(settings.ModelPath); fileExists(path) {
		setup.Model = path
	} else {
		setup.Model = PickModel(ScanGGUF(paths.ModelsDir()))
	}
	return setup
}

func setupPath(path *string) string {
	if path == nil {
		return ""
	}
	return *path
}

func (s EngineSetup) Step() SetupStep {
	switch {
	case s.Runtime == "":
		return SetupRuntime
	case s.Model == "":
		return SetupModel
	default:
		return SetupStart
	}
}

func (s EngineSetup) LaunchConfig(settings ServerSettings) LaunchConfig {
	return LaunchConfig{
		ServerPath: s.Runtime,
		ModelPath:  s.Model,
		Port:       settings.Port,
		CtxSize:    settings.CtxSize,
		Threads:    settings.Threads,
		GPULayers:  settings.GPULayers,
		Alias:      "hy-mt2",
	}
}

func SetupModels() []ModelOption {
	options := []ModelOption{RecommendedModel()}
	for _, id := range []string{"hy-mt2-1.8b-q8-0", "hy-mt2-7b-q4-k-m"} {
		if option, ok := ModelByID(id); ok {
			options = append(options, option)
		}
	}
	return options
}

func IsLocalModel(path string) bool {
	return IsModelFile(path) && fileExists(path)
}

func IsLocalRuntime(path string) bool {
	return filepath.IsAbs(path) && filepath.Base(path) == ServerBinary() && fileExists(path)
}
