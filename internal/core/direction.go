package core

import "unicode"

// ResolveDirection maps the source side of a translation onto concrete
// language codes from the text itself.
//
// `sourceCode` is the fallback that stands when the sample is empty or
// undetectable. When the detected source equals `targetCode` the direction
// would translate the text into its own language, so the pair is exchanged
// instead: the result goes into the former source language. The caller
// guarantees `sourceCode != targetCode` strictly, so the exchanged pair is
// never degenerate either.
func ResolveDirection(text, sourceCode, targetCode string) (src, tgt string, swapped bool) {
	src, tgt, _, swapped = ResolveDirectionForModel(ModelKindUnknown, text, sourceCode, targetCode)
	return
}

// ResolveDirectionForModel behaves like ResolveDirection but ignores detected
// languages that the active model does not support. detected reports whether
// the sample resolved to a supported language.
func ResolveDirectionForModel(kind ModelKind, text, sourceCode, targetCode string) (src, tgt string, detected, swapped bool) {
	lang, ok := Detect(text)
	if !ok || !ModelSupportsLanguage(kind, lang.Code) {
		return sourceCode, targetCode, false, false
	}
	if lang.Code == targetCode {
		return targetCode, sourceCode, true, true
	}
	return lang.Code, targetCode, true, false
}

// latinScript lists the languages normally written in Latin letters, which
// Detect cannot tell apart.
var latinScript = map[string]bool{
	"en": true, "de": true, "fr": true, "es": true, "pt": true, "it": true, "pl": true, "cs": true,
	"nl": true, "tr": true, "vi": true, "id": true, "ms": true, "tl": true, "ro": true, "hu": true,
	"hr": true, "sk": true, "sl": true, "sq": true, "lt": true, "lv": true, "et": true, "fi": true,
	"sv": true, "da": true, "nb": true, "nn": true, "is": true, "ga": true, "gd": true, "cy": true,
	"ca": true, "gl": true, "eu": true, "af": true, "lb": true, "mt": true, "eo": true, "az": true,
	"uz": true, "tk": true, "ku": true, "jv": true, "su": true, "ceb": true, "war": true, "sw": true,
	"so": true, "mg": true, "ht": true,
}

// AutoSource describes what automatic source selection makes of a text.
type AutoSource struct {
	// Language is the source language to show; its Code is empty when unknown.
	Language Language
	// Detected tells a language read from the text from the stored one that is
	// merely consistent with its script.
	Detected bool
	// NeedsSelection reports that the text may already be in the target
	// language, or in a script that is not recognized, so the user should pick.
	NeedsSelection bool
}

// ResolveAutoSource classifies text for the detect-language source entry.
func ResolveAutoSource(kind ModelKind, text, sourceCode, targetCode string) AutoSource {
	if lang, ok := Detect(text); ok && ModelSupportsLanguage(kind, lang.Code) {
		return AutoSource{Language: lang, Detected: true}
	}
	if !mostlyLatin(text) {
		return AutoSource{NeedsSelection: true}
	}
	if latinScript[sourceCode] {
		if lang, ok := ByCode(sourceCode); ok {
			return AutoSource{Language: lang}
		}
	}
	return AutoSource{NeedsSelection: latinScript[targetCode]}
}

func mostlyLatin(text string) bool {
	latin, letters := 0, 0
	for _, ch := range text {
		if unicode.IsLetter(ch) {
			letters++
			if unicode.Is(unicode.Latin, ch) {
				latin++
			}
		}
	}
	return 2*latin > letters
}
