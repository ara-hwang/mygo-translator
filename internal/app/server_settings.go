package app

import (
	"path/filepath"
	"strings"
)

func containsModel(options []string, model string) bool {
	for _, option := range options {
		if option == model {
			return true
		}
	}
	return false
}

// applyModelSelection only changes the launch configuration while stopped.
func (a *App) applyModelSelection() {
	a.Mu.Lock()
	if a.EngineState.IsReady() || a.EngineState.IsBusy() || a.Streaming {
		a.Mu.Unlock()
		return
	}
	if a.ModelSel == autoModelLabel {
		a.settings.Server.ModelPath = nil
	} else {
		path := a.ModelSel
		if !fileExists(path) || !strings.EqualFold(filepath.Ext(path), ".gguf") {
			a.Notice = "존재하는 GGUF 모델 파일을 선택하세요."
			a.Mu.Unlock()
			return
		}
		a.settings.Server.ModelPath = &path
	}
	if a.reconcileLanguagesLocked() {
		a.Notice = "모델 선택을 저장했습니다. 지원하지 않는 언어를 기본 언어로 변경했습니다."
	} else {
		a.Notice = "모델 선택을 저장했습니다. 엔진을 시작하면 적용됩니다."
	}
	a.Mu.Unlock()
	a.SaveSettings()
}
