package app

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"offline-translator/internal/core"
)

// languageNames is the select option list.
func languageNames() []string {
	names := make([]string, len(core.Languages))
	for i, lang := range core.Languages {
		names[i] = lang.NameKo
	}
	return names
}

// sourceLanguageNames is the source select option list: the detect-language
// entry followed by every language.
func sourceLanguageNames() []string {
	names := make([]string, 0, len(core.Languages)+1)
	names = append(names, autoSourceLabel)
	for _, lang := range core.Languages {
		names = append(names, lang.NameKo)
	}
	return names
}

// appearanceNames is the appearance select option list.
var appearanceNames = []string{"시스템", "라이트", "다크"}

// promptLanguageNames is the instruction-language select option list.
var promptLanguageNames = []string{"자동", "영어", "중국어"}

// actionInset aligns the bottom-right actions across tabs.
const actionInset = 12

const autoModelLabel = "자동 선택 (권장 모델 우선)"

// appFontFamily is the family of the embedded Pretendard Variable the
// whole frame takes.
const appFontFamily = "Pretendard Variable"

// applyAppFont makes the frame build with the embedded Pretendard
// Variable: widgets created after the call take its font, where they set
// none of their own.
func applyAppFont(c *ui.Context) {
	t := *c.Theme()
	t.Font = appFontFamily
	c.SetTheme(&t)
}

// view is the root of the whole window: a tab row and the active tab surface.
func (a *App) view(c *ui.Context) {
	applyAppFont(c)
	a.noticeLock()
	a.Mu.Lock()
	tab := a.Tab
	notice := a.Notice
	a.Notice = ""
	a.Mu.Unlock()
	if strings.TrimSpace(notice) != "" {
		c.Toast(notice)
	}
	if a.HotkeyRecording && tab != tabSettings {
		a.cancelHotkeyRecording()
	}
	if tab == tabTranslate {
		c.OnShortcut(ui.Ctrl, ui.KeyEnter, func() {
			if !a.isStreaming() {
				a.StartTranslate()
			}
		})
	}

	ui.Column(c).Fill().Children(func() {
		a.navBar(c)
		ui.Box(c).Grow(1).MinHeight(0).Children(func() {
			switch tab {
			case tabTranslate:
				a.translateView(c)
			case tabModels:
				a.modelsView(c)
			case tabSettings:
				a.settingsView(c)
			case tabHistory:
				a.historyView(c)
			}
		})
	})
}

// navBar puts the engine state at the right end of the tab row.
func (a *App) navBar(c *ui.Context) {
	ui.Row(c).PaddingX(10).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Tabs(c, &a.Tab, "번역", "모델", "설정", "히스토리")
		ui.Box(c).Grow(1) // Spacer pushing the engine state right.
		state := a.engineStateView()
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "●").FontSize(11).TextColor(engineStatusColor(state.Kind, c.Theme()))
			ui.Text(c, a.EngineLabel()).FontSize(11)
		})
		if a.isStreaming() {
			ui.Spinner(c)
			ui.Text(c, "번역 중").FontSize(11)
		}
		if a.isDownloading() {
			ui.Spinner(c)
			ui.Text(c, a.progress().Label()).FontSize(11)
		}
	})
}

// engineStatusColor uses theme colors so the indicator remains legible in both themes.
func engineStatusColor(kind core.EngineStateKind, theme *ui.Theme) ui.Color {
	switch kind {
	case core.EngineReady:
		return theme.Success
	case core.EngineStarting:
		return theme.Warning
	case core.EngineFailed:
		return theme.Danger
	default:
		return theme.TextMuted
	}
}

func (a *App) isStreaming() bool {
	a.Mu.Lock()
	defer a.Mu.Unlock()
	return a.Streaming
}

func (a *App) isDownloading() bool {
	a.Mu.Lock()
	defer a.Mu.Unlock()
	return a.DownloadID != ""
}

func (a *App) progress() core.DownloadProgress {
	a.Mu.Lock()
	defer a.Mu.Unlock()
	return a.Download
}

