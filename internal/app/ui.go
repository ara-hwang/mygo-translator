package app

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"mygo-translator/internal/core"
)

// languageNames is the full select option list.
func languageNames() []string {
	return languageNamesFor(core.ModelKindUnknown)
}

func languageNamesFor(kind core.ModelKind) []string {
	langs := core.LanguagesForModel(kind)
	names := make([]string, len(langs))
	for i, lang := range langs {
		names[i] = lang.NameKo
	}
	return names
}

// sourceLanguageNames is the full source select option list: the detect-language
// entry followed by every language.
func sourceLanguageNames() []string {
	return sourceLanguageNamesFor(core.ModelKindUnknown)
}

func sourceLanguageNamesFor(kind core.ModelKind) []string {
	langs := core.LanguagesForModel(kind)
	names := make([]string, 0, len(langs)+1)
	names = append(names, autoSourceLabel)
	for _, lang := range langs {
		names = append(names, lang.NameKo)
	}
	return names
}

func (a *App) targetLanguageNames() []string {
	a.Mu.Lock()
	defer a.Mu.Unlock()
	kind := a.activeModelKindLocked()
	if a.settings.AutoSource {
		return languageNamesFor(kind)
	}
	var names []string
	for _, lang := range core.LanguagesForModel(kind) {
		if lang.Code != a.settings.SourceLang {
			names = append(names, lang.NameKo)
		}
	}
	return names
}

func (a *App) sourceLanguageNames() []string {
	return sourceLanguageNamesFor(a.activeModelKind())
}

var (
	chevronDownIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16" fill="none"><path d="M4 6l4 4 4-4" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
	chevronUpIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16" fill="none"><path d="M4 10l4-4 4 4" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
	chevronsDownIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16" fill="none"><path d="M4 4.5l4 3.5 4-3.5M4 8.5l4 3.5 4-3.5" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
	chevronsUpIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16" fill="none"><path d="M4 7.5l4-3.5 4 3.5M4 11.5l4-3.5 4 3.5" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
	swapIcon         = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16" fill="none"><path d="M3 5.5h10l-2.5-2.5M13 10.5H3l2.5 2.5" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
	specRamIcon      = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16" fill="none"><rect x="2" y="4.5" width="12" height="7" rx="1.5" stroke="currentColor" stroke-width="1.4"/><path d="M5 7v2M8 7v2M11 7v2M4.5 11.5v2M8 11.5v2M11.5 11.5v2" stroke="currentColor" stroke-width="1.3" stroke-linecap="round"/></svg>`))
	specVramIcon     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16" fill="none"><rect x="2" y="3.5" width="12" height="8" rx="1.5" stroke="currentColor" stroke-width="1.4"/><circle cx="6.2" cy="7.5" r="2" stroke="currentColor" stroke-width="1.3"/><path d="M10.5 6.2h1.5M10.5 8.8h1.5M4.5 11.5v2M9.5 11.5v2" stroke="currentColor" stroke-width="1.3" stroke-linecap="round"/></svg>`))
	specDeviceIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16" fill="none"><rect x="4.5" y="4.5" width="7" height="7" rx="1.2" stroke="currentColor" stroke-width="1.4"/><path d="M6.5 2v2.5M9.5 2v2.5M6.5 11.5V14M9.5 11.5V14M2 6.5h2.5M2 9.5h2.5M11.5 6.5H14M11.5 9.5H14" stroke="currentColor" stroke-width="1.3" stroke-linecap="round"/></svg>`))
	specQuantIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16" fill="none"><path d="M2.5 4.5h11M2.5 8h11M2.5 11.5h11" stroke="currentColor" stroke-width="1.3" stroke-linecap="round"/><circle cx="5.5" cy="4.5" r="1.4" fill="currentColor"/><circle cx="10.5" cy="8" r="1.4" fill="currentColor"/><circle cx="7" cy="11.5" r="1.4" fill="currentColor"/></svg>`))
	specDiskIcon     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16" fill="none"><rect x="2.5" y="3" width="11" height="10" rx="1.6" stroke="currentColor" stroke-width="1.4"/><path d="M2.5 9.5h11" stroke="currentColor" stroke-width="1.3"/><circle cx="10.8" cy="11.3" r="0.8" fill="currentColor"/></svg>`))
	specScaleIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16" fill="none"><path d="M8 2.5L2.5 5.5 8 8.5l5.5-3L8 2.5z" stroke="currentColor" stroke-width="1.3" stroke-linejoin="round"/><path d="M2.5 8.5L8 11.5l5.5-3M2.5 11L8 14l5.5-3" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
)

