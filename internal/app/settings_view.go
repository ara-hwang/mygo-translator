package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"mygo-translator/internal/core"
	"mygo-translator/internal/winapi"
)

var settingsSections = [...]struct {
	nav, title string
}{
	{"일반", "일반"},
	{"번역 · 용어집", "번역 · 용어집"},
	{"고급 · 엔진", "고급 · 엔진"},
}

var (
	appearanceLabels       = []string{"시스템", "라이트", "다크"}
	appearanceValues       = []core.Appearance{core.AppearanceSystem, core.AppearanceLight, core.AppearanceDark}
	promptLanguageLabels   = []string{"자동", "영어", "중국어"}
	promptLanguageValues   = []core.PromptLanguage{core.PromptAuto, core.PromptEnglish, core.PromptChinese}
	ocrEngineLabels        = []string{"Windows 내장 OCR", "로컬 모델"}
	ocrEngineValues        = []core.OCREngine{core.OCRWindows, core.OCRLocal}
	historyRetentionLabels = []string{"최근 7일", "최근 30일", "무제한"}
	historyRetentionValues = []int{7, 30, 0}
	stylePresets           = []struct {
		label, prompt string
	}{
		{"자연스럽게", "자연스럽고 매끄러운 표현으로 번역"},
		{"격식체", "정중한 격식체(합쇼체)로 번역"},
		{"구어체", "친근하고 자연스러운 구어체(해요체)로 번역"},
		{"기술 문서", "간결하고 명확한 기술 문서 문체로 번역"},
	}
)

func (a *App) syncSettingsDraftControls(section core.SettingsSection) {
	switch section {
	case core.SettingsGeneral:
		a.AppearanceSel = max(0, slices.Index(appearanceValues, a.SettingsDraft.Appearance))
		a.HistoryRetentionSel = historyRetentionName(a.SettingsDraft.History.RetentionDays)
	case core.SettingsTranslation:
		i := max(0, slices.Index(promptLanguageValues, a.SettingsDraft.Prompt.Language))
		a.PromptLanguageSel = promptLanguageLabels[i]
		a.OCREngineSel = max(0, slices.Index(ocrEngineValues, a.SettingsDraft.OCREngine))
	}
}

func (a *App) resetSettingsDraft(section core.SettingsSection) {
	a.SettingsDraft.Revert(section, a.settings)
	a.syncSettingsDraftControls(section)
}

func (a *App) resetSettingsDraftToDefaults(section core.SettingsSection) {
	a.SettingsDraft.ResetToDefaults(section)
	a.syncSettingsDraftControls(section)
}

func (a *App) applyRecommendedServerTuning() {
	a.Mu.Lock()
	threads, gpuLayers := core.RecommendedServerTuning(a.SystemSpecs, runtime.NumCPU())
	a.ServerForm.Threads = strconv.Itoa(threads)
	a.ServerForm.GPULayers = strconv.Itoa(gpuLayers)
	a.Notice = fmt.Sprintf("내 PC 권장값(스레드 %d, GPU 레이어 %d)을 적용했습니다. 저장하면 반영됩니다.", threads, gpuLayers)
	a.Mu.Unlock()
	a.Invalidate()
}

func (a *App) saveEngineSettingsAndRestart() {
	a.Mu.Lock()
	if a.Streaming {
		a.Notice = "번역 중에는 엔진 설정을 변경할 수 없습니다."
		a.Mu.Unlock()
		a.Invalidate()
		return
	}
	next, err := a.SettingsDraft.Apply(core.SettingsEngine, a.settings)
	if err != nil {
		a.Notice = err.Error()
		a.Mu.Unlock()
		a.Invalidate()
		return
	}
	if err := next.Save(a.paths.SettingsFile()); err != nil {
		a.Notice = fmt.Sprintf("설정을 저장하지 못했습니다: %v", err)
		a.Mu.Unlock()
		a.Invalidate()
		return
	}
	a.settings.Server = next.Server
	a.resetSettingsDraft(core.SettingsEngine)
	a.Notice = "엔진 설정을 저장하고 엔진을 재시작합니다."
	a.Mu.Unlock()
	a.RestartEngine()
}

