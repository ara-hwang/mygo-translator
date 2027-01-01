package core

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestIsNewerVersion(t *testing.T) {
	for _, test := range []struct {
		latest, current string
		want, invalid   bool
	}{
		{"v0.10.0", "0.9.8", true, false},
		{"v1.0.0", "0.99.99", true, false},
		{"v0.3.0", "0.3.0+local", false, false},
		{"v0.2.9", "0.3.0", false, false},
		{"v0.3.0", "0.3.0-rc.1", true, false},
		{"v0.3.0-rc.10", "0.3.0-rc.2", true, false},
		{"v0.3.0-rc.2", "0.3.0-rc.x", false, false},
		{"v0.3.0-rc", "0.3.0-rc.1", false, false},
		{"v0.3.0-rc.2", "0.3.0", false, false},
		{"v2027.01.01", "0.4.0", true, false},
		{"v2027.01.01", "2027.01.01", false, false},
		{"v2027.02.01", "v2027.01.31", true, false},
		{"v2027.01.02", "v2027.01.01", true, false},
		{"v2027.01.01", "v2027.1.1", false, false},
		{"v2027.1.1", "v2027.01.01", false, false},
		{"v2027.01.01", "v2027.01.01-rc.1", true, false},
		{"latest", "0.3.0", false, true},
		{"v0.3.0-rc.01", "0.3.0", false, true},
	} {
		t.Run(test.latest+"/"+test.current, func(t *testing.T) {
			got, err := IsNewerVersion(test.latest, test.current)
			if got != test.want || (err != nil) != test.invalid {
				t.Fatalf("got %v, %v; want %v, invalid=%v", got, err, test.want, test.invalid)
			}
		})
	}
}

func TestCheckAppRelease(t *testing.T) {
	const setup = "mygo-translator-0.3.0-windows-x64-setup.exe"
	const portable = "mygo-translator-v0.3.0-windows-x64.zip"
	for _, fallback := range []bool{false, true} {
		t.Run(fmt.Sprintf("fallback=%v", fallback), func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/api":
					if fallback {
						http.Error(w, "rate limited", http.StatusForbidden)
						return
					}
					fmt.Fprintf(w, `{"tag_name":"v0.3.0","assets":[{"name":%q,"size":42},{"name":%q,"size":23},{"name":"other.exe"}]}`, setup, portable)
				case "/repo/releases/latest":
					http.Redirect(w, r, "/repo/releases/tag/v0.3.0", http.StatusFound)
				case "/repo/releases/tag/v0.3.0":
					fmt.Fprint(w, "release")
				case "/repo/releases/expanded_assets/v0.3.0":
					fmt.Fprintf(w, `<a href="/repo/releases/download/v0.3.0/%s">Installer</a><a href="/repo/releases/download/v0.3.0/%s">Portable</a>`, setup, portable)
				default:
					http.NotFound(w, r)
				}
			}))
			defer s.Close()
			r, err := checkAppRelease(t.Context(), s.Client(), s.URL+"/api", s.URL+"/repo")
			if err != nil || r.Tag != "v0.3.0" || len(r.assets) != 2 {
				t.Fatalf("release = %+v, %v", r, err)
			}
			for installed, name := range map[bool]string{true: setup, false: portable} {
				asset, err := r.Asset(installed)
				if err != nil || asset.name != name || (!fallback && asset.size == 0) {
					t.Fatalf("asset(%v) = %+v, %v; want %s", installed, asset, err, name)
				}
			}
			delete(r.assets, setup)
			if _, err := r.Asset(true); err == nil {
				t.Fatal("installed app must not fall back to portable asset")
			}
		})
	}
}

func TestDownloadUpdateValidatesAsset(t *testing.T) {
	const payload = "asset"
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, payload)
	}))
	defer s.Close()
	digest := fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(payload)))
	for _, test := range []struct {
		name  string
		asset UpdateAsset
		valid bool
	}{
		{"valid", UpdateAsset{size: int64(len(payload)), digest: digest}, true},
		{"without GitHub digest", UpdateAsset{}, true},
		{"wrong size", UpdateAsset{size: 1, digest: digest}, false},
		{"wrong checksum", UpdateAsset{digest: "sha256:bad"}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			var out bytes.Buffer
			var done, total int64
			checksum, err := downloadUpdate(t.Context(), s.Client(), s.URL, test.asset, &out, func(n, size int64) {
				done, total = n, size
			})
			if (err == nil) != test.valid {
				t.Fatalf("download error = %v, want valid=%v", err, test.valid)
			}
			if test.valid && (out.String() != payload || done != int64(len(payload)) || total != done) {
				t.Fatalf("download = %q, %d/%d", out.String(), done, total)
			}
			if test.valid && checksum != sha256.Sum256([]byte(payload)) {
				t.Fatalf("download checksum = %x", checksum)
			}
		})
	}
}

func TestStagePortableUpdate(t *testing.T) {
	for _, entry := range []string{updateExe, "../" + updateExe, "payload.exe"} {
		t.Run(entry, func(t *testing.T) {
			dir := t.TempDir()
			file := filepath.Join(dir, "release.zip")
			f, err := os.Create(file)
			if err != nil {
				t.Fatal(err)
			}
			z := zip.NewWriter(f)
			for _, name := range []string{entry, "settings.json"} {
				in, err := z.Create(name)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := fmt.Fprint(in, "payload"); err != nil {
					t.Fatal(err)
				}
			}
			if err := z.Close(); err != nil {
				t.Fatal(err)
			}
			if err := f.Close(); err != nil {
				t.Fatal(err)
			}
			staged, err := stagePortableUpdate(file, filepath.Join(dir, updateExe))
			if entry != updateExe {
				if err == nil {
					t.Fatalf("staged unexpected binary at %q", staged)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(staged)
			if string(data) != "payload" || err != nil {
				t.Fatalf("staged payload = %q, %v", data, err)
			}
			if _, err := os.Stat(filepath.Join(dir, "settings.json")); !os.IsNotExist(err) {
				t.Fatalf("unexpected extraction of settings.json: %v", err)
			}
		})
	}
}
