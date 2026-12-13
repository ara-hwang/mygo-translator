//go:build windows

package app

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"unicode/utf16"

	"golang.org/x/sys/windows"
	"mygo-translator/internal/core"
	"mygo-translator/internal/winapi"
)

const appUpdateSupported = true

func startAppUpdate(ctx context.Context, release core.AppRelease, progress func(int64, int64)) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	installed := winapi.IsInstalledApp(exe)
	update, cleanup, err := core.PrepareAppUpdate(ctx, release, exe, installed, progress)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		cleanup()
		return err
	}
	if installed {
		err = winapi.RunUpdateInstaller(update.Path, filepath.Dir(exe), update.SHA256)
	} else {
		err = startPortableUpdate(exe, update.Path)
	}
	if err != nil {
		cleanup()
	}
	return err
}

func startPortableUpdate(exe, staged string) error {
	powershell, err := winapi.SystemPowerShell()
	if err != nil {
		return err
	}
	encoded := make([]byte, 0, len(portableUpdateScript)*2)
	for _, v := range utf16.Encode([]rune(portableUpdateScript)) {
		encoded = binary.LittleEndian.AppendUint16(encoded, v)
	}
	cmd := exec.Command(powershell, "-NoProfile", "-NonInteractive", "-EncodedCommand", base64.StdEncoding.EncodeToString(encoded))
	cmd.SysProcAttr = &windows.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	cmd.Dir = filepath.Dir(powershell)
	cmd.Env = append(os.Environ(),
		"MYGO_UPDATE_TARGET="+exe,
		"MYGO_UPDATE_STAGED="+staged,
		"MYGO_UPDATE_PID="+strconv.Itoa(os.Getpid()),
	)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("launch portable updater: %w", err)
	}
	_ = cmd.Process.Release()
	return nil
}

const portableUpdateScript = `
$ErrorActionPreference = 'Stop'
$target = $env:MYGO_UPDATE_TARGET
$staged = $env:MYGO_UPDATE_STAGED
$backup = "$staged.bak"
$env:MYGO_UPDATE_TARGET = $null
$env:MYGO_UPDATE_STAGED = $null
$parent = Get-Process -Id ([int]$env:MYGO_UPDATE_PID) -ErrorAction SilentlyContinue
$env:MYGO_UPDATE_PID = $null
$replaced = $false
try {
    if ($parent -and -not $parent.WaitForExit(60000)) {
        throw 'The app did not exit.'
    }
    [IO.File]::Replace($staged, $target, $backup)
    $replaced = $true
    Start-Process -FilePath $target -WorkingDirectory ([IO.Path]::GetDirectoryName($target))
    Remove-Item -LiteralPath $backup -ErrorAction SilentlyContinue
} catch {
    $failure = $_
    if ($replaced -or [IO.File]::Exists($backup)) {
        try {
            if (-not [IO.File]::Exists($target)) {
                [IO.File]::Move($backup, $target)
            } elseif ($replaced) {
                [IO.File]::Replace($backup, $target, [NullString]::Value)
            }
        } catch {
            $failure = "$failure; Backup: $backup; $_"
        }
    }
    Add-Type -AssemblyName System.Windows.Forms
    [void][Windows.Forms.MessageBox]::Show([string]$failure, 'mygo-translator update failed')
} finally {
    Remove-Item -LiteralPath $staged -ErrorAction SilentlyContinue
}
`