func (a *App) browseRuntimePath() {
	a.Mu.Lock()
	current := strings.TrimSpace(a.ServerForm.RuntimePath)
	defaultDir := a.paths.RuntimeDir()
	a.Mu.Unlock()
	if current != "" {
		if dir := filepath.Dir(current); dir != "" {
			defaultDir = dir
		}
	}
	parent := a.window()
	go func() {
		opts := mygo.OpenDialogOptions{
			Parent:      parent,
			Title:       "llama-server 실행 파일 선택",
			DefaultPath: defaultDir,
		}
		if runtime.GOOS == "windows" {
			opts.Filters = []mygo.FileFilter{{Name: "실행 파일", Extensions: []string{"exe"}}}
		}
		picked, err := mygo.Dialog.Open(opts)
		if err != nil || len(picked) == 0 {
			return
		}
		a.applyBrowsedRuntimePath(picked[0])
	}()
}

func (a *App) applyBrowsedRuntimePath(path string) {
	path = strings.TrimSpace(path)
	if path == "" {
		return
	}
	if !core.IsLocalRuntime(path) {
		a.Mu.Lock()
		a.Notice = core.ServerBinary() + " 파일을 선택하세요."
		a.Mu.Unlock()
		a.Invalidate()
		return
	}
	a.Mu.Lock()
	a.ServerForm.RuntimePath = path
	a.Notice = ""
	a.Mu.Unlock()
	a.Invalidate()
}

func (a *App) openFolder(dir string) {
	if strings.TrimSpace(dir) == "" {
		return
	}
	go func() {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			a.Mu.Lock()
			a.Notice = fmt.Sprintf("폴더를 열지 못했습니다: %v", err)
			a.Mu.Unlock()
			a.Invalidate()
			return
		}
		if err := mygo.Shell.OpenPath(dir); err != nil {
			a.Mu.Lock()
			a.Notice = fmt.Sprintf("폴더를 열지 못했습니다: %v", err)
			a.Mu.Unlock()
			a.Invalidate()
		}
	}()
}

func (a *App) engineSettingsLocked() bool {
	return a.EngineState.IsReady() || a.EngineState.IsBusy() || a.Streaming
}

func (a *App) saveSettingsSection(section core.SettingsSection) {
	a.Mu.Lock()
	saved, err := a.commitSettingsSection(section, a.registerHotkey)
	if err != nil {
		a.Notice = err.Error()
	}
	a.Mu.Unlock()
	if saved && section == core.SettingsGeneral {
		mygo.Theme.SetSource(a.themeSource())
		a.applyDesktop()
	}
	a.Invalidate()
}

// Caller holds Mu through validation and persistence.
func (a *App) commitSettingsSection(section core.SettingsSection, registerHotkey func(core.HotkeySettings) error) (bool, error) {
	if section == core.SettingsEngine && a.engineSettingsLocked() {
		return false, fmt.Errorf("엔진을 중지한 뒤 설정을 저장하세요.")
	}
	next, err := a.SettingsDraft.Apply(section, a.settings)
	if err != nil {
		return false, err
	}
	hotkeyChanged := section == core.SettingsGeneral && a.SettingsDraft.HotkeyChanged(a.settings.Hotkey)
	var hotkeyErr error
	if hotkeyChanged {
		if hotkeyErr = registerHotkey(next.Hotkey); hotkeyErr != nil {
			_ = registerHotkey(a.settings.Hotkey)
			next.Hotkey = a.settings.Hotkey
		}
	}
	if err := next.Save(a.paths.SettingsFile()); err != nil {
		if hotkeyChanged && hotkeyErr == nil {
			_ = registerHotkey(a.settings.Hotkey)
		}
		return false, errors.Join(hotkeyErr, fmt.Errorf("설정을 저장하지 못했습니다: %v", err))
	}
	switch section {
	case core.SettingsGeneral:
		a.settings.Appearance, a.settings.AccentColor, a.settings.UIScale = next.Appearance, next.AccentColor, next.UIScale
		a.settings.Desktop = next.Desktop
		a.settings.History, a.settings.Hotkey = next.History, next.Hotkey
		if !a.historyFailed {
			a.pruneHistoryLocked()
		}
	case core.SettingsTranslation:
		a.settings.Prompt, a.settings.OCR = next.Prompt, next.OCR
	case core.SettingsEngine:
		a.settings.Server = next.Server
		a.Notice = "엔진 설정을 저장했습니다. 다음 엔진 시작부터 적용됩니다."
	}
	if hotkeyErr == nil {
		a.resetSettingsDraft(section)
	}
	return true, hotkeyErr
}

