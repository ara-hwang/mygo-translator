package app

import (
	"context"
	"errors"
	"path/filepath"

	"github.com/egoist/mygo"
	"mygo-translator/internal/core"
)

// StartRuntimeDownload downloads, SHA-256 verifies, and installs a pinned
// llama.cpp runtime variant into the app's runtime directory.
func (a *App) StartRuntimeDownload(variantID core.RuntimeVariantID) {
	a.Mu.Lock()
	if a.RuntimeDownloading {
		a.Mu.Unlock()
		return
	}
	a.RuntimeDownloading = true
	a.RuntimeProgress = core.RuntimeInstallProgress{}
	a.RuntimeError = ""
	ctx, cancel := context.WithCancel(context.Background())
	a.runtimeDownloadC = cancel
	destDir := a.paths.RuntimeDir()
	a.Mu.Unlock()
	a.Invalidate()

	go func() {
		defer cancel()
		a.runRuntimeDownload(ctx, variantID, destDir, core.RuntimeInstallOptions{})
	}()
}

func (a *App) runRuntimeDownload(ctx context.Context, variantID core.RuntimeVariantID, destDir string, opts core.RuntimeInstallOptions) {
	opts.OnProgress = func(p core.RuntimeInstallProgress) {
		a.Mu.Lock()
		a.RuntimeProgress = p
		a.Mu.Unlock()
		a.Invalidate()
	}

	installedPath, err := core.InstallRuntime(ctx, variantID, destDir, opts)
	if err != nil {
		if errors.Is(err, context.Canceled) || ctx.Err() != nil {
			a.finishRuntimeDownload("", "런타임 다운로드를 취소했습니다.")
			return
		}
		a.finishRuntimeDownload(err.Error(), "런타임 자동 다운로드에 실패했습니다.")
		return
	}

	saveSettings := false
	a.Mu.Lock()
	a.RuntimeDownloading = false
	a.RuntimeProgress = core.RuntimeInstallProgress{}
	a.RuntimeError = ""
	a.runtimeDownloadC = nil
	if a.settings.Server.RuntimePath != nil && !core.IsLocalRuntime(*a.settings.Server.RuntimePath) {
		a.settings.Server.RuntimePath = nil
		a.ServerForm.RuntimePath = ""
		saveSettings = true
	}
	a.Notice = "llama.cpp 런타임 설치를 완료했습니다."
	a.Mu.Unlock()

	if saveSettings {
		go a.persistSettings()
	}
	a.Invalidate()
	if a.window() != nil {
		mygo.NewNotification(mygo.NotificationOptions{
			Title: "런타임 설치 완료",
			Body:  filepath.Base(installedPath),
		}).Show()
	}
}

func (a *App) finishRuntimeDownload(errMsg, notice string) {
	a.Mu.Lock()
	a.RuntimeDownloading = false
	a.RuntimeProgress = core.RuntimeInstallProgress{}
	a.RuntimeError = errMsg
	a.runtimeDownloadC = nil
	if notice != "" {
		a.Notice = notice
	}
	a.Mu.Unlock()
	a.Invalidate()
}

// CancelRuntimeDownload cancels an in-progress runtime download and cleans up
// temporary staging files.
func (a *App) CancelRuntimeDownload() {
	a.Mu.Lock()
	cancel := a.runtimeDownloadC
	a.Mu.Unlock()
	if cancel != nil {
		cancel()
	}
}
