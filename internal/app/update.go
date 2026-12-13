package app

import (
	"context"
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"mygo-translator/internal/core"
)

type appUpdateState struct {
	release    core.AppRelease
	cancel     context.CancelFunc
	status     string
	installing bool
	percent    int
}

func (a *App) checkAppUpdate() {
	a.Mu.Lock()
	if a.appUpdate.cancel != nil {
		a.Mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.appUpdate = appUpdateState{cancel: cancel, status: "확인 중…"}
	a.Mu.Unlock()
	a.Invalidate()

	go func() {
		defer cancel()
		release, err := core.CheckAppRelease(ctx)
		var newer bool
		if err == nil {
			newer, err = core.IsNewerVersion(release.Tag, core.Version)
		}
		a.Mu.Lock()
		switch {
		case err != nil:
			a.appUpdate = appUpdateState{status: "업데이트를 확인하지 못했습니다."}
		case newer:
			a.appUpdate = appUpdateState{release: release, status: "최신 버전 " + release.Tag}
		default:
			a.appUpdate = appUpdateState{status: "최신 버전입니다."}
		}
		a.Mu.Unlock()
		a.Invalidate()
	}()
}

func (a *App) installAppUpdate() {
	a.Mu.Lock()
	release := a.appUpdate.release
	if a.appUpdate.cancel != nil || release.Tag == "" {
		a.Mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.appUpdate = appUpdateState{release: release, cancel: cancel, installing: true, percent: -1, status: "다운로드 중…"}
	a.Mu.Unlock()
	a.Invalidate()

	go func() {
		defer cancel()
		err := startAppUpdate(ctx, release, func(done, total int64) {
			if total <= 0 {
				return
			}
			percent := int(min(done*100/total, 100))
			a.Mu.Lock()
			changed := percent != a.appUpdate.percent
			a.appUpdate.percent = percent
			a.Mu.Unlock()
			if changed {
				a.Invalidate()
			}
		})
		if err == nil {
			mygo.App.Quit()
			return
		}
		a.Mu.Lock()
		a.appUpdate = appUpdateState{release: release, status: "업데이트에 실패했습니다."}
		a.Mu.Unlock()
		a.Invalidate()
	}()
}

func (a *App) cancelAppUpdate() {
	a.Mu.Lock()
	cancel := a.appUpdate.cancel
	a.Mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (a *App) appUpdateView(c *ui.Context) {
	a.Mu.Lock()
	state := a.appUpdate
	a.Mu.Unlock()

	settingsCard(c, func() {
		status := state.status
		if state.installing && state.percent >= 0 {
			status = fmt.Sprintf("다운로드 중… %d%%", state.percent)
		}
		settingsRow(c, "현재 버전 v"+core.Version, status, false, func() {
			ui.Row(c).Shrink(0).Gap(6).AlignItems(ui.Center).Children(func() {
				busy := state.cancel != nil
				if ui.Button(c.Key("check-update"), "업데이트 확인").Disabled(busy).Clicked() {
					a.checkAppUpdate()
				}
				if state.release.Tag != "" && ui.PrimaryButton(c.Key("install-update"), "업데이트 설치").Disabled(busy).Clicked() {
					a.installAppUpdate()
				}
			})
		})
		if state.installing && state.percent >= 0 {
			ui.Box(c).Padding(0, 14, 10, 14).Children(func() {
				ui.Progress(c, float64(state.percent)/100).FillWidth()
			})
		}
	})
}
