package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"offline-translator/internal/core"
)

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
