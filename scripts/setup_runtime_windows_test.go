package scripts

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestSetupRuntimeUsesExistingDataRoot(t *testing.T) {
	script, err := filepath.Abs("setup-runtime.ps1")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		roots []string
		want  string
	}{
		{"legacy only", []string{"offline-translator"}, "offline-translator"},
		{"both roots", []string{"offline-translator", "mygo-translator"}, "mygo-translator"},
		{"new only", []string{"mygo-translator"}, "mygo-translator"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			local := t.TempDir()
			for _, root := range tc.roots {
				runtime := filepath.Join(local, root, "runtime")
				if err := os.MkdirAll(runtime, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(runtime, "llama-server.exe"), nil, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", script)
			cmd.Env = append(os.Environ(), "LOCALAPPDATA="+local)
			out, err := cmd.CombinedOutput()
			if err != nil || !strings.Contains(string(out), filepath.Join(local, tc.want, "runtime")) {
				t.Fatalf("runtime destination: %v\n%s", err, out)
			}
		})
	}
}

func TestSetupRuntimeSHA256(t *testing.T) {
	script, err := os.ReadFile("setup-runtime.ps1")
	if err != nil {
		t.Fatal(err)
	}
	archive := []byte("local archive fixture")
	digest := fmt.Sprintf("%X", sha256.Sum256(archive))

	for _, tc := range []struct {
		variant        string
		verifiedSuffix string
		mismatch       string
	}{
		{variant: "cpu", verifiedSuffix: "bin-win-cpu-x64.zip"},
		{variant: "cuda", verifiedSuffix: "bin-win-cuda-12.4-x64.zip", mismatch: "cudart-llama-bin-win-cuda-12.4-x64.zip"},
		{variant: "vulkan", verifiedSuffix: "bin-win-vulkan-x64.zip"},
		{variant: "hip", verifiedSuffix: "bin-win-rocm-10.0-x64.zip"},
	} {
		t.Run(tc.variant, func(t *testing.T) {
			dir := t.TempDir()
			scriptPath := filepath.Join(dir, "setup-runtime.ps1")
			fixture := filepath.Join(dir, "fixture.zip")
			destination := filepath.Join(dir, "installed")
			addFixtureHash := regexp.MustCompile(`(?m)^([ \t]*'llama-[^']+` + regexp.QuoteMeta(tc.verifiedSuffix) + `'[ \t]*=[ \t]*')[A-F0-9]{64}(')`)
			if len(addFixtureHash.FindAll(script, -1)) != 1 {
				t.Fatalf("expected one pinned asset ending in %s", tc.verifiedSuffix)
			}
			if err := os.WriteFile(scriptPath, addFixtureHash.ReplaceAll(script, []byte("${1}"+digest+"${2}")), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(fixture, archive, 0o644); err != nil {
				t.Fatal(err)
			}
			if tc.mismatch != "" {
				if err := os.Mkdir(destination, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(destination, "llama-server.exe"), []byte("existing"), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", setupRuntimeHarness)
			cmd.Env = append(os.Environ(),
				"LLAMA_TEST_FIXTURE="+fixture,
				"LLAMA_TEST_SCRIPT="+scriptPath,
				"LLAMA_TEST_VARIANT="+tc.variant,
				"LLAMA_TEST_DESTINATION="+destination,
				"LLAMA_TEST_MISMATCH="+tc.mismatch,
			)
			out, err := cmd.CombinedOutput()
			output := string(out)
			if tc.mismatch != "" {
				if err == nil || !strings.Contains(output, "SHA-256 mismatch for "+tc.mismatch) ||
					!strings.Contains(output, "Verified SHA-256: llama-") ||
					!regexp.MustCompile(`got\s+`+digest).MatchString(output) || strings.Contains(output, "Unexpected extraction") {
					t.Fatalf("expected second ZIP to fail verification before extraction: %v\n%s", err, output)
				}
				binary, err := os.ReadFile(filepath.Join(destination, "llama-server.exe"))
				if err != nil || string(binary) != "existing" {
					t.Fatalf("existing installation changed: %q, %v", binary, err)
				}
				return
			}
			if err != nil || !strings.Contains(output, "Verified SHA-256:") {
				t.Fatalf("setup did not verify the ZIP: %v\n%s", err, output)
			}
			if _, err := os.Stat(filepath.Join(destination, "llama-server.exe")); err != nil {
				t.Fatal(err)
			}
		})
	}
}

const setupRuntimeHarness = `
$ErrorActionPreference = 'Stop'
$env:PSModulePath = "$PSHOME\Modules"
function Invoke-WebRequest($Uri, $OutFile, [switch]$UseBasicParsing) {
    if ($Uri -notmatch '^https://github\.com/ggml-org/llama\.cpp/releases/download/b\d+/[^/]+\.zip$') {
        throw "Expected an exact GitHub release URL, got $Uri"
    }
    Copy-Item -LiteralPath $env:LLAMA_TEST_FIXTURE -Destination $OutFile
}
function Expand-Archive($LiteralPath, $DestinationPath, [switch]$Force) {
    if ($env:LLAMA_TEST_MISMATCH) { throw 'Unexpected extraction' }
    New-Item -ItemType File -Path (Join-Path $DestinationPath 'llama-server.exe') | Out-Null
}
& $env:LLAMA_TEST_SCRIPT -Variant $env:LLAMA_TEST_VARIANT -Destination $env:LLAMA_TEST_DESTINATION -Force
`
