package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"offline-translator/internal/core"
)

func TestApplyMygoThemePreservesModeAndSetsPalette(t *testing.T) {
	tomori := accentOptionFor(core.AccentTomori)
	light := applyMygoTheme(ui.LightTheme(), core.AccentTomori)
	if light.Dark {
		t.Fatal("light theme should stay light")
	}
	if light.Font != appFontFamily {
		t.Fatalf("light font = %q, want %q", light.Font, appFontFamily)
	}
	if light.Accent != tomori.Light.accent {
		t.Fatalf("light accent = %v, want %v", light.Accent, tomori.Light.accent)
	}
	if light.Focus != mygoTomori {
		t.Fatalf("light focus = %v, want %v", light.Focus, mygoTomori)
	}

	dark := applyMygoTheme(ui.DarkTheme(), core.AccentTomori)
	if !dark.Dark {
		t.Fatal("dark theme should stay dark")
	}
	if dark.Font != appFontFamily {
		t.Fatalf("dark font = %q, want %q", dark.Font, appFontFamily)
	}
	if dark.Accent != mygoTomori {
		t.Fatalf("dark accent = %v, want %v", dark.Accent, mygoTomori)
	}
	if dark.Success != mygoRana || dark.Danger != mygoAnon {
		t.Fatalf("dark semantic colors = success:%v danger:%v, want rana:%v anon:%v",
			dark.Success, dark.Danger, mygoRana, mygoAnon)
	}
	if light.Background == dark.Background {
		t.Fatal("light and dark backgrounds must differ")
	}
	for _, theme := range []*ui.Theme{light, dark} {
		for _, color := range []ui.Color{
			theme.Background, theme.Surface, theme.SurfaceHover,
			theme.SurfacePressed, theme.Border, theme.Text, theme.TextMuted,
		} {
			if color.R != color.G || color.G != color.B {
				t.Fatalf("neutral surface/text color must be achromatic, got %+v", color)
			}
		}
	}
}

func TestApplyMygoThemeSupportsMemberAccents(t *testing.T) {
	seenLight := map[ui.Color]core.AccentColor{}
	seenDark := map[ui.Color]core.AccentColor{}
	for _, opt := range accentOptions {
		light := applyMygoTheme(ui.LightTheme(), opt.Value)
		dark := applyMygoTheme(ui.DarkTheme(), opt.Value)
		if prev, dup := seenLight[light.Accent]; dup {
			t.Fatalf("light accent %v shared by %q and %q", light.Accent, prev, opt.Value)
		}
		if prev, dup := seenDark[dark.Accent]; dup {
			t.Fatalf("dark accent %v shared by %q and %q", dark.Accent, prev, opt.Value)
		}
		seenLight[light.Accent] = opt.Value
		seenDark[dark.Accent] = opt.Value
	}

	if len(accentOptions) != 5 {
		t.Fatalf("accentOptions len = %d, want 5 members", len(accentOptions))
	}
	tomoriLight := accentOptionFor(core.AccentTomori).Light.accent
	fallback := applyMygoTheme(ui.LightTheme(), core.AccentColor("unknown"))
	if fallback.Accent != tomoriLight {
		t.Fatalf("unknown accent = %v, want default tomori %v", fallback.Accent, tomoriLight)
	}
}

func TestActiveAccentColorPreviewsDraftInSettingsTab(t *testing.T) {
	a := &App{settings: core.DefaultSettings()}
	a.resetSettingsDraft(core.SettingsGeneral)
	a.SettingsDraft.AccentColor = core.AccentAnon

	a.Tab = tabTranslate
	if got := a.activeAccentColor(); got != core.AccentTomori {
		t.Fatalf("translate tab accent = %q, want saved %q", got, core.AccentTomori)
	}
	a.Tab = tabSettings
	if got := a.activeAccentColor(); got != core.AccentAnon {
		t.Fatalf("settings tab accent = %q, want draft %q", got, core.AccentAnon)
	}
}
