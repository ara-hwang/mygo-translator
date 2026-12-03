//go:build !windows

// Package winapi provides Windows integrations and non-Windows stubs.
package winapi

import "fmt"

// CaptureSelected is unsupported off Windows.
func CaptureSelected() (string, error) {
	return "", fmt.Errorf("이 플랫폼에서는 선택 텍스트 캡처를 지원하지 않습니다.")
}

// CopyText is unsupported off Windows; empty text is a no-op.
func CopyText(text string) error {
	if text == "" {
		return nil
	}
	return fmt.Errorf("이 플랫폼에서는 클립보드 복사를 지원하지 않습니다.")
}
