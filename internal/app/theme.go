package app

import "github.com/egoist/mygo/ui"

// Official BanG Dream! It's MyGO!!!!! palette:
// Band blue plus the five member signature colors.
var (
	mygoBandBlue = ui.Hex("#3388BB")
	mygoTomori   = ui.Hex("#77BBDD")
	mygoAnon     = ui.Hex("#FF8899")
	mygoRana     = ui.Hex("#77DD77")
	mygoSoyo     = ui.Hex("#FFDD88")
	mygoTaki     = ui.Hex("#7777AA")

	mygoMemberColors = []ui.Color{
		mygoTomori,
		mygoAnon,
		mygoRana,
		mygoSoyo,
		mygoTaki,
	}
)

// applyMygoTheme returns a copy of base styled with the MyGO!!!!! palette
// and the embedded Pretendard Variable font while preserving base.Dark.
func applyMygoTheme(base *ui.Theme) *ui.Theme {
	t := *base
	t.Font = appFontFamily
	if t.Dark {
		t.Background = ui.Hex("#121922")
		t.Surface = ui.Hex("#1A2431")
		t.SurfaceHover = ui.Hex("#223042")
		t.SurfacePressed = ui.Hex("#2B3C52")
		t.Border = ui.Hex("#2D3F54")
		t.Text = ui.Hex("#E8F1F8")
		t.TextMuted = ui.Hex("#8FA7BD")
		t.Accent = ui.Hex("#55A4D4")
		t.AccentHover = mygoTomori
		t.AccentPressed = mygoBandBlue
		t.AccentText = ui.Hex("#0D151D")
		t.InactiveAccent = mygoTaki
		t.Focus = mygoTomori
		t.Selection = mygoBandBlue.Alpha(0.32)
		t.Success = mygoRana
		t.Warning = ui.Hex("#F0C869")
		t.Danger = mygoAnon
		t.Scrollbar = mygoTomori.Alpha(0.45)
	} else {
		t.Background = ui.Hex("#F4F8FB")
		t.Surface = ui.Hex("#EAF2F8")
		t.SurfaceHover = ui.Hex("#DCEAF4")
		t.SurfacePressed = ui.Hex("#CEE1F0")
		t.Border = ui.Hex("#C9DCE9")
		t.Text = ui.Hex("#1A2B3C")
		t.TextMuted = ui.Hex("#526A80")
		t.Accent = mygoBandBlue
		t.AccentHover = ui.Hex("#2A76A6")
		t.AccentPressed = ui.Hex("#22648E")
		t.AccentText = ui.Hex("#FFFFFF")
		t.InactiveAccent = mygoTomori
		t.Focus = mygoTomori
		t.Selection = mygoBandBlue.Alpha(0.20)
		t.Success = ui.Hex("#2E8B57")
		t.Warning = ui.Hex("#B57C14")
		t.Danger = ui.Hex("#D64560")
		t.Scrollbar = mygoTomori.Alpha(0.55)
	}
	return &t
}

// applyAppTheme applies the MyGO!!!!! color palette and embedded font to the frame.
func applyAppTheme(c *ui.Context) {
	c.SetTheme(applyMygoTheme(c.Theme()))
}

// mygoRibbon draws a 3px horizontal accent bar in the five MyGO!!!!! member colors
// (Tomori, Anon, Rāna, Soyo, Taki) along the top edge of the window.
func mygoRibbon(c *ui.Context) {
	ui.Row(c.Key("mygo-ribbon")).FillWidth().Height(3).Children(func() {
		for _, col := range mygoMemberColors {
			ui.Box(c).Grow(1).Height(3).Background(col)
		}
	})
}
