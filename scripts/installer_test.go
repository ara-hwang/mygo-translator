package scripts

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

// mygo names the login entry by its package identifier, or by the app name
// when the exe is a plain `go build` as in the release.
func TestInstallerDeletesLoginEntries(t *testing.T) {
	script, err := os.ReadFile("installer.iss")
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile("../internal/app/app.go")
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := os.ReadFile("../mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var pkg struct{ Name, Identifier string }
	if err := json.Unmarshal(manifest, &pkg); err != nil {
		t.Fatal(err)
	}
	appName := regexp.MustCompile(`mygo\.App\.SetName\("([^"]+)"\)`).FindSubmatch(source)
	if appName == nil || string(appName[1]) != pkg.Name {
		t.Fatalf("app name %q does not match mygo.json name %q", appName, pkg.Name)
	}
	define := regexp.MustCompile(`(?m)^#define AppName "([^"]+)"`).FindSubmatch(script)
	if define == nil || string(define[1]) != pkg.Name {
		t.Fatalf("installer AppName %q does not match mygo.json name %q", define, pkg.Name)
	}
	text := strings.ReplaceAll(string(script), "\r\n", "\n")
	for _, key := range []string{
		`Software\Microsoft\Windows\CurrentVersion\Run`,
		`Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`,
	} {
		for _, value := range []string{"{#AppName}", pkg.Identifier} {
			line := `Root: HKCU; Subkey: "` + key + `"; ValueType: none; ValueName: "` + value + `"; Flags: uninsdeletevalue`
			if !strings.Contains(text, line+"\n") {
				t.Errorf("installer does not delete %s value %q on uninstall", key, value)
			}
		}
		for _, value := range []string{"Offline Translator", "app.offlinetranslator"} {
			line := `Root: HKCU; Subkey: "` + key + `"; ValueType: none; ValueName: "` + value + `"; Flags: deletevalue uninsdeletevalue`
			if !strings.Contains(text, line+"\n") {
				t.Errorf("installer does not delete legacy %s value %q on install and uninstall", key, value)
			}
		}
	}
}
