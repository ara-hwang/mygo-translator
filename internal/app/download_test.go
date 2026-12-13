package app

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mygo-translator/internal/core"
)

func TestDownloadValidatesResumeAndFinalSize(t *testing.T) {
	for _, tc := range []struct {
		name, contentRange, firstBody, fullBody, want string
	}{
		{"resume", "bytes 3-5/6", "def", "", "abcdef"},
		{"wrong offset", "bytes 0-5/6", "xxxxxx", "abcdef", "abcdef"},
		{"wrong total", "bytes 3-6/7", "xxxx", "abcdef", "abcdef"},
		{"short retry", "bytes 0-3/4", "xxxx", "abcd", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Range") == "bytes=3-" {
					w.Header().Set("Content-Range", tc.contentRange)
					w.WriteHeader(http.StatusPartialContent)
					fmt.Fprint(w, tc.firstBody)
					return
				}
				fmt.Fprint(w, tc.fullBody)
			}))
			defer server.Close()
			option := core.RecommendedModel()
			option.SizeBytes = 6
			dest := filepath.Join(t.TempDir(), option.FileName())
			part := core.PartPath(dest)
			if err := os.WriteFile(part, []byte("abc"), 0o644); err != nil {
				t.Fatal(err)
			}
			a := &App{DownloadID: option.ID, settings: core.DefaultSettings(), paths: core.AppPathsFromRoot(t.TempDir())}
			a.runDownload(context.Background(), option, server.URL, dest, part, false)
			got, err := os.ReadFile(dest)
			if tc.want == "" {
				if !os.IsNotExist(err) || !strings.Contains(a.Notice, "모델 파일 크기") {
					t.Fatalf("short model installed or not reported: %q, %v, %q", got, err, a.Notice)
				}
			} else if err != nil || string(got) != tc.want {
				t.Fatalf("installed %q, want %q: %v", got, tc.want, err)
			}
		})
	}
}

func TestDownloadHTTPErrorDoesNotInstallModel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not available", http.StatusServiceUnavailable)
	}))
	defer server.Close()
	option := core.RecommendedModel()
	dest := filepath.Join(t.TempDir(), option.FileName())
	a := &App{DownloadID: option.ID}
	a.runDownload(context.Background(), option, server.URL, dest, core.PartPath(dest), true)
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("HTTP error response must not install a model: %v", err)
	}
	if a.DownloadID != "" || a.Notice == "" {
		t.Fatalf("download should end with a retryable error: download=%q notice=%q", a.DownloadID, a.Notice)
	}
}