func hotkeyAccelerator(combo *core.HotkeyCombo) string {
	if combo != nil && combo.IsValid() {
		return comboToAccelerator(*combo)
	}
	return comboToAccelerator(core.DefaultHotkeyCombo())
}

func (a *App) settingsView(c *ui.Context) {
	theme := c.Theme()
	pane, side := ui.Hex("#F6F6F6"), ui.Hex("#F2F2F2")
	if theme.Dark {
		pane, side = theme.Surface, theme.Background
	}
	ui.Row(c).Fill().AlignItems(ui.Stretch).BorderWidth(1, 0, 0, 0).BorderColor(theme.Border).Children(func() {
		a.settingsSidebar(c, side)
		ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Background(pane).Children(func() {
			section := a.settingsSection
			info := settingsSections[section]
			ui.Scroll(c.Key(info.nav)).Grow(1).MinHeight(0).Padding(22, 24).Gap(12).Children(func() {
				ui.Text(c, info.title).FontSize(19).Bold()
				switch section {
				case core.SettingsGeneral:
					a.generalSettingsView(c)
				case core.SettingsTranslation:
					a.translationSettingsView(c)
				case core.SettingsEngine:
					a.engineSettingsView(c)
				}
			})
			a.settingsFooter(c, section, info.title)
		})
	})
}

func (a *App) settingsSidebar(c *ui.Context, background ui.Color) {
	theme := c.Theme()
	ui.Column(c).Width(164).Shrink(0).Padding(18, 10).Gap(8).
		Background(background).BorderWidth(0, 1, 0, 0).BorderColor(theme.Border).Children(func() {
		ui.Text(c, "설정").Padding(0, 8, 6).FontSize(17).Bold()
		for i, info := range settingsSections {
			section := core.SettingsSection(i)
			if section == core.SettingsEngine {
				ui.Divider(c)
			}
			selected := section == a.settingsSection
			button := ui.ButtonBase(c.Key(info.nav)).Label(info.nav).Selected(selected).
				FillWidth().Height(36).PaddingX(9).Radius(5)
			if selected {
				button.Background(theme.Accent.Alpha(0.12))
			} else if button.Hovered() {
				button.Background(theme.SurfaceHover)
			}
			button.Children(func() {
				ui.Row(c).FillWidth().Gap(4).AlignItems(ui.Center).Children(func() {
					name := ui.Text(c, info.nav).FontSize(13).Grow(1)
					if selected {
						name.Bold().TextColor(theme.Accent)
					}
					if section == core.SettingsEngine {
						ui.Text(c, "고급").FontSize(10).TextColor(theme.TextMuted).
							Padding(2, 5).Background(theme.Surface).Radius(4)
					}
				})
			})
			if button.Clicked() && !selected {
				if a.HotkeyRecording {
					a.cancelHotkeyRecording()
				}
				a.settingsSection = section
			}
		}
	})
}

func (a *App) settingsFooter(c *ui.Context, section core.SettingsSection, title string) {
	a.Mu.Lock()
	dirty := a.SettingsDraft.DirtyCount(section, a.settings)
	isDefault := a.SettingsDraft.IsDefault(section)
	engineRunning := a.EngineState.IsReady() || a.EngineState.IsBusy()
	streaming := a.Streaming
	a.Mu.Unlock()
	theme := c.Theme()
	ui.Row(c).Padding(12, 24).Gap(8).AlignItems(ui.Center).
		Background(theme.Background).BorderWidth(1, 0, 0, 0).BorderColor(theme.Border).Children(func() {
		color := theme.TextMuted
		if dirty != 0 {
			color = theme.Accent
		}
		ui.Text(c, "●").FontSize(9).TextColor(color)
		ui.Text(c, fmt.Sprintf("저장하지 않은 변경 사항 %d개", dirty)).FontSize(12).TextColor(theme.TextMuted)
		ui.Box(c).Grow(1)
		if ui.Button(c, "기본값 복원").Disabled(isDefault).Clicked() {
			if a.HotkeyRecording {
				a.cancelHotkeyRecording()
			}
			a.Mu.Lock()
			a.resetSettingsDraftToDefaults(section)
			a.Mu.Unlock()
			a.Invalidate()
		}
		if ui.Button(c, "변경 취소").Disabled(dirty == 0).Clicked() {
			if a.HotkeyRecording {
				a.cancelHotkeyRecording()
			}
			a.Mu.Lock()
			a.resetSettingsDraft(section)
			a.Mu.Unlock()
			a.Invalidate()
		}
		saveLabel := title + " 설정 저장"
		restartEngine := section == core.SettingsEngine && engineRunning
		if restartEngine {
			saveLabel = "저장 후 엔진 재시작"
		}
		if ui.PrimaryButton(c, saveLabel).
			Disabled(dirty == 0 || (section == core.SettingsEngine && streaming)).Clicked() {
			if a.HotkeyRecording {
				a.cancelHotkeyRecording()
			}
			if restartEngine {
				a.saveEngineSettingsAndRestart()
			} else {
				a.saveSettingsSection(section)
			}
		}
	})
}

