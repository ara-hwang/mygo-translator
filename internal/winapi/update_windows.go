//go:build windows

package winapi

import (
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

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

func RunUpdateInstaller(file, dir string, checksum [sha256.Size]byte) error {
	locked, err := lockVerifiedInstaller(file, checksum)
	if err != nil {
		return err
	}
	defer locked.Close()

	verb, _ := windows.UTF16PtrFromString("runas")
	exe, err := windows.UTF16PtrFromString(file)
	if err != nil {
		return err
	}
	args, err := windows.UTF16PtrFromString(`/DIR="` + dir + `"`)
	if err != nil {
		return err
	}
	info := shellExecuteInfo{mask: seeMaskNoCloseProcess | seeMaskNoAsync, verb: verb, file: exe, parameters: args, show: windows.SW_SHOWNORMAL}
	info.size = uint32(unsafe.Sizeof(info))
	ok, _, err := shellExecuteEx.Call(uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return err
	}
	if info.process == 0 {
		return errors.New("installer launch returned no process")
	}
	return windows.CloseHandle(info.process)
}

const (
	seeMaskNoCloseProcess = 0x40
	seeMaskNoAsync        = 0x100
)

var shellExecuteEx = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")

type shellExecuteInfo struct {
	size, mask                        uint32
	window                            windows.Handle
	verb, file, parameters, directory *uint16
	show                              int32
	instance                          windows.Handle
	idList                            uintptr
	class                             *uint16
	classKey                          windows.Handle
	hotKey                            uint32
	iconOrMonitor, process            windows.Handle
}

func lockVerifiedInstaller(path string, checksum [sha256.Size]byte) (*os.File, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil,
		windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(handle), path)
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(handle, &info); err != nil {
		f.Close()
		return nil, err
	}
	if info.FileAttributes&(windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_DIRECTORY) != 0 {
		f.Close()
		return nil, errors.New("update installer is not a regular file")
	}
	hash := sha256.New()
	if _, err := io.Copy(hash, f); err != nil {
		f.Close()
		return nil, err
	}
	var actual [sha256.Size]byte
	hash.Sum(actual[:0])
	if actual != checksum {
		f.Close()
		return nil, errors.New("update installer changed after download")
	}
	return f, nil
}

func SystemPowerShell() (string, error) {
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "WindowsPowerShell", "v1.0", "powershell.exe"), nil
}
