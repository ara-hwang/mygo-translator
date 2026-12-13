package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mygo-translator/internal/core"
)

func TestRunRuntimeDownloadHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	dest := filepath.Join(t.TempDir(), "runtime")
	a := &App{
		paths:              core.AppPathsFromRoot(filepath.Dir(dest)),
		RuntimeDownloading: true,
	}
	a.runRuntimeDownload(context.Background(), core.RuntimeVariantCPU, dest, core.RuntimeInstallOptions{
		BaseURL: server.URL,
		Client:  server.Client(),
	})

	if a.RuntimeDownloading {
		t.Fatal("RuntimeDownloading should be false after failure")
	}
	if !strings.Contains(a.RuntimeError, "503") {
		t.Fatalf("expected HTTP 503 in RuntimeError, got %q", a.RuntimeError)
	}
	if a.Notice == "" {
		t.Fatal("expected Notice on runtime download failure")
	}
	if _, err := os.Stat(filepath.Join(dest, core.ServerBinary())); !os.IsNotExist(err) {
		t.Fatalf("failed download must not install runtime: %v", err)
	}
}

func TestRunRuntimeDownloadCancelClearsState(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unexpected", http.StatusInternalServerError)
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	dest := filepath.Join(t.TempDir(), "runtime")
	a := &App{
		paths:              core.AppPathsFromRoot(filepath.Dir(dest)),
		RuntimeDownloading: true,
		RuntimeError:       "previous error",
	}
	a.runRuntimeDownload(ctx, core.RuntimeVariantCPU, dest, core.RuntimeInstallOptions{
		BaseURL: server.URL,
		Client:  server.Client(),
	})

	if a.RuntimeDownloading {
		t.Fatal("RuntimeDownloading should be false after cancel")
	}
	if a.RuntimeError != "" {
		t.Fatalf("cancel should clear RuntimeError, got %q", a.RuntimeError)
	}
	if !strings.Contains(a.Notice, "취소") {
		t.Fatalf("expected cancel notice, got %q", a.Notice)
	}
}

func TestRuntimeHardwareSummary(t *testing.T) {
	specs := core.SystemSpecs{
		TotalRAMBytes: 16 * 1024 * 1024 * 1024,
		VRAMDetected:  true,
		VRAMBytes:     8 * 1024 * 1024 * 1024,
		GPUName:       "NVIDIA GeForce RTX 4060",
	}
	got := runtimeHardwareSummary(specs)
	if !strings.Contains(got, "RAM 16 GB") || !strings.Contains(got, "NVIDIA GeForce RTX 4060") {
		t.Fatalf("unexpected hardware summary: %q", got)
	}
}
