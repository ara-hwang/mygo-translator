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

// ResolvePromptFeature picks the feature that applies. The situation entered
// for the text at hand outranks the standing settings.
func ResolvePromptFeature(settings PromptSettings, situation string) PromptFeature {
	switch {
	case strings.TrimSpace(situation) != "":
		return PromptContext
	case settings.PreserveDelimiters:
		return PromptDelimiters
	case settings.UseGlossary && len(ParseGlossary(settings.Glossary)) > 0:
		return PromptGlossary
	case strings.TrimSpace(settings.Style) != "":
		return PromptStyle
	default:
		return PromptPlain
	}
}

// BuildPromptFromSettings assembles the prompt from settings and the optional
// situation, applying only the feature ResolvePromptFeature picks.
func BuildPromptFromSettings(settings PromptSettings, situation, source, targetCode string) string {
	target, ok := ByCode(targetCode)
	if !ok {
		target = DefaultTarget()
	}
	var mode PromptMode
	switch ResolvePromptFeature(settings, situation) {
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
