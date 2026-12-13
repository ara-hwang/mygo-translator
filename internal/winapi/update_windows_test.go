//go:build windows

package winapi

import (
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestLockVerifiedInstaller(t *testing.T) {
	path := filepath.Join(t.TempDir(), "installer.exe")
	content := []byte("downloaded installer")
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatal(err)
	}
	if f, err := lockVerifiedInstaller(path, sha256.Sum256([]byte("different file"))); err == nil {
		f.Close()
		t.Fatal("accepted a file that did not match the download checksum")
	}
	f, err := lockVerifiedInstaller(path, sha256.Sum256(content))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	w, err := os.OpenFile(path, os.O_WRONLY, 0)
	if w != nil {
		w.Close()
	}
	if !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		t.Errorf("open for writing: %v; want sharing violation", err)
	}
	if err := os.Rename(path, path+".moved"); !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		t.Errorf("rename: %v; want sharing violation", err)
	}
}