// translateView keeps source and result actions beside their respective editors.
func (a *App) translateView(c *ui.Context) {
	theme := c.Theme()
	streaming := a.isStreaming()
	ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "번역").FontSize(18).Bold()
			ui.Text(c, "이 컴퓨터에서 처리").FontSize(11).TextColor(theme.TextMuted)
			ui.Box(c).Grow(1)
			ui.Text(c, "글자 크기").FontSize(11).TextColor(theme.TextMuted)
			if ui.Button(c, "A−").Tooltip("글자 크기 줄이기").Clicked() {
				a.zoomText(core.ZoomOut)
			}
			ui.Text(c, fmt.Sprintf("%d px", a.textSize())).FontSize(11)
			if ui.Button(c, "A+").Tooltip("글자 크기 키우기").Clicked() {
				a.zoomText(core.ZoomIn)
			}
			if ui.Button(c, "초기화").Tooltip("기본 글자 크기로 되돌리기").Clicked() {
				a.zoomText(core.ZoomReset)
			}
		})
		ui.Row(c).Grow(1).MinHeight(0).Gap(12).AlignItems(ui.Stretch).Children(func() {
			ui.Column(c.Key("source-panel")).Grow(1).MinWidth(0).MinHeight(0).Padding(12).Gap(8).
				Radius(10).Border(1, theme.Border).Background(theme.Background).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "원문").FontSize(11).TextColor(theme.TextMuted)
					ui.Select(c, &a.SourceSelName, sourceLanguageNames()).Width(126).OnChange(a.syncLanguageSelects)
					ui.Box(c).Grow(1)
					if ui.Button(c, "붙여넣기").Disabled(streaming).Clicked() {
						text := strings.ReplaceAll(c.Services().ReadClipboard(), "\r\n", "\n")
						if strings.TrimSpace(text) != "" {
							a.SourceText = text
						} else {
							a.Mu.Lock()
							a.Notice = "클립보드에 붙여넣을 텍스트가 없습니다."
							a.Mu.Unlock()
						}
					}
				})
				ui.Box(c).Height(1).Background(theme.Border)
				ui.TextArea(c.Key("source-editor"), &a.SourceText).
					Placeholder("번역할 텍스트를 입력하거나 붙여넣으세요…").
					FontSize(float32(a.textSize())).Background(theme.Background).
					Border(0, theme.Border).Grow(1).MinHeight(60)
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, fmt.Sprintf("%d자", utf8.RuneCountInString(a.SourceText))).FontSize(11).TextColor(theme.TextMuted)
					ui.Box(c).Grow(1)
					if ui.Button(c, "지우기").Disabled(streaming || a.SourceText == "").Clicked() {
						a.SourceText = ""
					}
				})
			})
			ui.Column(c.Key("result-panel")).Label("번역 결과 패널").Grow(1).MinWidth(0).MinHeight(0).Padding(12).Gap(8).
				Radius(10).Border(1, theme.Border).Background(theme.Background).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "번역").FontSize(11).TextColor(theme.TextMuted)
					ui.Select(c, &a.TargetSelName, languageNames()).Width(126).OnChange(a.syncLanguageSelects)
					ui.Box(c).Grow(1)
					if ui.Button(c, "결과 복사").Disabled(strings.TrimSpace(a.OutputText) == "").Clicked() {
						a.CopyTranslation()
					}
				})
				ui.Box(c).Height(1).Background(theme.Border)
				ui.TextArea(c.Key("result-editor"), &a.OutputText).
					Placeholder("번역 결과가 여기에 표시됩니다.").FontSize(float32(a.textSize())).
					Background(theme.Background).Border(0, theme.Border).Grow(1).MinHeight(60)
				a.explanationView(c)
			})
		})
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			if ui.Button(c, "언어 바꾸기 ⇄").Disabled(streaming).Clicked() {
				a.SwapLanguages()
			}
			ui.Box(c).Grow(1)
			if stats := a.statsText(); stats != "" {
				ui.Text(c, stats).FontSize(11).TextColor(theme.TextMuted)
			}
			if streaming {
				if ui.Button(c, "중지").Clicked() {
					a.CancelTranslate()
				}
			} else if ui.PrimaryButton(c, "번역하기").Tooltip("Ctrl+Enter").Clicked() {
				a.StartTranslate()
			}
		})
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "원문과 번역문은 외부 서버로 전송되지 않습니다.").FontSize(11).TextColor(theme.TextMuted)
			ui.Box(c).Grow(1)
			a.Mu.Lock()
			historyEnabled := a.settings.History.Enabled
			a.Mu.Unlock()
			label := "히스토리 저장 꺼짐"
			if historyEnabled {
				label = "히스토리 저장 켜짐"
			}
			ui.Text(c, label).FontSize(11).TextColor(theme.TextMuted)
		})
	})
}

