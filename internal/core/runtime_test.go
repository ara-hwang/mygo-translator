package core

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func makeTestZip(t *testing.T, files map[string][]byte) ([]byte, string) {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	sum := sha256.Sum256(data)
	return data, strings.ToUpper(hex.EncodeToString(sum[:]))
}

func TestRuntimeVariantsMatchSetupScript(t *testing.T) {
	scriptPath := filepath.Join("..", "..", "scripts", "setup-runtime.ps1")
	raw, err := os.ReadFile(scriptPath)
	if err != nil {
		t.Fatalf("read setup-runtime.ps1: %v", err)
	}
	script := string(raw)

	tagMatch := regexp.MustCompile(`\$releaseTag\s*=\s*'([^']+)'`).FindStringSubmatch(script)
	if len(tagMatch) != 2 {
		t.Fatalf("could not find $releaseTag in setup-runtime.ps1")
	}
	if tagMatch[1] != RuntimeReleaseTag {
		t.Fatalf("release tag mismatch: core=%q, script=%q", RuntimeReleaseTag, tagMatch[1])
	}

	// Verify every variant and asset in RuntimeVariants exists in setup-runtime.ps1
	// with the exact same filename and SHA-256 digest.
	assetRe := regexp.MustCompile(`'([^']+\.zip)'\s*=\s*'([A-Fa-f0-9]{64})'`)
	matches := assetRe.FindAllStringSubmatch(script, -1)
	scriptAssets := make(map[string]string, len(matches))
	for _, m := range matches {
		scriptAssets[m[1]] = strings.ToUpper(m[2])
	}

	coreAssets := make(map[string]string)
	for _, v := range RuntimeVariants {
		if len(v.Assets) == 0 {
			t.Fatalf("variant %q has no assets", v.ID)
		}
		for _, a := range v.Assets {
			coreAssets[a.Name] = strings.ToUpper(a.SHA256)
			want, ok := scriptAssets[a.Name]
			if !ok {
				t.Errorf("asset %q in core missing from setup-runtime.ps1", a.Name)
				continue
			}
			if want != strings.ToUpper(a.SHA256) {
				t.Errorf("SHA-256 mismatch for %q: core=%s, script=%s", a.Name, a.SHA256, want)
			}
		}
	}
	for name := range scriptAssets {
		if _, ok := coreAssets[name]; !ok {
			t.Errorf("asset %q in setup-runtime.ps1 missing from core.RuntimeVariants", name)
		}
	}
}

func TestRecommendedRuntimeVariant(t *testing.T) {
	for _, tc := range []struct {
		name  string
		specs SystemSpecs
		want  RuntimeVariantID
	}{
		{
			name:  "no GPU detected",
			specs: SystemSpecs{TotalRAMBytes: 16 * giB},
			want:  RuntimeVariantCPU,
		},
		{
			name:  "dedicated GPU under 2GB",
			specs: SystemSpecs{VRAMDetected: true, VRAMBytes: giB, GPUName: "NVIDIA GeForce GT 710"},
			want:  RuntimeVariantCPU,
		},
		{
			name:  "NVIDIA RTX 8GB",
			specs: SystemSpecs{VRAMDetected: true, VRAMBytes: 8 * giB, GPUName: "NVIDIA GeForce RTX 4060"},
			want:  RuntimeVariantCUDA,
		},
		{
			name:  "AMD Radeon 8GB",
			specs: SystemSpecs{VRAMDetected: true, VRAMBytes: 8 * giB, GPUName: "AMD Radeon RX 7600"},
			want:  RuntimeVariantVulkan,
		},
		{
			name:  "Intel Arc 8GB",
			specs: SystemSpecs{VRAMDetected: true, VRAMBytes: 8 * giB, GPUName: "Intel(R) Arc(TM) A750 Graphics"},
			want:  RuntimeVariantVulkan,
		},
		{
			name:  "VRAM detected but empty GPU name",
			specs: SystemSpecs{VRAMDetected: true, VRAMBytes: 8 * giB},
			want:  RuntimeVariantCPU,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := RecommendedRuntimeVariant(tc.specs); got != tc.want {
				t.Fatalf("RecommendedRuntimeVariant(%+v) = %q, want %q", tc.specs, got, tc.want)
			}
		})
	}
}