func settingsCard(c *ui.Context, children func()) {
	theme := c.Theme()
	ui.Column(c).FillWidth().Radius(8).Border(1, theme.Border).Background(theme.Background).Children(children)
}

func settingsRow(c *ui.Context, label, description string, muted bool, control func()) {
	theme := c.Theme()
	ui.Row(c.Key(label)).Padding(10, 14).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
			title := ui.Text(c, label).FontSize(13).Bold()
			if muted {
				title.TextColor(theme.TextMuted)
			}
			if description != "" {
				ui.Text(c, description).FontSize(11).TextColor(theme.TextMuted)
			}
		})
		control()
	})
}

func settingsSwitch(c *ui.Context, label, description string, value *bool) {
	settingsRow(c, label, description, false, func() {
		ui.Switch(c, value).Label(label).Shrink(0)
	})
}

func settingsDivider(c *ui.Context) {
	ui.Box(c).PaddingX(14).Children(func() {
		ui.Divider(c)
	})
}

func (a *App) generalSettingsView(c *ui.Context) {
	d := &a.SettingsDraft
	if appUpdateSupported {
		a.appUpdateView(c)
	}
	settingsCard(c, func() {
		settingsRow(c, "테마", "", false, func() {
			ui.Segmented(c, &a.AppearanceSel, appearanceLabels...).Label("테마").Shrink(0)
			d.Appearance = appearanceValues[a.AppearanceSel]
		})
		settingsDivider(c)
		settingsRow(c, "포인트 컬러", "", false, func() {
			a.accentColorControl(c)
		})
		settingsDivider(c)
		settingsRow(c, "화면 배율", fmt.Sprintf("%d~%d%%", core.UIScaleMin, core.UIScaleMax), false, func() {
			a.uiScaleControl(c)
		})
		settingsDivider(c)
		settingsSwitch(c, "창을 닫아도 트레이에 유지", "", &d.Desktop.KeepInTray)
		settingsDivider(c)
		settingsSwitch(c, "Windows 시작 시 자동 실행", "", &d.Desktop.StartWithWindows)
	})
	settingsCard(c, func() {
		settingsRow(c, "선택한 텍스트 번역", "", false, func() {
			a.hotkeySettingsControl(c)
		})
		if winapi.SupportsDoubleTap {
			settingsDivider(c)
			const label = "복사 단축키 두 번 누르기"
			combo := comboToAccelerator(a.settings.Hotkey.DoubleTapCombo())
			settingsRow(c, label, combo+" 빠르게 두 번", !d.HotkeyEnabled, func() {
				ui.Switch(c, &d.DoubleTapEnabled).Label(label).Shrink(0).Disabled(!d.HotkeyEnabled)
			})
		}
	})
	settingsCard(c, func() {
		settingsSwitch(c, "번역 히스토리 저장", "", &d.History.Enabled)
		settingsDivider(c)
		settingsRow(c, "보관 기간", "", !d.History.Enabled, func() {
			ui.Select(c, &a.HistoryRetentionSel, historyRetentionLabels).Label("보관 기간").Width(120).Disabled(!d.History.Enabled)
			d.History.RetentionDays = historyRetentionValues[max(0, slices.Index(historyRetentionLabels, a.HistoryRetentionSel))]
		})
	})
	settingsCard(c, func() {
		settingsRow(c, "데이터 · 로그 폴더", a.paths.Root(), false, func() {
			ui.Row(c).Shrink(0).Gap(6).AlignItems(ui.Center).Children(func() {
				if ui.Button(c.Key("open-root"), "데이터 폴더").Clicked() {
					a.openFolder(a.paths.Root())
				}
				if ui.Button(c.Key("open-models"), "모델 폴더").Clicked() {
					a.openFolder(a.paths.ModelsDir())
				}
				if ui.Button(c.Key("open-logs"), "로그 폴더").Clicked() {
					a.openFolder(a.paths.LogsDir())
				}
			})
		})
	})
}