// explanationView lists the translation notes under the editors while they
// stream in or once they are done; it is absent when there are none.
func (a *App) explanationView(c *ui.Context) {
	a.Mu.Lock()
	notes := append([]string(nil), a.ExplainNotes...)
	explaining := a.Explaining
	// Notes explain one translation; once it is edited or replaced they no
	// longer match the text on screen.
	current := a.OutputText == a.ExplainFor
	a.Mu.Unlock()
	if !current || (len(notes) == 0 && !explaining) {
		return
	}
	theme := c.Theme()
	ui.Column(c).MinHeight(0).Gap(6).Children(func() {
		ui.Box(c).Height(1).Background(theme.Border)
		ui.Row(c).Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "번역 설명").Bold().FontSize(11)
			if explaining {
				ui.Text(c, "설명 생성 중…").FontSize(11).TextColor(theme.TextMuted)
			} else {
				ui.Text(c, fmt.Sprintf("%d개", len(notes))).FontSize(11).TextColor(theme.TextMuted)
			}
			ui.Box(c).Grow(1)
			label := "펼치기"
			if a.ExplainExpanded {
				label = "접기"
			}
			if ui.Button(c, label).Clicked() {
				a.ExplainExpanded = !a.ExplainExpanded
			}
		})
		if a.ExplainExpanded {
			ui.Scroll(c).Label("번역 설명 본문").MinHeight(0).MaxHeight(120).Padding(8).Gap(6).Radius(6).Background(theme.Surface).Selectable().Children(func() {
				for _, note := range notes {
					ui.Text(c, "• "+note).FontSize(float32(a.textSize() - 1))
				}
			})
		}
	})
}

// modelsView groups the engine controls and downloadable models in a scrollable page.
func (a *App) modelsView(c *ui.Context) {
	theme := c.Theme()
	ui.Scroll(c).Fill().Padding(16).Gap(12).Children(func() {
		ui.Column(c).Gap(4).Children(func() {
			ui.Text(c, "모델 관리").FontSize(18).Bold()
		})

		state := a.engineStateView()
		ui.Column(c).Padding(12).Gap(8).Radius(8).Border(1, theme.Border).Background(theme.Surface).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "번역 엔진").Bold()
				ui.Text(c, state.Label()).FontSize(11).TextColor(theme.TextMuted)
				ui.Box(c).Grow(1)
				if state.IsReady() || state.IsBusy() {
					if ui.Button(c, "엔진 중지").Clicked() {
						a.StopEngine()
					}
				} else if ui.PrimaryButton(c, "엔진 시작").Clicked() {
					a.StartEngine()
				}
			})
			model := a.selectedModelShort()
			if model == "" {
				model = "선택된 모델 없음"
			}
			ui.Text(c, "현재 모델 · "+model).FontSize(11).TextColor(theme.TextMuted)
			a.Mu.Lock()
			options := append([]string{autoModelLabel}, a.ModelFiles...)
			a.Mu.Unlock()
			if a.ModelSel != autoModelLabel && !containsModel(options, a.ModelSel) {
				options = append(options, a.ModelSel)
			}
			ui.Select(c, &a.ModelSel, options).Label("사용할 모델").FillWidth()
			ui.Text(c, "엔진을 중지한 뒤 모델을 적용하세요. 자동 선택은 models 폴더를 사용합니다.").FontSize(11).TextColor(theme.TextMuted)
			ui.Row(c).Gap(8).Children(func() {
				if ui.Button(c, "목록 새로고침").Clicked() {
					a.refreshLocalModels()
				}
				if ui.Button(c, "모델 적용").Disabled(state.IsReady() || state.IsBusy() || a.isStreaming()).Clicked() {
					a.applyModelSelection()
				}
			})
			if detail, ok := a.engineFailure(); ok {
				ui.Text(c, detail).FontSize(11).TextColor(theme.Danger)
			}
			if tail := a.engineLogTail(); tail != "" {
				ui.Text(c, "서버 로그").FontSize(11).Bold()
				log := tail
				ui.TextArea(c, &log).Height(100)
			}
		})

		ui.Column(c).Gap(4).Children(func() {
			ui.Text(c, "공식 모델 카탈로그").Bold()
			ui.Text(c, "Tencent Hy-MT3 · Hy-MT2 GGUF · 모델 크기와 권장 사양을 확인하세요.").FontSize(11).TextColor(theme.TextMuted)
		})
		for _, option := range core.Catalog {
			installed := a.installedOption(option)
			a.Mu.Lock()
			downloading := a.DownloadID == option.ID
			a.Mu.Unlock()
			ui.Column(c.Key(option.ID)).Padding(12).Gap(6).Radius(8).Border(1, theme.Border).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, option.FileName()).FontSize(12).Bold().Grow(1).MinWidth(0)
					if option.Recommended {
						ui.Text(c, "권장").FontSize(11).TextColor(theme.Accent)
					}
					ui.Text(c, option.SizeLabel()).FontSize(11).TextColor(theme.TextMuted)
					switch {
					case downloading:
						if ui.Button(c, "취소").Clicked() {
							a.CancelDownload()
						}
					case installed:
						ui.Text(c, "설치됨").FontSize(11).TextColor(theme.Success)
					case a.isDownloading():
						ui.Text(c, "대기 중").FontSize(11).TextColor(theme.TextMuted)
					default:
						if ui.Button(c, "내려받기").Clicked() {
							a.StartDownload(option)
						}
					}
				})
				ui.Text(c, option.Note).FontSize(11).TextColor(theme.TextMuted)
				if downloading {
					progress := a.progress()
					ui.Progress(c, progress.Fraction()).FillWidth()
					ui.Text(c, progress.Label()).FontSize(11).TextColor(theme.TextMuted)
				}
			})
		}
	})
}

