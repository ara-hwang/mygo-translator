//go:build !windows

package winapi

import (
	"context"
	"fmt"
	"image"

	"mygo-translator/internal/core"
)

// SupportsOCR reports whether the system has a built-in text recognizer.
const SupportsOCR = false

// OCRMaxDimension is unused off Windows.
func OCRMaxDimension() int { return 0 }

// RecognizeText is unsupported off Windows.
func RecognizeText(context.Context, *image.RGBA, string) (core.OCRResult, error) {
	return core.OCRResult{}, fmt.Errorf("이 플랫폼에서는 내장 글자 인식을 지원하지 않습니다.")
}