func (a *App) uiScaleControl(c *ui.Context) {
	d := &a.SettingsDraft
	scale := int(d.UIScale)
	if scale == 0 {
		scale = core.UIScaleDefault
	}
	scale = core.ClampUIScale(scale)
	ui.Row(c).Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
		if ui.Button(c, "−").Label("화면 배율 줄이기").Tooltip("화면 배율 줄이기").
			Disabled(scale <= core.UIScaleMin).Clicked() {
			d.UIScale = core.UIScale(core.ZoomUIScale(scale, core.ZoomOut))
		}
		ui.Text(c, fmt.Sprintf("%d%%", scale)).FontSize(12).Width(44).TextAlign(ui.Center)
		if ui.Button(c, "+").Label("화면 배율 키우기").Tooltip("화면 배율 키우기").
			Disabled(scale >= core.UIScaleMax).Clicked() {
			d.UIScale = core.UIScale(core.ZoomUIScale(scale, core.ZoomIn))
		}
		if ui.Button(c, "초기화").Tooltip("기본 화면 배율로 되돌리기").Clicked() {
			d.UIScale = core.UIScale(core.UIScaleDefault)
		}
	})
}

func (a *App) accentColorControl(c *ui.Context) {
	d := &a.SettingsDraft
	theme := c.Theme()
	current := accentOptionFor(d.AccentColor)
	if d.AccentColor != current.Value {
		d.AccentColor = current.Value
	}
	ui.Row(c).Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, current.Label).FontSize(12).TextColor(theme.TextMuted)
		ui.RadioGroup(c.Key("accent-swatches"), func() {
			for _, opt := range accentOptions {
				selected := current.Value == opt.Value
				btn := ui.RadioBase(c.Key("accent-"+string(opt.Value)), &d.AccentColor, opt.Value).
					Label(opt.Label).
					Tooltip(opt.Label).
					Width(26).Height(26).
					Radius(13).
					Padding(2).
					AlignItems(ui.Center).
					Background(theme.Background)
				if selected {
					btn.Border(2, theme.Text)
				} else if btn.Hovered() {
					btn.Border(1, theme.TextMuted)
				} else {
					btn.Border(1, theme.Border)
				}
				btn.Children(func() {
					ui.Box(c).Width(18).Height(18).Radius(9).Background(opt.Swatch)
				})
			}
		}).Row().Shrink(0).Gap(6).AlignItems(ui.Center).Label("포인트 컬러")
	})
}

func (a *App) hotkeySettingsControl(c *ui.Context) {
	d := &a.SettingsDraft
	theme := c.Theme()
	ui.Row(c).Shrink(0).Gap(9).AlignItems(ui.Center).Children(func() {
		if !a.HotkeyRecording {
			ui.Row(c.Key("chips")).Gap(3).Children(func() {
				for _, key := range strings.Split(hotkeyAccelerator(d.HotkeyCombo), "+") {
					ui.Text(c, key).FontSize(11).Padding(2, 5).Radius(4).Border(1, theme.Border).Background(theme.Surface)
				}
			})
		}
		label := "변경"
		if a.HotkeyRecording {
			label = "단축키를 눌러 주세요 · Esc 취소"
		}
		button := ui.Button(c.Key("record"), label).Disabled(!d.HotkeyEnabled).HandleInput(a.recordHotkeyInput)
		if a.HotkeyRecording {
			button.Focus()
		}
		if button.Clicked() {
			if a.HotkeyRecording {
				a.cancelHotkeyRecording()
			} else {
				a.startHotkeyRecording()
			}
		}
		ui.Switch(c.Key("enabled"), &d.HotkeyEnabled).Label("선택한 텍스트 번역")
		if !d.HotkeyEnabled && a.HotkeyRecording {
			a.cancelHotkeyRecording()
		}
	})
}

