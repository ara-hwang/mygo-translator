package core

import (
	"context"
	"encoding/base64"
	"strings"
	"time"
	"unicode"
)

// OCREngine picks what reads the text of an image.
type OCREngine string

const (
	// OCRWindows is the recognizer built into Windows.
	OCRWindows OCREngine = "windows"
	// OCRLocal is a downloaded image model run by llama.cpp.
	OCRLocal OCREngine = "local"
)

// OCRSettings: how the text of an image is read.
type OCRSettings struct {
	Engine OCREngine `json:"engine"`
	// Fallback retries with the other engine when the chosen one fails or
	// finds no text.
	Fallback bool `json:"fallback"`
}

// Effective resolves the engine to use on this platform: without a built-in
// recognizer only the local model is left.
func (s OCRSettings) Effective(builtinSupported bool) OCREngine {
	if !builtinSupported || s.Engine == OCRLocal {
		return OCRLocal
	}
	return OCRWindows
}

// Attempts lists the engines to try in order: the chosen one first, then the
// other one when Fallback is on and it exists on this platform.
func (s OCRSettings) Attempts(builtinSupported bool) []OCREngine {
	primary := s.Effective(builtinSupported)
	if !s.Fallback {
		return []OCREngine{primary}
	}
	other := OCRWindows
	if primary == OCRWindows {
		other = OCRLocal
	}
	if other == OCRWindows && !builtinSupported {
		return []OCREngine{primary}
	}
	return []OCREngine{primary, other}
}

// OCRResult is the text read from one image.
type OCRResult struct {
	Text string
	// Language is the BCP 47 tag the built-in recognizer read with; empty
	// for the local model, which is not bound to one language.
	Language string
	// Truncated is true when the local model hit its output limit.
	Truncated bool
}

// OCRLanguageError reports that Windows has no recognizer for a language.
type OCRLanguageError struct {
	// Tag is the BCP 47 tag asked for; empty when none is installed at all.
	Tag string
}

func (e *OCRLanguageError) Error() string {
	if name := OCRLanguageName(e.Tag); name != "" {
		return "Windows에 " + name + " 글자 인식 언어가 없습니다."
	}
	return "Windows에 설치된 글자 인식 언어가 없습니다."
}

// OCRLanguageTag maps an app language code onto the tag Windows expects.
func OCRLanguageTag(code string) string {
	switch code {
	case "zh":
		return "zh-Hans"
	case "yue":
		return "zh-Hant"
	case "tl":
		return "fil"
	case "sr":
		return "sr-Cyrl"
	case "kk-Cyrl":
		return "kk"
	case "mn-Cyrl":
		return "mn"
	default:
		return code
	}
}

// OCRLanguageName is the Korean name of a recognizer tag such as "ko",
// "en-US" or "zh-Hans-CN"; empty when the tag is empty.
func OCRLanguageName(tag string) string {
	if tag == "" {
		return ""
	}
	lower := strings.ToLower(tag)
	code, _, _ := strings.Cut(lower, "-")
	switch {
	case strings.HasPrefix(lower, "zh-hant"), lower == "zh-tw", lower == "zh-hk", lower == "zh-mo":
		code = "zh-Hant"
	case code == "fil":
		code = "tl"
	}
	if lang, ok := ByCode(code); ok {
		return lang.NameKo
	}
	return tag
}

// JoinOCRLines joins the lines of the built-in recognizer. It separates
// every word with a space, including the characters of Japanese and Chinese,
// which are written without them.
func JoinOCRLines(lines []string) string {
	cleaned := make([]string, 0, len(lines))
	for _, line := range lines {
		if line = strings.TrimSpace(removeCJKSpaces(line)); line != "" {
			cleaned = append(cleaned, line)
		}
	}
	return strings.Join(cleaned, "\n")
}

func removeCJKSpaces(line string) string {
	runes := []rune(line)
	out := make([]rune, 0, len(runes))
	for i := 0; i < len(runes); i++ {
		if runes[i] != ' ' {
			out = append(out, runes[i])
			continue
		}
		next := i
		for next < len(runes) && runes[next] == ' ' {
			next++
		}
		if len(out) == 0 || next == len(runes) || !(isUnspacedCJK(out[len(out)-1]) && isUnspacedCJK(runes[next])) {
			out = append(out, runes[i:next]...)
		}
		i = next - 1
	}
	return string(out)
}

// isUnspacedCJK leaves Hangul out: Korean separates words with spaces.
func isUnspacedCJK(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana) ||
		(r >= 0x3001 && r <= 0x301F) || r == 'ー' || (r >= 0xFF01 && r <= 0xFF0F) || (r >= 0xFF1A && r <= 0xFF20)
}

// The tags PaddleOCR-VL marks table cells with: a filled or empty cell, one
// merged with its neighbors, and the end of a row.
var ocrCellTags = strings.NewReplacer("<ecel>", "<fcel>", "<lcel>", "<fcel>", "<ucel>", "<fcel>", "<xcel>", "<fcel>")

// cleanOCRTable turns a table answer into lines of cells separated by " | ".
// Text without table tags stays as it is.
func cleanOCRTable(text string) string {
	if !strings.Contains(text, "<nl>") && !strings.Contains(text, "<fcel>") {
		return text
	}
	var rows []string
	for row := range strings.SplitSeq(strings.ReplaceAll(text, "<nl>", "\n"), "\n") {
		// A tag opens its cell, though the first one of an answer is missing.
		row = strings.TrimPrefix(ocrCellTags.Replace(strings.TrimSpace(row)), "<fcel>")
		cells := strings.Split(row, "<fcel>")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		if joined := strings.Join(cells, " | "); strings.Trim(joined, " |") != "" {
			rows = append(rows, joined)
		}
	}
	return strings.Join(rows, "\n")
}

// OCRTimeout bounds one recognition request, which runs on the CPU by default.
const OCRTimeout = 300 * time.Second

// OCRGenParams are the sampling options of a recognition request: reading
// text has one right answer, so sampling is off.
func OCRGenParams() GenerationParams {
	return GenerationParams{Temperature: 0, TopP: 1, TopK: 1, RepeatPenalty: 1, MaxTokens: 4096}
}

// RecognizeImage asks a local image model for the text of a PNG image.
func RecognizeImage(ctx context.Context, endpoint Endpoint, model OCRModel, png []byte) (OCRResult, error) {
	content := []map[string]any{
		{"type": "image_url", "image_url": map[string]string{
			"url": "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)}},
		{"type": "text", "text": model.Prompt},
	}
	result, err := streamChat(ctx, endpoint, model.ID, OCRGenParams(), content, nil)
	if err != nil {
		return OCRResult{}, err
	}
	if result.Cancelled {
		return OCRResult{}, ctx.Err()
	}
	return OCRResult{Text: cleanOCRTable(result.Text), Truncated: result.FinishReason == "length"}, nil
}
