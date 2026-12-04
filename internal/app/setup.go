package app

import (
	"fmt"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"offline-translator/internal/core"
)

func (a *App) needsSetup() bool {
	a.Mu.Lock()
	defer a.Mu.Unlock()
	return a.guidedSetup
}

func (a *App) showSetup() {
	a.Mu.Lock()
	a.Tab = tabModels
	a.Mu.Unlock()
	a.Invalidate()
}

func (a *App) setupView(c *ui.Context) {
	theme := c.Theme()
	a.Mu.Lock()
	setup := a.resolveSetup()
	state := a.EngineState
	downloading := a.DownloadID != ""
	progress := a.Download
	a.Mu.Unlock()
	step := setup.Step()
	if a.setupChoosingModel && step == core.SetupStart {
		step = core.SetupModel
	}
	ui.Scroll(c).Fill().Padding(22).Gap(16).Children(func() {
		ui.Row(c).Gap(10).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(5).Children(func() {
				ui.Text(c, "번역 준비를 마쳐볼까요?").FontSize(22).Bold()
				ui.Text(c, "처음 한 번만 설정하면, 인터넷 없이 번역할 수 있어요.").FontSize(12).TextColor(theme.TextMuted)
			})
			ui.Box(c).PaddingX(9).PaddingY(4).Radius(5).Background(theme.Surface).Children(func() {
				ui.Text(c, fmt.Sprintf("첫 설정 · %d / 3", step)).FontSize(12).Bold().TextColor(theme.Accent)
			})
		})
		setupSteps(c, step)
		switch step {
		case core.SetupRuntime:
			a.setupRuntimeView(c)
		case core.SetupModel:
			a.setupModelView(c, setup.Model != "", downloading, progress)
		case core.SetupStart:
			a.setupStartView(c, setup.Model, state, downloading)
		}
		if setup.Runtime != "" {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "✓  llama.cpp 런타임 준비됨").FontSize(11).TextColor(theme.Success)
				if ui.Button(c, "위치 확인").Clicked() {
					mygo.Shell.ShowItemInFolder(setup.Runtime)
				}
				ui.Box(c).Grow(1)
				ui.Text(c, "모델은 Tencent 공식 저장소에서 내려받아요.").FontSize(11).TextColor(theme.TextMuted)
			})
		}
	})
}

func setupSteps(c *ui.Context, current core.SetupStep) {
	t := c.Theme()
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		for i, name := range []string{"런타임 확인", "모델 설치", "엔진 시작"} {
			step := core.SetupStep(i + 1)
			if i != 0 {
				ui.Box(c).Width(38).Height(1).Background(t.Border)
			}
			label, marker, color := name, fmt.Sprint(step), t.TextMuted
			bg, fg := t.Surface, t.TextMuted
			if step < current {
				marker, color, fg = "✓", t.Success, t.Success
			} else if step == current {
				color, bg, fg = t.Accent, t.Accent, t.AccentText
			}
			ui.Row(c.Key(name)).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Width(25).Height(25).Radius(13).Border(1, t.Border).Background(bg).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
					ui.Text(c, marker).FontSize(12).Bold().TextColor(fg)
				})
				ui.Text(c, label).FontSize(12).Bold().TextColor(color)
			})
		}
	})
}

func setupPanel(c *ui.Context) ui.Element {
	t := c.Theme()
	return ui.Column(c).Padding(16).Gap(10).Radius(8).Border(1, t.Border).Background(t.Surface)
}

