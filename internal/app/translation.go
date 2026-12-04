package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"offline-translator/internal/core"
)

// StartTranslate streams a translation into OutputText.
func (a *App) StartTranslate() {
	a.startTranslate(nil)
}

func (a *App) startTranslate(captured *string) {
	a.Mu.Lock()
	if captured == nil && a.Streaming && !a.Explaining {
		a.Mu.Unlock()
		return
	}
	if captured != nil {
		a.SourceText = *captured
		a.OutputText, a.OutputStats, a.ExplainFor = "", "", ""
		a.ExplainNotes = nil
		a.Tab = tabTranslate
	}
	if captured != nil || !a.guidedSetup {
		if a.Streaming {
			a.CancelTranslate()
			a.Streaming, a.Explaining = false, false
		}
		a.translateSeq++
	}
	if a.guidedSetup {
		a.Tab = tabModels
		a.Mu.Unlock()
		a.Invalidate()
		return
	}
	seq := a.translateSeq
	source := a.SourceText
	modelKind := a.activeModelKindLocked()
	persist := a.reconcileLanguagesLocked()
	targetCode := a.settings.TargetLang
	promptSettings := a.settings.Prompt
	generation := a.settings.Generation
	// With the source select on 자동 the direction is resolved from the text
	// before the prompt is built. On a detect failure the stored source and
	// target pair stays as it is.
	translateNotice := ""
	if a.SourceSelName == autoSourceLabel && strings.TrimSpace(source) != "" {
		if detected, ok := core.Detect(source); !ok || !core.ModelSupportsLanguage(modelKind, detected.Code) {
			translateNotice = "소스 언어를 인식하지 못했습니다. 원문 언어를 직접 선택해 주세요."
		} else {
			oldTarget := a.settings.TargetLang
			sourceCode, newTarget, swapped := core.ResolveDirectionForModel(modelKind, source, a.settings.SourceLang, a.settings.TargetLang)
			if sourceCode != a.settings.SourceLang || newTarget != oldTarget {
				persist = true
			}
			a.settings.SourceLang = sourceCode
			a.settings.TargetLang = newTarget
			targetCode = newTarget
			if newTarget != oldTarget {
				a.TargetSelName = languageName(newTarget)
			}
			if swapped {
				translateNotice = "감지된 언어가 타깃과 같아 방향을 바꿉니다."
			}
		}
	}
	settings := a.settings

	// An empty input is expected; the source editor's placeholder carries
	// the hint, not the notice bar.
	if strings.TrimSpace(source) == "" {
		a.Mu.Unlock()
		if captured != nil {
			a.Invalidate()
		}
		return
	}

	if ok, message := core.ValidateSource(source); !ok {
		a.Notice = message
		a.Mu.Unlock()
		if persist {
			go a.persistSettings()
		}
		a.Invalidate()
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	a.cancelMu.Lock()
	a.translateC = cancel
	a.cancelMu.Unlock()

	a.Streaming = true
	a.OutputText = ""
	a.OutputStats = ""
	a.ExplainNotes = nil
	a.Notice = translateNotice
	a.Mu.Unlock()
	if persist {
		go a.persistSettings()
	}
	a.Invalidate()

	prompt := core.BuildPromptFromSettings(promptSettings, source, targetCode)
	endpoint := core.LocalhostEndpoint(settings.Server.Port)
	const model = "hy-mt2"
	go func() {
		defer cancel()
		var raw strings.Builder
		onDelta := func(delta string) {
			raw.WriteString(delta)
			a.Mu.Lock()
			if a.translateSeq != seq {
				a.Mu.Unlock()
				return
			}
			a.OutputText = core.NormalizeOutput(raw.String())
			a.Mu.Unlock()
			a.Invalidate()
		}
		genParams := core.GenParamsFrom(generation)
		genParams.DisableThinking = modelKind.DisableThinking()
		result, err := core.TranslateStream(ctx, endpoint, model, genParams, prompt, onDelta)
		explain := false
		a.Mu.Lock()
		if a.translateSeq != seq {
			a.Mu.Unlock()
			return
		}
		a.OutputStats = ""
		if err != nil {
			if chat, ok := err.(*core.ChatError); ok {
				switch chat.Kind {
				case core.ChatErrorHTTP:
					if strings.Contains(chat.Error(), "connect") || strings.Contains(chat.Error(), "refused") {
						a.Notice = "모델 서버에 연결할 수 없습니다. 모델 탭에서 엔진을 시작하세요."
					} else {
						a.Notice = chat.Error()
					}
				default:
					a.Notice = chat.Error()
				}
			} else {
				a.Notice = err.Error()
			}
			if result != nil && result.Text != "" {
				a.OutputText = result.Text
			}
		} else if result != nil {
			a.OutputText = result.Text
			if !result.Cancelled && settings.History.Enabled && a.settings.History.Enabled && strings.TrimSpace(result.Text) != "" && !a.historyFailed {
				a.history = append([]core.HistoryEntry{{CreatedAt: time.Now(), SourceLang: settings.SourceLang, TargetLang: targetCode, Source: source, Translation: result.Text}}, a.history...)
				a.saveHistoryLocked()
			}
			speed := ""
			if result.TokensPerSecond > 0 {
				speed = fmt.Sprintf(" · %.1f tok/s", result.TokensPerSecond)
			}
			a.OutputStats = fmt.Sprintf("%d ms · %d tok%s", result.TotalMs, result.CompletionTokens, speed)
			if !result.Cancelled && promptSettings.Explain {
				ok, reason := core.CanExplain(source, result.Text)
				explain = ok
				if reason != "" {
					a.Notice = reason
				}
			}
		}
		a.Explaining = explain
		a.Streaming = explain
		translation := a.OutputText
		a.ExplainFor = translation
		a.Mu.Unlock()
		a.Invalidate()
		if explain {
			a.explainTranslation(ctx, seq, endpoint, model, modelKind, generation, source, translation, settings.SourceLang, targetCode)
		}
	}()
}

// explainTranslation streams Korean notes on the key translation choices
// into ExplainNotes. A failure only sets the notice; the translation stays.
// Once a newer translation started (seq moved on) the notes are dropped.
func (a *App) explainTranslation(ctx context.Context, seq int, endpoint core.Endpoint, model string, modelKind core.ModelKind, generation core.GenerationSettings, source, translation, sourceCode, targetCode string) {
	sourceLang, ok := core.ByCode(sourceCode)
	if !ok {
		sourceLang = core.DefaultSource()
	}
	target, ok := core.ByCode(targetCode)
	if !ok {
		target = core.DefaultTarget()
	}
	prompt := core.BuildExplanationPrompt(source, translation, sourceLang, target)
	params := core.GenParamsFrom(generation)
	params.DisableThinking = modelKind.DisableThinking()
	if params.MaxTokens > core.ExplanationMaxTokens {
		params.MaxTokens = core.ExplanationMaxTokens
	}
	var raw strings.Builder
	onDelta := func(delta string) {
		raw.WriteString(delta)
		a.Mu.Lock()
		if a.translateSeq == seq {
			a.ExplainNotes = core.ParseExplanation(raw.String())
		}
		a.Mu.Unlock()
		a.Invalidate()
	}
	result, err := core.TranslateStream(ctx, endpoint, model, params, prompt, onDelta)
	a.Mu.Lock()
	if a.translateSeq != seq {
		a.Mu.Unlock()
		return
	}
	a.Explaining = false
	a.Streaming = false
	if err != nil {
		a.Notice = "번역 설명을 만들지 못했습니다: " + err.Error()
	} else if result != nil {
		a.ExplainNotes = core.ParseExplanation(result.Text)
	}
	a.Mu.Unlock()
	a.Invalidate()
}

// CancelTranslate cancels the running translation; partial text stays.
func (a *App) CancelTranslate() {
	a.cancelMu.Lock()
	cancel := a.translateC
	a.cancelMu.Unlock()
	if cancel != nil {
		cancel()
	}
}