// actionInset aligns the bottom-right actions across tabs.
const actionInset = 12

const autoModelLabel = "자동 선택 (권장 모델 우선)"

// appFontFamily is the family of the embedded Pretendard Variable the
// whole frame takes.
const appFontFamily = "Pretendard Variable"

// view is the root of the whole window: a tab row and the active tab surface.
func (a *App) view(c *ui.Context) {
	a.applyAppTheme(c)
	c.SetZoom(core.UIScaleZoom(a.uiScale()))
	a.noticeLock()
	a.Mu.Lock()
	tab := a.Tab
	guided := a.guidedSetup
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
		// The editor takes the paste first while it has the focus.
		services := c.Services()
		c.OnShortcut(ui.Ctrl, ui.KeyV, func() { a.pasteImage(services) })
	}

	ui.Column(c).Fill().Background(c.Theme().Background).Children(func() {
		a.navBar(c)
		ui.Box(c).Grow(1).MinHeight(0).Children(func() {
			switch tab {
			case tabTranslate:
				a.translateView(c)
			case tabModels:
				if guided {
					a.setupView(c)
				} else {
					a.modelsView(c)
				}
			case tabSettings:
				a.settingsView(c)
			case tabHistory:
				a.historyView(c)
			}
		})
	})
}

// navBar is the tab row; a download in progress shows at its right end.
func (a *App) navBar(c *ui.Context) {
	theme := c.Theme()
	ui.Row(c).PaddingX(10).Gap(8).AlignItems(ui.Center).
		Background(theme.Surface.Alpha(0.55)).Children(func() {
		ui.Tabs(c, &a.Tab, "번역", "모델", "설정", "히스토리")
		ui.Box(c).Grow(1)
		if a.isDownloading() {
			ui.Spinner(c)
			ui.Text(c, a.progress().Label()).FontSize(11)
		}
	})
	ui.Box(c).FillWidth().Height(1).Background(theme.Border.Alpha(0.7))
}