func (a *App) setupRuntimeView(c *ui.Context) {
	setupPanel(c).Children(func() {
		ui.Text(c, "llama.cpp 런타임 준비").FontSize(17).Bold()
		ui.Text(c, "번역 엔진을 실행하려면 llama.cpp 런타임이 필요해요.").FontSize(13)
		ui.Text(c, "공식 릴리스에서 PC에 맞는 압축 파일을 내려받아 풀고, "+core.ServerBinary()+" 파일을 선택하세요.").FontSize(12).TextColor(c.Theme().TextMuted)
		ui.Row(c).Gap(8).Children(func() {
			if ui.PrimaryButton(c, "런타임 내려받기").Clicked() {
				if err := mygo.Shell.OpenExternal("https://github.com/ggml-org/llama.cpp/releases/tag/b12973"); err != nil {
					c.Toast(err.Error())
				}
			}
			if ui.Button(c, "런타임 파일 선택").Clicked() {
				a.chooseSetupFile(core.SetupRuntime)
			}
			if ui.Button(c, "다시 확인").Clicked() {
				a.Invalidate()
			}
		})
	})
}

func (a *App) setupModelView(c *ui.Context, hasModel, downloading bool, progress core.DownloadProgress) {
	t := c.Theme()
	options := core.SetupModels()
	if _, ok := core.ModelByID(a.setupModelID); !ok {
		a.setupModelID = options[0].ID
	}
	selected, _ := core.ModelByID(a.setupModelID)
	featured := make(map[string]bool, len(options))
	ui.Row(c).Gap(10).AlignItems(ui.Stretch).Children(func() {
		for _, option := range options {
			featured[option.ID] = true
			a.setupModelCard(c.Key(option.ID), option, options[0], downloading)
		}
	})
	setupPanel(c).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
				ui.Text(c, selected.FileName()).FontSize(13).Bold().Ellipsis("…")
				ui.Text(c, "내려받기가 끝나면 모델을 적용하고 엔진 시작으로 이어집니다.").FontSize(11).TextColor(t.TextMuted)
			})
			if downloading {
				if ui.Button(c, "취소").Clicked() {
					a.CancelDownload()
				}
			} else if ui.PrimaryButton(c, "선택한 모델 내려받기 · "+selected.SizeLabel()).Clicked() {
				a.startDownload(selected, true)
			}
		})
		if downloading {
			ui.Progress(c, progress.Fraction()).FillWidth()
			ui.Text(c, progress.Label()).FontSize(11).TextColor(t.TextMuted)
		}
	})
	ui.Row(c).Gap(8).Children(func() {
		details := "▸ 세부 모델 보기"
		if a.setupDetails {
			details = "▾ 세부 모델 접기"
		}
		if ui.Button(c, details).Clicked() {
			a.setupDetails = !a.setupDetails
		}
		if hasModel && ui.Button(c, "현재 모델로 돌아가기").Disabled(downloading).Clicked() {
			a.setupChoosingModel = false
		}
		ui.Box(c).Grow(1)
		if ui.Button(c, "이미 받은 .gguf 파일 선택").Disabled(downloading).Clicked() {
			a.chooseSetupFile(core.SetupModel)
		}
	})
	if a.setupDetails {
		setupPanel(c).Children(func() {
			for _, option := range core.Catalog {
				if featured[option.ID] {
					continue
				}
				ui.Radio(c.Key(option.ID), &a.setupModelID, option.ID, option.FileName()+" · "+option.SizeLabel()).Disabled(downloading)
			}
		})
	}
}

func (a *App) setupModelCard(c *ui.Context, option, recommended core.ModelOption, downloading bool) {
	t := c.Theme()
	badge, hardware := "더 큰 모델", "RAM 8 GB 이상 또는 GPU"
	switch {
	case option.ID == recommended.ID:
		badge, hardware = "기본 권장", "일반 PC · CPU"
	case option.Family == recommended.Family:
		badge, hardware = "품질 우선", "RAM 4 GB 이상"
	}
	border := t.Border
	if option.ID == a.setupModelID {
		border = t.Accent
	}
	ui.Column(c).Width(0).Grow(1).MinWidth(0).Padding(13).Gap(9).Radius(8).Border(1, border).Background(t.Surface).Children(func() {
		ui.Radio(c, &a.setupModelID, option.ID, badge).Disabled(downloading)
		ui.Text(c, option.Family).FontSize(17).Bold()
		ui.Text(c, option.Note).FontSize(12).TextColor(t.TextMuted).MinWidth(0).Height(40)
		setupModelFact(c, "다운로드", option.SizeLabel())
		setupModelFact(c, "권장 환경", hardware)
		setupModelFact(c, "파일 형식", option.Quantization())
	})
}

