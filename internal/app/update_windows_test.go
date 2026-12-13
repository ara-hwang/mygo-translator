//go:build windows

package app

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mygo-translator/internal/winapi"
)

func TestPortableUpdateRestoresBackupAfterPartialReplace(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "mygo-translator.exe")
	staged := filepath.Join(dir, "update.exe")
	if err := os.WriteFile(target, []byte("old executable"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(staged, []byte("new executable"), 0600); err != nil {
		t.Fatal(err)
	}

	// Simulate ReplaceFileW error 1177 and capture the failure without opening a dialog.
	script := strings.Replace(portableUpdateScript,
		"[IO.File]::Replace($staged, $target, $backup)",
		"[IO.File]::Move($target, $backup); throw 'replacement failed after backup'", 1)
	script = strings.Replace(script,
		"[void][Windows.Forms.MessageBox]::Show([string]$failure, 'mygo-translator update failed')",
		"Write-Output ([string]$failure)", 1)

	powershell, err := winapi.SystemPowerShell()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, powershell, "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.Env = append(os.Environ(), "MYGO_UPDATE_TARGET="+target, "MYGO_UPDATE_STAGED="+staged, "MYGO_UPDATE_PID=-1")
	out, err := cmd.CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "replacement failed after backup" {
		t.Fatalf("update failure output = %q, %v", out, err)
	}
	data, err := os.ReadFile(target)
	if string(data) != "old executable" || err != nil {
		t.Fatalf("restored executable = %q, %v", data, err)
	}
	for _, file := range []string{staged, staged + ".bak"} {
		if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("expected %s to be removed, got %v", file, err)
		}
	}
}