// modelStatusView reads as one phrase: the state color, the model in use and
// what its engine is doing.
func (a *App) modelStatusView(c *ui.Context, streaming bool) {
	theme := c.Theme()
	state := a.engineStateView()
	color, label := engineStatusColor(state.Kind, theme), a.EngineLabel()
	switch {
	case streaming:
		label = "번역 중…"
	case a.needsSetup() && !state.IsBusy() && !state.IsReady():
		color, label = theme.Warning, "첫 설정 필요"
	}
	ui.Row(c).Grow(1).MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "●").FontSize(9).TextColor(color).Shrink(0)
		if model := a.selectedModelShort(); model != "" {
			ui.Text(c, strings.TrimSuffix(model, filepath.Ext(model))).FontSize(12).Bold().Shrink(0)
		}
		// A failure detail can be longer than the row.
		ui.Text(c, label).FontSize(12).TextColor(theme.TextMuted).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(label)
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
	input := a.imageInputView()
	busy := streaming || input.reading()
	ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			a.modelStatusView(c, streaming)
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
		a.translateOptionsView(c, streaming)
		ui.Row(c).Grow(1).MinHeight(0).Gap(12).AlignItems(ui.Stretch).Children(func() {
			services := c.Services()
			source := ui.Column(c.Key("source-panel")).Grow(1).MinWidth(0).MinHeight(0).Padding(12).Gap(8).
				Radius(10).Border(1, theme.Border).Background(theme.Background)
			if source.FileDragOver() {
				source.Border(1, theme.Accent)
			}
			if dropped := source.DroppedFiles(); len(dropped) > 0 && !a.openImageFiles(dropped) {
				a.Mu.Lock()
				a.Notice = "이미지 파일을 끌어다 놓으세요."
				a.Mu.Unlock()
			}
			source.Children(func() {
				if input.image != nil {
					a.imageInputRow(c, input)
				}
				ui.TextArea(c.Key("source-editor"), &a.SourceText).Label("원문").
					OnPaste(func(text string) bool { return text == "" && a.pasteImage(services) }).
					Placeholder("번역할 텍스트 또는 이미지…").
					FontSize(float32(a.textSize())).Background(theme.Background).
					Border(0, theme.Border).Grow(1).MinHeight(60)
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, fmt.Sprintf("%d자", utf8.RuneCountInString(a.SourceText))).FontSize(11).TextColor(theme.TextMuted)
					ui.Box(c).Grow(1)
					if ui.Button(c, "이미지 열기").Disabled(busy).Clicked() {
						a.browseImage()
					}
					if ui.Button(c, "붙여넣기").Disabled(busy).Clicked() {
						text := strings.ReplaceAll(services.ReadClipboard(), "\r\n", "\n")
						if strings.TrimSpace(text) != "" {
							a.removeImage()
							a.SourceText = text
						} else if !a.pasteImage(services) {
							a.Mu.Lock()
							a.Notice = "클립보드에 붙여넣을 텍스트나 이미지가 없습니다."
							a.Mu.Unlock()
						}
					}
					if ui.Button(c, "지우기").Disabled(busy || (a.SourceText == "" && input.image == nil)).Clicked() {
						a.removeImage()
						a.SourceText = ""
					}
				})
			})
			ui.Column(c.Key("result-panel")).Label("번역 결과 패널").Grow(1).MinWidth(0).MinHeight(0).Padding(12).Gap(8).
				Radius(10).Border(1, theme.Border).Background(theme.Background).Children(func() {
				ui.TextArea(c.Key("result-editor"), &a.OutputText).Label("번역 결과").
					Placeholder("번역 결과").FontSize(float32(a.textSize())).
					Background(theme.Background).Border(0, theme.Border).Grow(1).MinHeight(60)
				a.explanationView(c)
				ui.Row(c).Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Grow(1)
					if ui.Button(c, "결과 복사").Disabled(strings.TrimSpace(a.OutputText) == "").Clicked() {
						a.CopyTranslation()
					}
				})
			})
		})
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Grow(1)
			if stats := a.statsText(); stats != "" {
				ui.Text(c, stats).FontSize(11).TextColor(theme.TextMuted)
			}
			if busy {
				if ui.Button(c, "중지").Clicked() {
					a.cancelOCR()
					a.CancelTranslate()
				}
			} else if a.needsSetup() {
				if ui.PrimaryButton(c, "번역 준비하기").Clicked() {
					a.showSetup()
				}
			} else if ui.PrimaryButton(c, "번역하기").Tooltip("Ctrl+Enter").Clicked() {
				a.StartTranslate()
			}
		})
	})
}

// imageInputRow shows the image above the text read from it, with what to do
// when it could not be read.
func (a *App) imageInputRow(c *ui.Context, input imageInput) {
	theme := c.Theme()
	ui.Row(c.Key("source-image")).Shrink(0).Padding(8).Gap(8).AlignItems(ui.Center).
		Radius(6).Background(theme.Surface).Children(func() {
		ui.Image(c, input.image.thumb).Label("번역할 이미지").Size(64, 48).Shrink(0).Radius(4).Fit(ui.Contain)
		ui.Column(c).Grow(1).MinWidth(0).Gap(6).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				if input.reading() {
					ui.Spinner(c)
				}
				if input.detail != "" {
					detail := ui.Text(c, input.detail).FontSize(11).MinWidth(0).TextColor(theme.TextMuted)
					if input.step == ocrFailed {
						detail.TextColor(theme.Danger)
					}
				}
			})
			if input.reading() {
				return
			}
			ui.Row(c).Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
				switch input.step {
				case ocrNeedsLanguage:
					if ui.Button(c, "Windows 언어 설정 열기").Clicked() {
						a.openLanguageSettings()
					}
				case ocrNeedsModel:
					a.ocrDownloadButton(c)
				case ocrNeedsRuntime:
					if ui.Button(c, "모델 탭 열기").Clicked() {
						a.showSetup()
					}
				}
				if ui.Button(c, "다시 읽기").Clicked() {
					a.startOCR()
				}
				if ui.Button(c, "이미지 제거").Clicked() {
					a.removeImage()
				}
			})
		})
	})
}

