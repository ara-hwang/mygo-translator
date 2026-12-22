package core

import "strings"

// PromptFeature names the one prompt variant a translation uses. The official
// templates cannot be combined, so only one feature applies at a time.
type PromptFeature int

const (
	PromptPlain PromptFeature = iota
	PromptContext
	PromptDelimiters
	PromptGlossary
	PromptStyle
)

// ResolvePromptFeatures picks the feature that applies and lists the other
// configured ones it displaces, both in priority order. The situation entered
// for the text at hand outranks the standing settings.
func ResolvePromptFeatures(settings PromptSettings, situation string) (active PromptFeature, ignored []PromptFeature) {
	var configured []PromptFeature
	if strings.TrimSpace(situation) != "" {
		configured = append(configured, PromptContext)
	}
	if settings.PreserveDelimiters {
		configured = append(configured, PromptDelimiters)
	}
	if settings.UseGlossary && len(ParseGlossary(settings.Glossary)) > 0 {
		configured = append(configured, PromptGlossary)
	}
	if strings.TrimSpace(settings.Style) != "" {
		configured = append(configured, PromptStyle)
	}
	if len(configured) == 0 {
		return PromptPlain, nil
	}
	return configured[0], configured[1:]
}

// BuildPromptFromSettings assembles the prompt from settings and the optional
// situation, applying only the feature ResolvePromptFeatures picks.
func BuildPromptFromSettings(settings PromptSettings, situation, source, targetCode string) string {
	target, ok := ByCode(targetCode)
	if !ok {
		target = DefaultTarget()
	}
	var mode PromptMode
	switch active, _ := ResolvePromptFeatures(settings, situation); active {
	case PromptContext:
		mode.Context = strings.TrimSpace(situation)
	case PromptDelimiters:
		mode.Delimiters = true
	case PromptGlossary:
		mode.Pairs = ParseGlossary(settings.Glossary)
	case PromptStyle:
		mode.Style = settings.Style
	}
	return BuildPrompt(mode, source, target, settings.Language)
}
