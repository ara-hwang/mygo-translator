package app

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"mygo-translator/internal/core"
)

const (
	defaultStyleLabel = "기본"
	customStyleLabel  = "직접 입력"
	// maxSituationLength keeps the background shorter than a typical source.
	maxSituationLength = 500
)

// translateOptionsView is the row above the editors: the language pair, then
// what shapes the wording of the translation.
func (a *App) translateOptionsView(c *ui.Context, streaming bool) {
	theme := c.Theme()
	ui.Row(c).Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
		a.sourceSelect(c)
		swap := ui.ButtonBase(c.Key("swap-languages")).Label("언어 바꾸기").Tooltip("언어 바꾸기").
			Disabled(streaming).Width(32).Height(32).Shrink(0).Radius(6).
			Border(1, theme.Border).Background(theme.Surface)
		if streaming {
			swap.TextColor(theme.TextMuted)
		}
		swap.Children(func() {
			ui.Icon(c, swapIcon).Width(16).Height(16)
		})
		if swap.Clicked() {
			a.SwapLanguages()
		}
		ui.Select(c.Key("target-language"), &a.TargetSelName, a.targetLanguageNames()).
			Label("번역 언어").Width(126).OnChange(a.syncLanguageSelects)
		ui.Box(c).Grow(1)
		ui.Text(c, "말투").FontSize(11).TextColor(theme.TextMuted)
		a.styleSelect(c)
		a.situationControl(c)
	})
}

// sourceSelect shows what 자동 resolves to without storing that label.
func (a *App) sourceSelect(c *ui.Context) {
	options := a.sourceLanguageNames()
	auto := a.autoSourceDisplay()
	options[0] = auto
	selected := a.SourceSelName
	if selected == autoSourceLabel {
		selected = auto
	}
	if ui.Select(c.Key("source-language"), &selected, options).Label("원문 언어").Width(196).Changed() {
		if selected == auto {
			selected = autoSourceLabel
		}
		a.SourceSelName = selected
		a.syncLanguageSelects()
	}
}

func (a *App) autoSourceDisplay() string {
	a.Mu.Lock()
	defer a.Mu.Unlock()
	if !a.settings.AutoSource || strings.TrimSpace(a.SourceText) == "" {
		return autoSourceLabel
	}
	auto := core.ResolveAutoSource(a.activeModelKindLocked(), a.SourceText, a.settings.SourceLang, a.settings.TargetLang)
	switch {
	case auto.Language.Code == "":
		return autoSourceLabel
	case auto.Detected:
		return autoSourceLabel + " · " + auto.Language.NameKo + " 감지"
	default:
		return autoSourceLabel + " · " + auto.Language.NameKo
	}
}

func (a *App) styleSelect(c *ui.Context) {
	a.Mu.Lock()
	current := styleLabel(a.settings.Prompt.Style)
	a.Mu.Unlock()
	options := []string{defaultStyleLabel}
	for _, preset := range stylePresets {
		options = append(options, preset.label)
	}
	if current == customStyleLabel {
		options = append(options, customStyleLabel)
	}
	selected := current
	if ui.Select(c.Key("style"), &selected, options).Label("말투").Width(112).Changed() && selected != current {
		a.selectStyle(selected)
	}
}

// styleLabel names a stored style instruction; one typed in the settings that
// matches no preset stays selectable as customStyleLabel.
func styleLabel(style string) string {
	if strings.TrimSpace(style) == "" {
		return defaultStyleLabel
	}
	for _, preset := range stylePresets {
		if preset.prompt == style {
			return preset.label
		}
	}
	return customStyleLabel
}

// selectStyle applies and saves a style right away. An unsaved edit of the
// style in the settings tab is kept.
func (a *App) selectStyle(label string) {
	style := ""
	for _, preset := range stylePresets {
		if preset.label == label {
			style = preset.prompt
		}
	}
	a.Mu.Lock()
	if a.SettingsDraft.Prompt.Style == a.settings.Prompt.Style {
		a.SettingsDraft.Prompt.Style = style
	}
	a.settings.Prompt.Style = style
	a.Mu.Unlock()
	go a.persistSettings()
	a.Invalidate()
}

func (a *App) situationControl(c *ui.Context) {
	label := "상황 추가"
	if strings.TrimSpace(a.PromptSituation) != "" {
		label = "상황 편집"
	}
	button := ui.Button(c.Key("situation"), label).Shrink(0)
	if button.Clicked() {
		a.situationOpen = !a.situationOpen
	}
	ui.Popover(c, button, &a.situationOpen, func() {
		ui.Column(c).Width(320).Padding(8).Gap(8).Children(func() {
			ui.TextArea(c.Key("situation-text"), &a.PromptSituation).Label("상황").
				Placeholder("예: 집주인에게 보내는 세 번째 문의, 정중하지만 단호하게").
				MaxLength(maxSituationLength).FillWidth().Height(90).AutoFocus()
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Grow(1)
				if ui.Button(c, "비우기").Disabled(a.PromptSituation == "").Clicked() {
					a.PromptSituation = ""
				}
				if ui.Button(c, "완료").Clicked() {
					a.situationOpen = false
				}
			})
		})
	})
}

var promptFeatureNames = map[core.PromptFeature]string{
	core.PromptContext:    "상황",
	core.PromptDelimiters: "구분자 보존",
	core.PromptGlossary:   "용어집",
	core.PromptStyle:      "말투",
}

// promptFeatureStatus says which options the active one displaces, since the
// official prompts take only one of them.
func (a *App) promptFeatureStatus() string {
	a.Mu.Lock()
	active, ignored := core.ResolvePromptFeatures(a.settings.Prompt, a.PromptSituation)
	a.Mu.Unlock()
	if len(ignored) == 0 {
		return ""
	}
	names := make([]string, len(ignored))
	for i, feature := range ignored {
		names[i] = promptFeatureNames[feature]
	}
	return promptFeatureNames[active] + " 적용 중 · " + strings.Join(names, "·") + " 미적용"
}