// ocrDownloadButton offers the text recognition model and its download size.
func (a *App) ocrDownloadButton(c *ui.Context) {
	a.Mu.Lock()
	current := a.DownloadID
	a.Mu.Unlock()
	switch {
	case current == core.LocalOCRModel.ID:
		if ui.Button(c, "취소").Clicked() {
			a.CancelDownload()
		}
	case core.LocalOCRModel.Installed(a.paths.OCRModelsDir()):
		a.Mu.Lock()
		usingLocal := a.settings.OCR.Engine == core.OCRLocal
		a.Mu.Unlock()
		if usingLocal {
			ui.Text(c, "설치됨").FontSize(11).TextColor(c.Theme().Success)
		} else if ui.Button(c, "로컬 모델 사용").Tooltip("글자 인식을 이 모델로 전환합니다.").Clicked() {
			a.useLocalOCR()
		}
	case current != "":
		ui.Text(c, "대기 중").FontSize(11).TextColor(c.Theme().TextMuted)
	default:
		if ui.Button(c, "다운로드").Tooltip(core.LocalOCRModel.SizeLabel()).Clicked() {
			a.StartOCRDownload()
		}
	}
}

// ocrModelView is the card of the optional text recognition model.
func (a *App) ocrModelView(c *ui.Context) {
	theme := c.Theme()
	model := core.LocalOCRModel
	ui.Text(c, "글자 인식 모델").Bold()
	ui.Column(c.Key(model.ID)).Padding(12).Gap(6).Radius(8).Border(1, theme.Border).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, model.Name).FontSize(12).Bold().Grow(1).MinWidth(0)
			ui.Text(c, model.SizeLabel()).FontSize(11).TextColor(theme.TextMuted)
			a.ocrDownloadButton(c)
		})
		ui.Text(c, model.Note).FontSize(11).TextColor(theme.TextMuted)
		a.Mu.Lock()
		downloading := a.DownloadID == model.ID
		a.Mu.Unlock()
		if downloading {
			progress := a.progress()
			ui.Progress(c, progress.Fraction()).FillWidth()
			ui.Text(c, progress.Label()).FontSize(11).TextColor(theme.TextMuted)
		}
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

		a.ocrModelView(c)

		sysSpecs := a.systemSpecsView()
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
				ui.Text(c, "공식 모델 카탈로그").Bold()
				ui.Text(c, "Tencent Hy-MT3 · Index-Translate · Hy-MT2 GGUF · 모델별 필요 사양과 지원 언어를 확인하세요.").FontSize(11).TextColor(theme.TextMuted)
				if sysSummary := sysSpecs.Summary(); sysSummary != "" {
					ui.Text(c, sysSummary).FontSize(11).TextColor(theme.TextMuted)
				}
			})
			allExpanded := a.allSpecsExpanded()
			toggleAllLabel := "전체 사양 펼치기"
			toggleAllIcon := chevronsDownIcon
			if allExpanded {
				toggleAllLabel = "전체 사양 접기"
				toggleAllIcon = chevronsUpIcon
			}
			if specIconButton(c, "spec-toggle-all", toggleAllIcon, toggleAllLabel) {
				a.setAllSpecsExpanded(!allExpanded)
			}
		})
		winW, _ := c.Size()
		specCols := core.ModelSpecColumns(int(winW))
		for _, option := range core.Catalog {
			installed := a.installedOption(option)
			a.Mu.Lock()
			downloading := a.DownloadID == option.ID
			a.Mu.Unlock()
			expanded := a.specExpanded(option.ID)
			ui.Column(c.Key(option.ID)).Padding(12).Gap(6).Radius(8).Border(1, theme.Border).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, option.FileName()).FontSize(12).Bold().Grow(1).MinWidth(0)
					if option.Recommended {
						ui.Text(c, "권장").FontSize(11).TextColor(theme.Accent)
					}
					ui.Text(c, option.Kind().LanguageSummary()).FontSize(11).TextColor(theme.TextMuted)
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
						if ui.Button(c, "다운로드").Clicked() {
							a.StartDownload(option)
						}
					}
				})
				specLabel := "사양 보기"
				specIcon := chevronDownIcon
				if expanded {
					specLabel = "사양 접기"
					specIcon = chevronUpIcon
				}
				if specCols == 1 {
					ui.Text(c, option.Note).FontSize(11).TextColor(theme.TextMuted)
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						ui.Text(c, option.Spec.Summary).FontSize(11).TextColor(theme.TextMuted).Grow(1).MinWidth(0)
						if specIconButton(c, "spec-toggle-"+option.ID, specIcon, specLabel) {
							a.toggleSpec(option.ID)
						}
					})
				} else {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						ui.Text(c, option.Note).FontSize(11).TextColor(theme.TextMuted).Grow(1).MinWidth(0)
						ui.Text(c, option.Spec.Summary).FontSize(11).TextColor(theme.TextMuted)
						if specIconButton(c, "spec-toggle-"+option.ID, specIcon, specLabel) {
							a.toggleSpec(option.ID)
						}
					})
				}
				if expanded {
					modelSpecPanel(c, option, specCols, sysSpecs, installed)
				}
				if downloading {
					progress := a.progress()
					ui.Progress(c, progress.Fraction()).FillWidth()
					ui.Text(c, progress.Label()).FontSize(11).TextColor(theme.TextMuted)
				}
			})
		}
	})
}

