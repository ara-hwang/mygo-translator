//go:build windows

package winapi

import (
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const updateUninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\{7C0D5E2A-9B46-4F8B-A1D3-2E6F5C8907A4}}_is1`

func IsInstalledApp(exe string) bool {
	for _, hive := range []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER} {
		key, err := registry.OpenKey(hive, updateUninstallKey, registry.QUERY_VALUE|registry.WOW64_64KEY)
		if err != nil {
			continue
		}
		dir, _, err := key.GetStringValue("InstallLocation")
		key.Close()
		if err == nil && dir != "" && strings.EqualFold(filepath.Clean(dir), filepath.Dir(exe)) {
			return true
		}
	}
	return false
}

func RunUpdateInstaller(file, dir string) error {
	verb, _ := windows.UTF16PtrFromString("runas")
	exe, err := windows.UTF16PtrFromString(file)
	if err != nil {
		return err
	}
	args, err := windows.UTF16PtrFromString(`/DIR="` + dir + `"`)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, verb, exe, args, nil, windows.SW_SHOWNORMAL)
}

func SystemPowerShell() (string, error) {
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "WindowsPowerShell", "v1.0", "powershell.exe"), nil
}