func TestInstallRuntimeSingleZipSuccess(t *testing.T) {
	zipData, digest := makeTestZip(t, map[string][]byte{
		"build/bin/llama-server.exe": []byte("server-bin"),
		"build/bin/ggml.dll":         []byte("ggml-dll"),
		"README.md":                  []byte("ignored"),
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/llama-test-cpu.zip" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(zipData)
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "runtime")
	variant := RuntimeVariant{
		ID: RuntimeVariantCPU,
		Assets: []RuntimeAsset{
			{Name: "llama-test-cpu.zip", SHA256: digest},
		},
	}
	var phases []RuntimeInstallPhase
	installed, err := installRuntimeVariant(context.Background(), variant, dest, RuntimeInstallOptions{
		BaseURL: srv.URL,
		Client:  srv.Client(),
		OnProgress: func(p RuntimeInstallProgress) {
			phases = append(phases, p.Phase)
		},
	})
	if err != nil {
		t.Fatalf("installRuntimeVariant failed: %v", err)
	}
	if installed != filepath.Join(dest, "llama-server.exe") {
		t.Fatalf("installed path = %q, want %q", installed, filepath.Join(dest, "llama-server.exe"))
	}
	for name, want := range map[string]string{
		"llama-server.exe": "server-bin",
		"ggml.dll":         "ggml-dll",
	} {
		got, err := os.ReadFile(filepath.Join(dest, name))
		if err != nil || string(got) != want {
			t.Fatalf("file %s = %q (%v), want %q", name, got, err, want)
		}
	}
	if _, err := os.Stat(filepath.Join(dest, "README.md")); !os.IsNotExist(err) {
		t.Fatalf("non-binary README.md should not be extracted")
	}
	if len(phases) == 0 || phases[len(phases)-1] != RuntimePhaseExtracting {
		t.Fatalf("expected extracting as final phase, got %v", phases)
	}
}

func TestInstallRuntimeMultiZipVerifiesAllBeforeExtract(t *testing.T) {
	firstZip, firstDigest := makeTestZip(t, map[string][]byte{
		"llama-server.exe": []byte("new-server"),
	})
	secondZip, _ := makeTestZip(t, map[string][]byte{
		"cudart64_12.dll": []byte("cuda-dll"),
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/first.zip":
			_, _ = w.Write(firstZip)
		case "/second.zip":
			_, _ = w.Write(secondZip)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "runtime")
	if err := os.MkdirAll(dest, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dest, "llama-server.exe"), []byte("existing"), 0o644); err != nil {
		t.Fatal(err)
	}

	variant := RuntimeVariant{
		ID: RuntimeVariantCUDA,
		Assets: []RuntimeAsset{
			{Name: "first.zip", SHA256: firstDigest},
			{Name: "second.zip", SHA256: strings.Repeat("0", 64)},
		},
	}
	_, err := installRuntimeVariant(context.Background(), variant, dest, RuntimeInstallOptions{
		BaseURL: srv.URL,
		Client:  srv.Client(),
	})
	if err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("expected SHA-256 mismatch error, got %v", err)
	}
	got, err := os.ReadFile(filepath.Join(dest, "llama-server.exe"))
	if err != nil || string(got) != "existing" {
		t.Fatalf("existing runtime should be untouched after verification failure: %q (%v)", got, err)
	}
	if _, err := os.Stat(filepath.Join(dest, "cudart64_12.dll")); !os.IsNotExist(err) {
		t.Fatalf("second zip must not be extracted on SHA-256 mismatch")
	}
}

func TestInstallRuntimeRejectsZipTraversalAndMissingServer(t *testing.T) {
	t.Run("zip path traversal rejected", func(t *testing.T) {
		zipData, digest := makeTestZip(t, map[string][]byte{
			"../evil.dll":      []byte("bad"),
			"llama-server.exe": []byte("server"),
		})
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write(zipData)
		}))
		defer srv.Close()

		dest := filepath.Join(t.TempDir(), "runtime")
		variant := RuntimeVariant{
			ID:     RuntimeVariantCPU,
			Assets: []RuntimeAsset{{Name: "a.zip", SHA256: digest}},
		}
		if _, err := installRuntimeVariant(context.Background(), variant, dest, RuntimeInstallOptions{
			BaseURL: srv.URL,
			Client:  srv.Client(),
		}); err == nil {
			t.Fatal("expected traversal zip to fail")
		}
		if _, err := os.Stat(dest); !os.IsNotExist(err) {
			t.Fatalf("dest should not be created on rejected zip")
		}
	})

	t.Run("missing llama-server.exe rejected", func(t *testing.T) {
		zipData, digest := makeTestZip(t, map[string][]byte{
			"ggml.dll": []byte("dll-only"),
		})
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write(zipData)
		}))
		defer srv.Close()

		dest := filepath.Join(t.TempDir(), "runtime")
		variant := RuntimeVariant{
			ID:     RuntimeVariantCPU,
			Assets: []RuntimeAsset{{Name: "a.zip", SHA256: digest}},
		}
		if _, err := installRuntimeVariant(context.Background(), variant, dest, RuntimeInstallOptions{
			BaseURL: srv.URL,
			Client:  srv.Client(),
		}); err == nil {
			t.Fatal("expected missing llama-server.exe to fail")
		}
	})
}

func TestInstallRuntimeHTTPErrorAndCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "runtime")
	if _, err := InstallRuntime(context.Background(), RuntimeVariantCPU, dest, RuntimeInstallOptions{
		BaseURL: srv.URL,
		Client:  srv.Client(),
	}); err == nil || !strings.Contains(err.Error(), "503") {
		t.Fatalf("expected HTTP 503 error, got %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := InstallRuntime(ctx, RuntimeVariantCPU, dest, RuntimeInstallOptions{
		BaseURL: srv.URL,
		Client:  srv.Client(),
	}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestRuntimeInstallProgressFormatting(t *testing.T) {
	p := RuntimeInstallProgress{
		Phase:      RuntimePhaseDownloading,
		AssetName:  "first.zip",
		AssetIndex: 1,
		AssetCount: 2,
		Downloaded: 50 * 1024 * 1024,
		Total:      100 * 1024 * 1024,
	}
	if got := p.Fraction(); got != 0.25 {
		t.Fatalf("Fraction() = %v, want 0.25", got)
	}
	if got := p.Label(); !strings.Contains(got, "[1/2]") || !strings.Contains(got, "50%") {
		t.Fatalf("unexpected Label(): %q", got)
	}

	p.Phase = RuntimePhaseVerifying
	if got := p.Fraction(); got != 0.5 {
		t.Fatalf("verifying Fraction() = %v, want 0.5", got)
	}
	if got := p.Label(); !strings.Contains(got, "SHA-256") {
		t.Fatalf("unexpected verifying Label(): %q", got)
	}

	p.Phase = RuntimePhaseExtracting
	if got := p.Fraction(); got != 1.0 {
		t.Fatalf("extracting Fraction() = %v, want 1.0", got)
	}
}