func specIconButton(c *ui.Context, key string, icon *ui.SVG, label string) bool {
	theme := c.Theme()
	btn := ui.ButtonBase(c.Key(key)).
		Label(label).
		Tooltip(label).
		Width(26).Height(26).
		Radius(6).
		Border(1, theme.Border).
		Background(theme.Surface).
		TextColor(theme.TextMuted)
	btn.Children(func() {
		ui.Icon(c, icon).Width(14).Height(14)
	})
	return btn.Clicked()
}

func (a *App) specExpanded(id string) bool {
	return a.ExpandedSpecs != nil && a.ExpandedSpecs[id]
}

func (a *App) toggleSpec(id string) {
	if a.ExpandedSpecs == nil {
		a.ExpandedSpecs = make(map[string]bool)
	}
	if a.ExpandedSpecs[id] {
		delete(a.ExpandedSpecs, id)
	} else {
		a.ExpandedSpecs[id] = true
	}
}

func (a *App) allSpecsExpanded() bool {
	if len(a.ExpandedSpecs) < len(core.Catalog) {
		return false
	}
	for _, option := range core.Catalog {
		if !a.ExpandedSpecs[option.ID] {
			return false
		}
	}
	return len(core.Catalog) > 0
}

func (a *App) setAllSpecsExpanded(expanded bool) {
	if !expanded {
		a.ExpandedSpecs = nil
		return
	}
	if a.ExpandedSpecs == nil {
		a.ExpandedSpecs = make(map[string]bool, len(core.Catalog))
	}
	for _, option := range core.Catalog {
		a.ExpandedSpecs[option.ID] = true
	}
}

func specItemIcon(kind core.SpecKind) *ui.SVG {
	switch kind {
	case core.SpecKindRAM:
		return specRamIcon
	case core.SpecKindVRAM:
		return specVramIcon
	case core.SpecKindDevice:
		return specDeviceIcon
	case core.SpecKindQuantization:
		return specQuantIcon
	case core.SpecKindDisk:
		return specDiskIcon
	default:
		return specScaleIcon
	}
}