func setupModelFact(c *ui.Context, label, value string) {
	ui.Row(c).Gap(8).Children(func() {
		ui.Text(c, label).FontSize(11).TextColor(c.Theme().TextMuted)
		ui.Box(c).Grow(1)
		ui.Text(c, value).FontSize(11).Bold()
	})
}

func (a *App) setupStartView(c *ui.Context, model string, state core.EngineState, downloading bool) {
	setupPanel(c).Children(func() {
		ui.Text(c, "번역 엔진 시작").FontSize(17).Bold()
		ui.Text(c, "준비된 모델 · "+filepath.Base(model)).FontSize(13).Bold().Ellipsis("…")
		ui.Text(c, "엔진이 준비되면 번역 화면으로 이동해요.").FontSize(12).TextColor(c.Theme().TextMuted)
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			switch {
			case state.IsBusy():
				ui.Spinner(c)
				ui.Text(c, "모델 불러오는 중…").FontSize(12)
				if ui.Button(c, "엔진 중지").Clicked() {
					a.StopEngine()
				}
			default:
				if ui.PrimaryButton(c, "엔진 시작").Disabled(downloading).Clicked() {
					a.StartEngine()
				}
				if state.Kind == core.EngineFailed && ui.Button(c, "다른 모델 선택").Disabled(downloading).Clicked() {
					a.setupChoosingModel = true
				}
				if ui.Button(c, "다른 .gguf 파일 선택").Disabled(downloading).Clicked() {
					a.chooseSetupFile(core.SetupModel)
				}
			}
		})
		if detail, ok := a.engineFailure(); ok {
			ui.Text(c, detail).FontSize(12).TextColor(c.Theme().Danger)
			if tail := a.engineLogTail(); tail != "" {
				ui.TextArea(c, &tail).Height(100)
			}
		}
	})
}

func (a *App) chooseSetupFile(step core.SetupStep) {
	options := mygo.OpenDialogOptions{
		Parent:      a.window(),
		Title:       "GGUF 모델 파일 선택",
		DefaultPath: a.paths.ModelsDir(),
		Filters:     []mygo.FileFilter{{Name: "GGUF", Extensions: []string{"gguf"}}},
	}
	if step == core.SetupRuntime {
		options.Title = core.ServerBinary() + " 선택"
		options.DefaultPath = a.paths.RuntimeDir()
		options.Filters = nil
	}
	go func() {
		files, err := mygo.Dialog.Open(options)
		if err != nil {
			a.setupNotice(err.Error())
		} else if len(files) != 0 {
			mygo.RunOnMain(func() {
				if step == core.SetupRuntime {
					a.useSetupRuntime(files[0])
				} else {
					a.useSetupModel(files[0])
				}
			})
		}
	}()
}

func (a *App) useSetupRuntime(path string) {
	if !core.IsLocalRuntime(path) {
		a.setupNotice(core.ServerBinary() + " 파일을 선택하세요.")
		return
	}
	a.Mu.Lock()
	a.settings.Server.RuntimePath = &path
	a.ServerForm.RuntimePath = path
	a.Mu.Unlock()
	a.SaveSettings()
}

func (a *App) useSetupModel(path string) {
	if !core.IsLocalModel(path) {
		a.setupNotice("존재하는 GGUF 모델 파일을 선택하세요.")
		return
	}
	a.Mu.Lock()
	if a.EngineState.IsReady() || a.EngineState.IsBusy() {
		a.Mu.Unlock()
		return
	}
	a.settings.Server.ModelPath = &path
	a.ModelSel = path
	a.setupChoosingModel = false
	a.Mu.Unlock()
	a.SaveSettings()
}

func (a *App) setupNotice(message string) {
	a.Mu.Lock()
	a.Notice = message
	a.Mu.Unlock()
	a.Invalidate()
}
