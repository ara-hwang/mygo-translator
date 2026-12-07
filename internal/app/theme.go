package app

import (
	"github.com/egoist/mygo/ui"
	"offline-translator/internal/core"
)

// Official BanG Dream! It's MyGO!!!!! palette:
// Band blue plus member signature colors used across the theme tokens.
var (
	mygoBandBlue = ui.Hex("#3388BB")
	mygoTomori   = ui.Hex("#77BBDD")
	mygoAnon     = ui.Hex("#FF8899")
	mygoRana     = ui.Hex("#77DD77")
	mygoSoyo     = ui.Hex("#FFDD88")
	mygoTaki     = ui.Hex("#7777AA")
)

type accentTokens struct {
	accent         ui.Color
	hover          ui.Color
	pressed        ui.Color
	text           ui.Color
	inactiveAccent ui.Color
	focus          ui.Color
	selection      ui.Color
	scrollbar      ui.Color
}

type accentOption struct {
	Value  core.AccentColor
	Label  string
	Swatch ui.Color
	Light  accentTokens
	Dark   accentTokens
}

var accentOptions = []accentOption{
	{
		Value:  core.AccentMygo,
		Label:  "MyGO (기본)",
		Swatch: mygoBandBlue,
		Light: accentTokens{
			accent:         mygoBandBlue,
			hover:          ui.Hex("#2A76A6"),
			pressed:        ui.Hex("#22648E"),
			text:           ui.Hex("#FFFFFF"),
			inactiveAccent: mygoTomori,
			focus:          mygoTomori,
			selection:      mygoBandBlue.Alpha(0.20),
			scrollbar:      mygoTomori.Alpha(0.55),
		},
		Dark: accentTokens{
			accent:         ui.Hex("#55A4D4"),
			hover:          mygoTomori,
			pressed:        mygoBandBlue,
			text:           ui.Hex("#0D151D"),
			inactiveAccent: mygoTaki,
			focus:          mygoTomori,
			selection:      mygoBandBlue.Alpha(0.32),
			scrollbar:      mygoTomori.Alpha(0.45),
		},
	},
	{
		Value:  core.AccentTomori,
		Label:  "토모리",
		Swatch: mygoTomori,
		Light: accentTokens{
			accent:         ui.Hex("#3D8DB8"),
			hover:          ui.Hex("#317BA3"),
			pressed:        ui.Hex("#28698C"),
			text:           ui.Hex("#FFFFFF"),
			inactiveAccent: mygoTomori,
			focus:          mygoTomori,
			selection:      mygoTomori.Alpha(0.28),
			scrollbar:      mygoTomori.Alpha(0.60),
		},
		Dark: accentTokens{
			accent:         mygoTomori,
			hover:          ui.Hex("#92CBE6"),
			pressed:        ui.Hex("#5AA5CC"),
			text:           ui.Hex("#0D151D"),
			inactiveAccent: ui.Hex("#5588AA"),
			focus:          mygoTomori,
			selection:      mygoTomori.Alpha(0.30),
			scrollbar:      mygoTomori.Alpha(0.50),
		},
	},
	{
		Value:  core.AccentAnon,
		Label:  "아논",
		Swatch: mygoAnon,
		Light: accentTokens{
			accent:         ui.Hex("#D95570"),
			hover:          ui.Hex("#C4445F"),
			pressed:        ui.Hex("#AD3650"),
			text:           ui.Hex("#FFFFFF"),
			inactiveAccent: ui.Hex("#F29AA8"),
			focus:          mygoAnon,
			selection:      mygoAnon.Alpha(0.24),
			scrollbar:      mygoAnon.Alpha(0.55),
		},
		Dark: accentTokens{
			accent:         mygoAnon,
			hover:          ui.Hex("#FFA0AE"),
			pressed:        ui.Hex("#E86D80"),
			text:           ui.Hex("#1E0D12"),
			inactiveAccent: ui.Hex("#AA5566"),
			focus:          mygoAnon,
			selection:      mygoAnon.Alpha(0.28),
			scrollbar:      mygoAnon.Alpha(0.48),
		},
	},
	{
		Value:  core.AccentRana,
		Label:  "라나",
		Swatch: mygoRana,
		Light: accentTokens{
			accent:         ui.Hex("#359446"),
			hover:          ui.Hex("#2B7E3A"),
			pressed:        ui.Hex("#22692F"),
			text:           ui.Hex("#FFFFFF"),
			inactiveAccent: mygoRana,
			focus:          mygoRana,
			selection:      mygoRana.Alpha(0.24),
			scrollbar:      ui.Hex("#5BC264").Alpha(0.55),
		},
		Dark: accentTokens{
			accent:         mygoRana,
			hover:          ui.Hex("#92E892"),
			pressed:        ui.Hex("#5CC45C"),
			text:           ui.Hex("#0C1C0E"),
			inactiveAccent: ui.Hex("#4B8E52"),
			focus:          mygoRana,
			selection:      mygoRana.Alpha(0.26),
			scrollbar:      mygoRana.Alpha(0.48),
		},
	},
	{
		Value:  core.AccentSoyo,
		Label:  "소요",
		Swatch: mygoSoyo,
		Light: accentTokens{
			accent:         ui.Hex("#B58116"),
			hover:          ui.Hex("#9C6E10"),
			pressed:        ui.Hex("#845B0B"),
			text:           ui.Hex("#FFFFFF"),
			inactiveAccent: ui.Hex("#D9B45A"),
			focus:          ui.Hex("#E5B94C"),
			selection:      mygoSoyo.Alpha(0.36),
			scrollbar:      ui.Hex("#D9AE42").Alpha(0.58),
		},
		Dark: accentTokens{
			accent:         mygoSoyo,
			hover:          ui.Hex("#FFE7A8"),
			pressed:        ui.Hex("#E8C162"),
			text:           ui.Hex("#1D1607"),
			inactiveAccent: ui.Hex("#A38842"),
			focus:          mygoSoyo,
			selection:      mygoSoyo.Alpha(0.26),
			scrollbar:      mygoSoyo.Alpha(0.48),
		},
	},
	{
		Value:  core.AccentTaki,
		Label:  "타키",
		Swatch: mygoTaki,
		Light: accentTokens{
			accent:         ui.Hex("#5E5E96"),
			hover:          ui.Hex("#4E4E82"),
			pressed:        ui.Hex("#40406E"),
			text:           ui.Hex("#FFFFFF"),
			inactiveAccent: ui.Hex("#9595C2"),
			focus:          mygoTaki,
			selection:      mygoTaki.Alpha(0.22),
			scrollbar:      mygoTaki.Alpha(0.55),
		},
		Dark: accentTokens{
			accent:         ui.Hex("#9A9AD4"),
			hover:          ui.Hex("#B2B2E2"),
			pressed:        mygoTaki,
			text:           ui.Hex("#10101F"),
			inactiveAccent: ui.Hex("#666694"),
			focus:          ui.Hex("#9A9AD4"),
			selection:      mygoTaki.Alpha(0.32),
			scrollbar:      ui.Hex("#9A9AD4").Alpha(0.48),
		},
	},
}