func specFitBadge(c *ui.Context, item core.ModelSpecItem) {
	if item.Fit == core.FitUnknown || item.FitLabel == "" {
		return
	}
	theme := c.Theme()
	var col ui.Color
	switch item.Fit {
	case core.FitGood:
		col = theme.Success
	case core.FitTight:
		col = theme.Warning
	case core.FitLow:
		col = theme.Danger
	default:
		return
	}
	badge := ui.Row(c).PaddingX(6).PaddingY(1).Radius(999).
		Background(col.Alpha(0.14)).
		Border(1, col.Alpha(0.35)).
		AlignItems(ui.Center)
	if item.FitDetail != "" {
		badge.Tooltip(item.FitDetail)
	}
	badge.Children(func() {
		ui.Text(c, item.FitLabel).FontSize(10).Bold().TextColor(col)
	})
}

// modelSpecPanel renders detailed model requirements in a responsive grid:
// vertical rows on narrow windows (1 col) and horizontal columns on wider ones.
func modelSpecPanel(c *ui.Context, option core.ModelOption, cols int, sys core.SystemSpecs, installed bool) {
	theme := c.Theme()
	items := option.SpecItemsFor(sys, installed)
	if cols <= 1 {
		ui.Column(c.Key("spec-" + option.ID)).Padding(10).Gap(6).Radius(6).Background(theme.Surface).Children(func() {
			for _, item := range items {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, specItemIcon(item.Kind)).Width(13).Height(13).TextColor(theme.TextMuted)
					ui.Text(c, item.Label).FontSize(11).Bold().TextColor(theme.TextMuted).Width(68)
					ui.Text(c, item.Value).FontSize(11).Grow(1).MinWidth(0)
					specFitBadge(c, item)
				})
			}
		})
		return
	}
	ui.Column(c.Key("spec-" + option.ID)).Padding(10).Gap(8).Radius(6).Background(theme.Surface).Children(func() {
		for i := 0; i < len(items); i += cols {
			end := i + cols
			if end > len(items) {
				end = len(items)
			}
			row := items[i:end]
			ui.Row(c).Gap(8).AlignItems(ui.Start).Children(func() {
				for _, item := range row {
					ui.Column(c).Grow(1).MinWidth(0).Gap(4).PaddingX(8).PaddingY(6).Radius(6).Background(theme.Background).Border(1, theme.Border.Alpha(0.6)).Children(func() {
						ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
							ui.Icon(c, specItemIcon(item.Kind)).Width(12).Height(12).TextColor(theme.TextMuted)
							ui.Text(c, item.Label).FontSize(10).Bold().TextColor(theme.TextMuted).Grow(1).MinWidth(0)
							specFitBadge(c, item)
						})
						ui.Text(c, item.Value).FontSize(11)
					})
				}
				for pad := len(row); pad < cols; pad++ {
					ui.Box(c).Grow(1)
				}
			})
		}
	})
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

// systemSpecsView returns a thread-safe snapshot of detected PC hardware specs.
func (a *App) systemSpecsView() core.SystemSpecs {
	a.Mu.Lock()
	defer a.Mu.Unlock()
	return a.SystemSpecs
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
	defer a.Mu.Unlock()
	return a.selectedModelShortLocked()
}

func (a *App) selectedModelShortLocked() string {
	if (a.EngineState.IsReady() || a.EngineState.IsBusy()) && a.runningModel != "" {
		return filepath.Base(a.runningModel)
	}
	if model := deref(a.settings.Server.ModelPath); model != "" && fileExists(model) {
		return filepath.Base(model)
	}
	if picked := core.PickModel(a.ModelFiles); picked != "" {
		return filepath.Base(picked)
	}
	return ""
}

func (a *App) activeModelKind() core.ModelKind {
	a.Mu.Lock()
	defer a.Mu.Unlock()
	return a.activeModelKindLocked()
}

func (a *App) activeModelKindLocked() core.ModelKind {
	return core.DetectModelKind(a.selectedModelShortLocked())
}

// statsText returns the last translation statistics line.
func (a *App) statsText() string {
	a.Mu.Lock()
	defer a.Mu.Unlock()
	return a.OutputStats
}
