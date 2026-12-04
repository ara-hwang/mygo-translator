package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestApplyMygoThemePreservesModeAndSetsPalette(t *testing.T) {
	light := applyMygoTheme(ui.LightTheme())
	if light.Dark {
		t.Fatal("light theme should stay light")
	}
	if light.Font != appFontFamily {
		t.Fatalf("light font = %q, want %q", light.Font, appFontFamily)
	}
	if light.Accent != mygoBandBlue {
		t.Fatalf("light accent = %v, want %v", light.Accent, mygoBandBlue)
	}
	if light.Focus != mygoTomori {
		t.Fatalf("light focus = %v, want %v", light.Focus, mygoTomori)
	}

	dark := applyMygoTheme(ui.DarkTheme())
	if !dark.Dark {
		t.Fatal("dark theme should stay dark")
	}
	if dark.Font != appFontFamily {
		t.Fatalf("dark font = %q, want %q", dark.Font, appFontFamily)
	}
	if dark.Success != mygoRana || dark.Danger != mygoAnon {
		t.Fatalf("dark semantic colors = success:%v danger:%v, want rana:%v anon:%v",
			dark.Success, dark.Danger, mygoRana, mygoAnon)
	}
	if light.Background == dark.Background {
		t.Fatal("light and dark backgrounds must differ")
	}
}
