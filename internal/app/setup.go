package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"mygo-translator/internal/core"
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
	runtimeDownloading := a.RuntimeDownloading
	runtimeProgress := a.RuntimeProgress
	runtimeErr := a.RuntimeError
	specs := a.SystemSpecs
	a.Mu.Unlock()
	step := setup.Step()
	if a.setupChoosingModel && step == core.SetupStart {
		step = core.SetupModel
	}
	ui.Scroll(c).Fill().Padding(22).Gap(14).Children(func() {
		ui.Row(c).Gap(10).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(5).Children(func() {
				ui.Text(c, "번역 준비를 시작합니다").FontSize(22).Bold()
				ui.Text(c, "처음 한 번만 설정하면, 인터넷 없이 번역할 수 있습니다.").FontSize(12).TextColor(theme.TextMuted)
			})
			ui.Box(c).PaddingX(9).PaddingY(4).Radius(5).Background(theme.Surface).Children(func() {
				ui.Text(c, fmt.Sprintf("첫 설정 · %d / 3", step)).FontSize(12).Bold().TextColor(theme.Accent)
			})
		})
		setupSteps(c, step)
		switch step {
		case core.SetupRuntime:
			a.setupRuntimeView(c, specs, runtimeDownloading, runtimeProgress, runtimeErr)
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
				ui.Text(c, "모델은 Tencent 공식 저장소에서 다운로드합니다.").FontSize(11).TextColor(theme.TextMuted)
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

func (a *App) setupRuntimeView(
	c *ui.Context,
	specs core.SystemSpecs,
	downloading bool,
	progress core.RuntimeInstallProgress,
	errMsg string,
) {
	t := c.Theme()
	recommended := core.RecommendedRuntimeVariant(specs)
	if _, ok := core.RuntimeVariantByID(a.setupRuntimeVariant); !ok {
		a.setupRuntimeVariant = recommended
	}
	selected := string(a.setupRuntimeVariant)

	setupPanel(c).Children(func() {
		ui.Text(c, "llama.cpp 런타임 준비").FontSize(17).Bold()
		ui.Text(c, "번역 모델을 PC에서 인터넷 없이 실행하려면 llama.cpp 엔진("+core.ServerBinary()+")이 필요합니다. 앱과 별도로 배포되므로 처음 한 번만 설치합니다.").FontSize(12)
		ui.Text(c, "자동 다운로드는 공식 GitHub 릴리스(llama.cpp "+core.RuntimeReleaseTag+")에서 선택한 빌드를 받아 모든 ZIP의 SHA-256 무결성을 검증한 뒤, 필요한 .exe · .dll 파일만 런타임 폴더에 안전하게 설치합니다.").FontSize(11).TextColor(t.TextMuted)

		ui.Column(c).Padding(10).Gap(4).Radius(6).Border(1, t.Border).Background(t.Background).Children(func() {
			if hw := runtimeHardwareSummary(specs); hw != "" {
				ui.Text(c, hw).FontSize(11).TextColor(t.TextMuted).Ellipsis("…")
			}
			ui.Text(c, "설치 위치: "+a.paths.RuntimeDir()).FontSize(11).TextColor(t.TextMuted).Ellipsis("…")
		})

		ui.Column(c).Gap(8).Children(func() {
			for i := 0; i < len(core.RuntimeVariants); i += 2 {
				row := core.RuntimeVariants[i:min(i+2, len(core.RuntimeVariants))]
				ui.Row(c.Key(fmt.Sprintf("rt-row-%d", i))).Gap(8).AlignItems(ui.Stretch).Children(func() {
					for _, variant := range row {
						label := variant.Label
						if variant.ID == recommended {
							label += " · 권장"
						}
						border := t.Border
						if variant.ID == a.setupRuntimeVariant {
							border = t.Accent
						}
						ui.Column(c.Key(string(variant.ID))).Width(0).Grow(1).MinWidth(0).Padding(9).Gap(3).Radius(6).Border(1, border).Background(t.Background).Children(func() {
							ui.Radio(c, &selected, string(variant.ID), label).Disabled(downloading)
							ui.Text(c, variant.Description).FontSize(11).TextColor(t.TextMuted).MinWidth(0)
						})
					}
					if len(row) == 1 {
						ui.Box(c).Width(0).Grow(1)
					}
				})
			}
		})
		a.setupRuntimeVariant = core.RuntimeVariantID(selected)

		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			switch {
			case downloading:
				if ui.Button(c, "취소").Clicked() {
					a.CancelRuntimeDownload()
				}
				ui.Text(c, "SHA-256 검증이 끝나기 전에는 기존 파일이 변경되지 않습니다.").FontSize(11).TextColor(t.TextMuted)
			case core.RuntimeAutoDownloadSupported():
				if ui.PrimaryButton(c, "런타임 자동 다운로드").Clicked() {
					a.StartRuntimeDownload(a.setupRuntimeVariant)
				}
				if ui.Button(c, "런타임 파일 선택").Clicked() {
					a.chooseSetupFile(core.SetupRuntime)
				}
				if ui.Button(c, "다시 확인").Clicked() {
					a.Invalidate()
				}
			default:
				if ui.PrimaryButton(c, "런타임 파일 선택").Clicked() {
					a.chooseSetupFile(core.SetupRuntime)
				}
				if ui.Button(c, "다시 확인").Clicked() {
					a.Invalidate()
				}
				ui.Text(c, "자동 다운로드는 Windows 64비트에서 지원합니다.").FontSize(11).TextColor(t.TextMuted)
			}
		})

		if downloading {
			ui.Progress(c, progress.Fraction()).FillWidth()
			ui.Text(c, progress.Label()).FontSize(11).TextColor(t.TextMuted)
		}
		if errMsg != "" {
			ui.Text(c, errMsg).FontSize(12).TextColor(t.Danger)
		}
	})

	setupPanel(c).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "직접 설치하는 방법").FontSize(13).Bold()
			ui.Box(c).Grow(1)
			if ui.Button(c, "GitHub 릴리스 열기").Disabled(downloading).Clicked() {
				if err := mygo.Shell.OpenExternal(core.RuntimeReleasePageURL); err != nil {
					c.Toast(err.Error())
				}
			}
		})
		ui.Text(c, "1. 공식 릴리스("+core.RuntimeReleaseTag+")에서 PC에 맞는 Windows x64 ZIP을 다운로드합니다. (일반 PC: win-cpu-x64 / NVIDIA GPU: win-cuda-12.4-x64)").FontSize(11).TextColor(t.TextMuted)
		ui.Text(c, "2. ZIP 압축을 한 폴더에 모두 풉니다. NVIDIA CUDA는 cudart-llama-bin-win-cuda-12.4-x64.zip의 DLL도 같은 폴더에 함께 풀어야 합니다.").FontSize(11).TextColor(t.TextMuted)
		ui.Text(c, "3. 위 '런타임 파일 선택'으로 "+core.ServerBinary()+"를 선택하거나, 파일들을 설치 위치 폴더에 넣은 뒤 '다시 확인'을 누르세요.").FontSize(11).TextColor(t.TextMuted)
	})
}

func runtimeHardwareSummary(specs core.SystemSpecs) string {
	summary := specs.Summary()
	gpu := strings.TrimSpace(specs.GPUName)
	if summary == "" && gpu == "" {
		return ""
	}
	if summary == "" {
		return "내 PC: " + gpu
	}
	if gpu != "" && !strings.Contains(summary, gpu) {
		return summary + " · " + gpu
	}
	return summary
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
				ui.Text(c, "다운로드가 끝나면 모델을 적용하고 엔진 시작으로 이어집니다.").FontSize(11).TextColor(t.TextMuted)
			})
			if downloading {
				if ui.Button(c, "취소").Clicked() {
					a.CancelDownload()
				}
			} else if ui.PrimaryButton(c, "선택한 모델 다운로드 · "+selected.SizeLabel()).Clicked() {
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
		ui.Text(c, "엔진이 준비되면 번역 화면으로 이동합니다.").FontSize(12).TextColor(c.Theme().TextMuted)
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