func (a *App) translationSettingsView(c *ui.Context) {
	prompt := &a.SettingsDraft.Prompt
	settingsCard(c, func() {
		settingsRow(c, "지시문 언어", "", false, func() {
			ui.Select(c, &a.PromptLanguageSel, promptLanguageLabels).Label("지시문 언어").Width(120)
			prompt.Language = promptLanguageValues[max(0, slices.Index(promptLanguageLabels, a.PromptLanguageSel))]
		})
		settingsDivider(c)
		settingsSwitch(c, "구분자 원형 보존", "", &prompt.PreserveDelimiters)
		settingsDivider(c)
		settingsSwitch(c, "번역 후 설명 추가", "", &prompt.Explain)
	})
	// Without a built-in recognizer there is nothing to choose.
	if builtinOCR {
		settingsCard(c, func() {
			description := ""
			if a.SettingsDraft.OCREngine == core.OCRLocal {
				description = core.LocalOCRModel.Name + " · 모델 탭에서 다운로드"
				if core.LocalOCRModel.Installed(a.paths.OCRModelsDir()) {
					description = core.LocalOCRModel.Name + " · 설치됨"
				}
			}
			settingsRow(c, "글자 인식", description, false, func() {
				ui.Segmented(c, &a.OCREngineSel, ocrEngineLabels...).Label("글자 인식").Shrink(0)
				a.SettingsDraft.OCREngine = ocrEngineValues[a.OCREngineSel]
			})
			settingsDivider(c)
			settingsSwitch(c, "실패하면 다른 방식으로 다시 읽기", "우선 엔진이 실패하거나 글자를 찾지 못하면 다른 방식으로 다시 읽습니다.", &a.SettingsDraft.OCRFallback)
		})
	}
	settingsCard(c, func() {
		settingsRow(c, "스타일 지시문", "", false, func() {
			ui.Column(c).Shrink(0).Gap(6).Children(func() {
				ui.TextArea(c, &prompt.Style).Label("스타일 지시문").FillWidth().Height(62)
				ui.Row(c.Key("style-presets")).Gap(4).AlignItems(ui.Center).Children(func() {
					for _, preset := range stylePresets {
						if ui.Button(c.Key("preset-"+preset.label), preset.label).Clicked() {
							prompt.Style = preset.prompt
						}
					}
					if strings.TrimSpace(prompt.Style) != "" {
						if ui.Button(c.Key("preset-clear"), "비우기").Clicked() {
							prompt.Style = ""
						}
					}
				})
			})
		})
	})
	settingsCard(c, func() {
		settingsSwitch(c, "용어집 사용", "", &prompt.UseGlossary)
		if prompt.UseGlossary {
			settingsDivider(c)
			settingsRow(c, "용어집", "원문 => 번역 (줄바꿈 구분)", false, func() {
				ui.TextArea(c, &prompt.Glossary).Label("용어집").Width(260).Height(92)
			})
		}
	})
}

func (a *App) engineSettingsView(c *ui.Context) {
	form := &a.ServerForm
	a.Mu.Lock()
	specs := a.SystemSpecs
	a.Mu.Unlock()
	threads, gpuLayers := core.RecommendedServerTuning(specs, runtime.NumCPU())
	settingsCard(c, func() {
		settingsRow(c, "런타임 경로", "비우면 자동 탐색", false, func() {
			ui.Row(c).Shrink(0).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.TextInput(c, &form.RuntimePath).Label("런타임 경로").Width(200)
				if ui.Button(c.Key("browse-runtime"), "찾아보기").Clicked() {
					a.browseRuntimePath()
				}
			})
		})
		settingsDivider(c)
		settingsSwitch(c, "엔진 자동 시작", "", &form.AutoStart)
	})
	settingsCard(c, func() {
		gpuDesc := "CPU 전용 (0)"
		if gpuLayers < 0 {
			gpuDesc = "GPU 자동 오프로드 (-1)"
		}
		tuningDesc := fmt.Sprintf("권장값: 스레드 %d · %s", threads, gpuDesc)
		if summary := specs.Summary(); summary != "" {
			tuningDesc = summary + " · " + tuningDesc
		}
		settingsRow(c, "내 PC 권장 성능 설정", tuningDesc, false, func() {
			if ui.Button(c.Key("apply-pc-tuning"), "권장값 적용").Clicked() {
				a.applyRecommendedServerTuning()
			}
		})
		for _, field := range []struct {
			label, description string
			value              *string
		}{
			{"포트", "1024~65535", &form.Port},
			{"컨텍스트 크기", "512~32768", &form.CtxSize},
			{"스레드", "1~64", &form.Threads},
			{"GPU 레이어", "-1 자동 / 0 CPU / 최대 256", &form.GPULayers},
		} {
			settingsDivider(c)
			settingsRow(c, field.label, field.description, false, func() {
				ui.TextInput(c, field.value).Label(field.label).Width(120)
			})
		}
	})
}
