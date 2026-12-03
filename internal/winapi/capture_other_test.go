//go:build !windows

package winapi

import "testing"

func TestCopyTextEmpty(t *testing.T) {
	if err := CopyText(""); err != nil {
		t.Fatalf("CopyText(%q) = %v, want nil", "", err)
	}
}

func TestCopyTextUnsupported(t *testing.T) {
	if err := CopyText("번역 결과"); err == nil {
		t.Fatal("CopyText returned nil on a non-Windows platform")
	}
}