func accentOptionFor(accent core.AccentColor) accentOption {
	for _, opt := range accentOptions {
		if opt.Value == accent {
			return opt
		}
	}
	return accentOptions[0]
}

// applyMygoTheme returns a copy of base styled with the MyGO!!!!! palette,
// selected member accent color, and the embedded Pretendard Variable font
// while preserving base.Dark.
func applyMygoTheme(base *ui.Theme, accent core.AccentColor) *ui.Theme {
	t := *base
	t.Font = appFontFamily
	opt := accentOptionFor(accent)
	if t.Dark {
		t.Background = ui.Hex("#121922")
		t.Surface = ui.Hex("#1A2431")
		t.SurfaceHover = ui.Hex("#223042")
		t.SurfacePressed = ui.Hex("#2B3C52")
		t.Border = ui.Hex("#2D3F54")
		t.Text = ui.Hex("#E8F1F8")
		t.TextMuted = ui.Hex("#8FA7BD")
		t.Accent = opt.Dark.accent
		t.AccentHover = opt.Dark.hover
		t.AccentPressed = opt.Dark.pressed
		t.AccentText = opt.Dark.text
		t.InactiveAccent = opt.Dark.inactiveAccent
		t.Focus = opt.Dark.focus
		t.Selection = opt.Dark.selection
		t.Success = mygoRana
		t.Warning = ui.Hex("#F0C869")
		t.Danger = mygoAnon
		t.Scrollbar = opt.Dark.scrollbar
	} else {
		t.Background = ui.Hex("#F4F8FB")
		t.Surface = ui.Hex("#EAF2F8")
		t.SurfaceHover = ui.Hex("#DCEAF4")
		t.SurfacePressed = ui.Hex("#CEE1F0")
		t.Border = ui.Hex("#C9DCE9")
		t.Text = ui.Hex("#1A2B3C")
		t.TextMuted = ui.Hex("#526A80")
		t.Accent = opt.Light.accent
		t.AccentHover = opt.Light.hover
		t.AccentPressed = opt.Light.pressed
		t.AccentText = opt.Light.text
		t.InactiveAccent = opt.Light.inactiveAccent
		t.Focus = opt.Light.focus
		t.Selection = opt.Light.selection
		t.Success = ui.Hex("#2E8B57")
		t.Warning = ui.Hex("#B57C14")
		t.Danger = ui.Hex("#D64560")
		t.Scrollbar = opt.Light.scrollbar
	}
	return &t
}

func (a *App) activeAccentColor() core.AccentColor {
	a.Mu.Lock()
	defer a.Mu.Unlock()
	if a.Tab == tabSettings && a.SettingsDraft.AccentColor != "" {
		return a.SettingsDraft.AccentColor
	}
	return a.settings.AccentColor
}

// applyAppTheme applies the MyGO!!!!! color palette and embedded font to the frame.
func (a *App) applyAppTheme(c *ui.Context) {
	c.SetTheme(applyMygoTheme(c.Theme(), a.activeAccentColor()))
}