// settingsView is the preferences surface. Checkboxes bind settings fields
// directly; the 저장 button persists and re-applies them.
func (a *App) settingsView(c *ui.Context) {
	a.Mu.Lock()
	if a.AppearanceSel == "" {
		a.AppearanceSel = appearanceName(a.settings.Appearance)
	}
	keepInTray := &a.settings.Desktop.KeepInTray
	startWithWindows := &a.settings.Desktop.StartWithWindows
	hotkeyEnabled := &a.settings.Hotkey.Enabled
	delimiters := &a.settings.Prompt.PreserveDelimiters
	explain := &a.settings.Prompt.Explain
	useGlossary := &a.settings.Prompt.UseGlossary
	glossary := &a.settings.Prompt.Glossary
	style := &a.settings.Prompt.Style
	a.Mu.Unlock()

	theme := c.Theme()
	ui.Column(c).Fill().Children(func() {
		ui.Scroll(c).Grow(1).MinHeight(0).Padding(16).Gap(12).Children(func() {
			ui.Column(c).Gap(4).Children(func() {
				ui.Text(c, "설정").FontSize(18).Bold()
			})
			a.engineSettingsView(c)
			ui.Column(c).Padding(14).Gap(10).Radius(8).Border(1, theme.Border).Background(theme.Surface).Children(func() {
				ui.Text(c, "화면 및 시작").Bold()
				ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "테마").FontSize(12)
					ui.Select(c, &a.AppearanceSel, appearanceNames).Width(160)
				})
				ui.Checkbox(c, keepInTray, "창을 닫아도 트레이에 유지")
				ui.Checkbox(c, startWithWindows, "Windows 시작 시 자동 실행")
			})
			ui.Column(c).Padding(14).Gap(10).Radius(8).Border(1, theme.Border).Background(theme.Surface).Children(func() {
				ui.Text(c, "번역 지시문").Bold()
				ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "지시문 언어").FontSize(12)
					ui.Select(c, &a.PromptLanguageSel, promptLanguageNames).Width(160)
				})
				ui.Checkbox(c, delimiters, "구분자(코드 등) 원형 보존 강제")
				ui.Checkbox(c, explain, "번역 후 번역 설명 코멘트 추가")
				ui.Text(c, "번역이 끝나면 주요 표현을 왜 그렇게 옮겼는지 설명합니다. 생성을 한 번 더 하므로 시간이 더 걸립니다.").FontSize(11).TextColor(theme.TextMuted)
				ui.Checkbox(c, useGlossary, "용어집 사용")
				if *useGlossary {
					ui.Text(c, "용어집 · 한 줄에 원문 => 번역 하나씩 입력").FontSize(11).TextColor(theme.TextMuted)
					ui.TextArea(c, glossary).Height(110)
					ui.Text(c, "스타일 지시문 (선택)").FontSize(11).TextColor(theme.TextMuted)
					ui.TextArea(c, style).Height(60)
				}
			})
			ui.Column(c).Padding(14).Gap(10).Radius(8).Border(1, theme.Border).Background(theme.Surface).Children(func() {
				ui.Text(c, "글로벌 단축키").Bold()
				ui.Checkbox(c, hotkeyEnabled, "선택한 텍스트를 자동 번역")
				if *hotkeyEnabled {
					label := comboToAccelerator(a.hotkeyCombo())
					if a.HotkeyRecording {
						label = "단축키를 눌러 주세요 · Esc 취소"
					}
					button := ui.Button(c, label).HandleInput(a.recordHotkeyInput)
					if a.HotkeyRecording {
						button.AutoFocus()
					}
					if button.Clicked() {
						if a.HotkeyRecording {
							a.cancelHotkeyRecording()
						} else {
							a.startHotkeyRecording()
						}
					}
				} else if a.HotkeyRecording {
					a.cancelHotkeyRecording()
				}
			})
			ui.Column(c).Gap(10).Children(func() {
				ui.Text(c, "번역 히스토리").Bold()
				ui.Checkbox(c, &a.settings.History.Enabled, "완료된 번역을 이 컴퓨터에 저장")
				ui.Select(c, &a.HistoryRetentionSel, []string{"최근 7일", "최근 30일", "무제한"}).Width(160)
				ui.Text(c, "보관 기간이 지난 기록은 앱 실행·조회·저장 시 삭제됩니다. 저장을 꺼도 기존 기록은 유지됩니다.").FontSize(11)
			})
		})
		ui.Row(c).Padding(actionInset).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Grow(1)
			if ui.PrimaryButton(c, "설정 저장").Clicked() {
				if a.HotkeyRecording {
					a.HotkeyRecording = false
				}
				a.applyAppearance(a.AppearanceSel)
				a.Mu.Lock()
				a.settings.Prompt.Language = promptLanguageOf(a.PromptLanguageSel)
				switch a.HistoryRetentionSel {
				case "무제한":
					a.settings.History.RetentionDays = 0
				case "최근 30일":
					a.settings.History.RetentionDays = 30
				default:
					a.settings.History.RetentionDays = 7
				}
				if !a.historyFailed {
					a.pruneHistoryLocked()
				}
				a.Mu.Unlock()
				a.SaveSettings()
			}
		})
	})
}

