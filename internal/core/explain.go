package core

import (
	"strings"
	"unicode"
)

// Limits for the optional translation notes request. The notes are a second
// request sent after the translation finished, so they stay short and skip
// long texts that would not fit the context window next to the source and
// the translation.
const (
	ExplanationMaxTokens   = 1024
	ExplanationSourceLimit = 2000
	explanationMaxNotes    = 6
)

// CanExplain reports whether notes can be requested for a finished
// translation, with a user-facing reason when they cannot.
func CanExplain(source, translation string) (bool, string) {
	if strings.TrimSpace(source) == "" || strings.TrimSpace(translation) == "" {
		return false, ""
	}
	if len([]rune(source)) > ExplanationSourceLimit {
		return false, "원문이 길어 번역 설명을 건너뜁니다. 2,000자 이하에서만 설명을 만듭니다."
	}
	return true, ""
}

// BuildExplanationPrompt asks the model to explain, in Korean, why key
// phrases were translated the way they were. It is not one of the model
// card's translation templates: those forbid explanations, so the notes are
// a separate request over the finished translation.
func BuildExplanationPrompt(source, translation string, sourceLang, target Language) string {
	return "Below are a " + sourceLang.NameEn + " source text and its " + target.NameEn + " translation. " +
		explanationInstruction +
		"[Source Text]\n" + strings.TrimSpace(source) +
		"\n\n[Translation]\n" + strings.TrimSpace(translation)
}

// explanationInstruction asks for "source phrase" → "translated phrase":
// reason notes; the example anchors the format and keeps the notes Korean.
const explanationInstruction = "Pick 2 to 4 phrases from the source text whose translation needs explaining, and explain each choice to a Korean reader.\n" +
	"Write each note on one line in exactly this format:\n" +
	"- \"phrase copied from the source text\" → \"matching phrase copied from the translation\": why it was translated this way, in Korean\n" +
	"Example:\n" +
	"- \"It's on the house\" → \"서비스로 드리는 거예요\": 직역하면 어색한 관용구라 식당에서 실제로 쓰는 한국어 표현으로 옮겼습니다.\n" +
	"Write the explanations only in Korean. Output only the notes.\n\n"

// ParseExplanation turns the raw notes output into one note per bullet,
// without list markers. Lines that do not start a bullet continue the
// previous note.
func ParseExplanation(raw string) []string {
	var notes []string
	for _, line := range strings.Split(NormalizeOutput(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		text, bullet := stripListMarker(line)
		if text == "" {
			continue
		}
		if bullet || len(notes) == 0 {
			notes = append(notes, text)
		} else {
			notes[len(notes)-1] += " " + text
		}
	}
	if len(notes) > explanationMaxNotes {
		notes = notes[:explanationMaxNotes]
	}
	return notes
}

// stripListMarker removes a leading "-", "*", "•" or "1." / "1)" marker.
func stripListMarker(line string) (string, bool) {
	for _, marker := range []string{"-", "*", "•", "·"} {
		rest, ok := strings.CutPrefix(line, marker)
		if ok && (rest == "" || unicode.IsSpace([]rune(rest)[0])) {
			return strings.TrimSpace(rest), true
		}
	}
	digits := 0
	for _, r := range line {
		if !unicode.IsDigit(r) {
			break
		}
		digits++
	}
	if digits > 0 && digits <= 2 && len(line) > digits && (line[digits] == '.' || line[digits] == ')') {
		return strings.TrimSpace(line[digits+1:]), true
	}
	return line, false
}