// promptLanguageName maps the stored value onto the select label.
func promptLanguageName(l core.PromptLanguage) string {
	switch l {
	case core.PromptEnglish:
		return "영어"
	case core.PromptChinese:
		return "중국어"
	default:
		return "자동"
	}
}

// promptLanguageOf maps the select label back onto the stored value.
func promptLanguageOf(name string) core.PromptLanguage {
	switch name {
	case "영어":
		return core.PromptEnglish
	case "중국어":
		return core.PromptChinese
	default:
		return core.PromptAuto
	}
}

// applyAppearance maps and stores the appearance select state.
func (a *App) applyAppearance(name string) {
	a.Mu.Lock()
	switch name {
	case "라이트":
		a.settings.Appearance = core.AppearanceLight
	case "다크":
		a.settings.Appearance = core.AppearanceDark
	default:
		a.settings.Appearance = core.AppearanceSystem
	}
	a.Mu.Unlock()
}

// installedOption checks whether a catalog file is already present.
func (a *App) installedOption(option core.ModelOption) bool {
	a.Mu.Lock()
	defer a.Mu.Unlock()
	for _, local := range a.ModelFiles {
		if filepath.Base(local) == option.FileName() {
			return true
		}
	}
	return false
}

// engineStateView returns a copy of the engine state.
func (a *App) engineStateView() core.EngineState {
	a.Mu.Lock()
	defer a.Mu.Unlock()
	return a.EngineState
}

// engineFailure renders the failure detail, if any.
func (a *App) engineFailure() (string, bool) {
	a.Mu.Lock()
	defer a.Mu.Unlock()
	if a.EngineState.Kind != core.EngineFailed || strings.TrimSpace(a.EngineState.Detail) == "" {
		return "", false
	}
	return a.EngineState.Detail, true
}

// engineLogTail renders the last engine log lines.
func (a *App) engineLogTail() string {
	a.Mu.Lock()
	lines := a.EngineLinesRaw
	a.Mu.Unlock()
	if len(lines) == 0 {
		return ""
	}
	start := len(lines) - 12
	if start < 0 {
		start = 0
	}
	return strings.Join(lines[start:], "\n")
}

// selectedModelShort is the file name of the model in use.
func (a *App) selectedModelShort() string {
	a.Mu.Lock()
	model := deref(a.settings.Server.ModelPath)
	files := a.ModelFiles
	a.Mu.Unlock()
	if model != "" {
		return filepath.Base(model)
	}
	if picked := core.PickModel(files); picked != "" {
		return filepath.Base(picked)
	}
	return ""
}

// statsText returns the last translation statistics line.
func (a *App) statsText() string {
	a.Mu.Lock()
	defer a.Mu.Unlock()
	return a.OutputStats
}
