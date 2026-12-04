package app

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"offline-translator/internal/core"
	"offline-translator/internal/winapi"
)

var settingsSections = [...]struct {
	nav, title, subtitle string
}{
	{"일반", "일반", "화면, 시작 동작, 단축키와 기록을 설정하세요."},
	{"번역 · 용어집", "번역 · 용어집", "번역 지시문과 용어집을 설정하세요."},
	{"고급 · 엔진", "고급 · 엔진", "로컬 번역 엔진의 실행 옵션을 설정하세요."},
}

var (
	appearanceLabels       = []string{"시스템", "라이트", "다크"}
	appearanceValues       = []core.Appearance{core.AppearanceSystem, core.AppearanceLight, core.AppearanceDark}
	promptLanguageLabels   = []string{"자동", "영어", "중국어"}
	promptLanguageValues   = []core.PromptLanguage{core.PromptAuto, core.PromptEnglish, core.PromptChinese}
	historyRetentionLabels = []string{"최근 7일", "최근 30일", "무제한"}
	historyRetentionValues = []int{7, 30, 0}
)

func (a *App) resetSettingsDraft(section core.SettingsSection) {
	a.SettingsDraft.Revert(section, a.settings)
	switch section {
	case core.SettingsGeneral:
		a.AppearanceSel = max(0, slices.Index(appearanceValues, a.SettingsDraft.Appearance))
		a.HistoryRetentionSel = historyRetentionName(a.SettingsDraft.History.RetentionDays)
	case core.SettingsTranslation:
		i := max(0, slices.Index(promptLanguageValues, a.SettingsDraft.Prompt.Language))
		a.PromptLanguageSel = promptLanguageLabels[i]
	}
}

func (a *App) engineSettingsLocked() bool {
	return a.EngineState.IsReady() || a.EngineState.IsBusy() || a.Streaming
}

func (a *App) saveSettingsSection(section core.SettingsSection) {
	a.Mu.Lock()
	saved, err := a.commitSettingsSection(section, a.registerHotkey)
	if err != nil {
		a.Notice = err.Error()
	}
	a.Mu.Unlock()
	if saved && section == core.SettingsGeneral {
		mygo.Theme.SetSource(a.themeSource())
		a.applyDesktop()
	}
	a.Invalidate()
}

// Caller holds Mu through validation and persistence.
func (a *App) commitSettingsSection(section core.SettingsSection, registerHotkey func(core.HotkeySettings) error) (bool, error) {
	if section == core.SettingsEngine && a.engineSettingsLocked() {
		return false, fmt.Errorf("엔진을 중지한 뒤 설정을 저장하세요.")
	}
	next, err := a.SettingsDraft.Apply(section, a.settings)
	if err != nil {
		return false, err
	}
	hotkeyChanged := section == core.SettingsGeneral && a.SettingsDraft.HotkeyChanged(a.settings.Hotkey)
	var hotkeyErr error
	if hotkeyChanged {
		if hotkeyErr = registerHotkey(next.Hotkey); hotkeyErr != nil {
			_ = registerHotkey(a.settings.Hotkey)
			next.Hotkey = a.settings.Hotkey
		}
	}
	if err := next.Save(a.paths.SettingsFile()); err != nil {
		if hotkeyChanged && hotkeyErr == nil {
			_ = registerHotkey(a.settings.Hotkey)
		}
		return false, errors.Join(hotkeyErr, fmt.Errorf("설정을 저장하지 못했습니다: %v", err))
	}
	switch section {
	case core.SettingsGeneral:
		a.settings.Appearance, a.settings.Desktop = next.Appearance, next.Desktop
		a.settings.History, a.settings.Hotkey = next.History, next.Hotkey
		if !a.historyFailed {
			a.pruneHistoryLocked()
		}
	case core.SettingsTranslation:
		a.settings.Prompt = next.Prompt
	case core.SettingsEngine:
		a.settings.Server = next.Server
		a.Notice = "엔진 설정을 저장했습니다. 다음 엔진 시작부터 적용됩니다."
	}
	if hotkeyErr == nil {
		a.resetSettingsDraft(section)
	}
	return true, hotkeyErr
}

func hotkeyAccelerator(combo *core.HotkeyCombo) string {
	if combo != nil && combo.IsValid() {
		return comboToAccelerator(*combo)
	}
	return comboToAccelerator(core.DefaultHotkeyCombo())
}

func (a *App) settingsView(c *ui.Context) {
	theme := c.Theme()
	pane, side := ui.Hex("#f6f8fc"), ui.Hex("#f2f5fa")
	if theme.Dark {
		pane, side = theme.Surface, theme.Background
	}
	ui.Row(c).Fill().AlignItems(ui.Stretch).BorderWidth(1, 0, 0, 0).BorderColor(theme.Border).Children(func() {
		a.settingsSidebar(c, side)
		ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Background(pane).Children(func() {
			section := a.settingsSection
			info := settingsSections[section]
			ui.Scroll(c.Key(info.nav)).Grow(1).MinHeight(0).Padding(22, 24).Gap(12).Children(func() {
				ui.Column(c).Gap(4).Children(func() {
					ui.Text(c, info.title).FontSize(19).Bold()
					ui.Text(c, info.subtitle).FontSize(12).TextColor(theme.TextMuted)
				})
				switch section {
				case core.SettingsGeneral:
					a.generalSettingsView(c)
				case core.SettingsTranslation:
					a.translationSettingsView(c)
				case core.SettingsEngine:
					a.engineSettingsView(c)
				}
			})
			a.settingsFooter(c, section, info.title)
		})
	})
}

func (a *App) settingsSidebar(c *ui.Context, background ui.Color) {
	theme := c.Theme()
	ui.Column(c).Width(164).Shrink(0).Padding(18, 10).Gap(8).
		Background(background).BorderWidth(0, 1, 0, 0).BorderColor(theme.Border).Children(func() {
		ui.Text(c, "설정").Padding(0, 8, 6).FontSize(17).Bold()
		for i, info := range settingsSections {
			section := core.SettingsSection(i)
			if section == core.SettingsEngine {
				ui.Divider(c)
			}
			selected := section == a.settingsSection
			button := ui.ButtonBase(c.Key(info.nav)).Label(info.nav).Selected(selected).
				FillWidth().Height(36).PaddingX(9).Radius(5)
			if selected {
				button.Background(theme.Accent.Alpha(0.12)).BorderWidth(0, 0, 0, 2).BorderColor(theme.Accent)
			} else if button.Hovered() {
				button.Background(theme.SurfaceHover)
			}
			button.Children(func() {
				ui.Row(c).FillWidth().Gap(4).AlignItems(ui.Center).Children(func() {
					name := ui.Text(c, info.nav).FontSize(13).Grow(1)
					if selected {
						name.Bold().TextColor(theme.Accent)
					}
					if section == core.SettingsEngine {
						ui.Text(c, "고급").FontSize(10).TextColor(theme.TextMuted).
							Padding(2, 5).Background(theme.Surface).Radius(4)
					}
				})
			})
			if button.Clicked() && !selected {
				if a.HotkeyRecording {
					a.cancelHotkeyRecording()
				}
				a.settingsSection = section
			}
		}
		ui.Text(c, "자주 쓰는 설정은 간단하게,\n엔진 세부 항목은\n따로 관리해요.").
			Padding(12, 8, 0).FontSize(11).TextColor(theme.TextMuted)
	})
}

func (a *App) settingsFooter(c *ui.Context, section core.SettingsSection, title string) {
	a.Mu.Lock()
	dirty := a.SettingsDraft.DirtyCount(section, a.settings)
	engineLocked := a.engineSettingsLocked()
	a.Mu.Unlock()
	theme := c.Theme()
	ui.Row(c).Padding(12, 24).Gap(8).AlignItems(ui.Center).
		Background(theme.Background).BorderWidth(1, 0, 0, 0).BorderColor(theme.Border).Children(func() {
		color := theme.TextMuted
		if dirty != 0 {
			color = theme.Accent
		}
		ui.Text(c, "●").FontSize(9).TextColor(color)
		ui.Text(c, fmt.Sprintf("저장하지 않은 변경 사항 %d개", dirty)).FontSize(12).TextColor(theme.TextMuted)
		ui.Box(c).Grow(1)
		if ui.Button(c, "변경 취소").Disabled(dirty == 0).Clicked() {
			if a.HotkeyRecording {
				a.cancelHotkeyRecording()
			}
			a.Mu.Lock()
			a.resetSettingsDraft(section)
			a.Mu.Unlock()
			a.Invalidate()
		}
		if ui.PrimaryButton(c, title+" 설정 저장").
			Disabled(dirty == 0 || section == core.SettingsEngine && engineLocked).Clicked() {
			if a.HotkeyRecording {
				a.cancelHotkeyRecording()
			}
			a.saveSettingsSection(section)
		}
	})
}

func settingsCard(c *ui.Context, children func()) {
	theme := c.Theme()
	ui.Column(c).FillWidth().Radius(8).Border(1, theme.Border).Background(theme.Background).Children(children)
}

func settingsRow(c *ui.Context, label, description string, muted bool, control func()) {
	theme := c.Theme()
	ui.Row(c.Key(label)).Padding(10, 14).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
			title := ui.Text(c, label).FontSize(13).Bold()
			if muted {
				title.TextColor(theme.TextMuted)
			}
			if description != "" {
				ui.Text(c, description).FontSize(11).TextColor(theme.TextMuted)
			}
		})
		control()
	})
}

func settingsSwitch(c *ui.Context, label, description string, value *bool) {
	settingsRow(c, label, description, false, func() {
		ui.Switch(c, value).Label(label).Shrink(0)
	})
}

func settingsDivider(c *ui.Context) {
	ui.Box(c).PaddingX(14).Children(func() {
		ui.Divider(c)
	})
}

func (a *App) generalSettingsView(c *ui.Context) {
	d := &a.SettingsDraft
	settingsCard(c, func() {
		settingsRow(c, "테마", "앱의 화면 모드를 선택하세요.", false, func() {
			ui.Segmented(c, &a.AppearanceSel, appearanceLabels...).Label("테마").Shrink(0)
			d.Appearance = appearanceValues[a.AppearanceSel]
		})
		settingsDivider(c)
		settingsSwitch(c, "창을 닫아도 트레이에 유지", "창을 닫은 뒤에도 단축키로 바로 번역할 수 있어요.", &d.Desktop.KeepInTray)
		settingsDivider(c)
		settingsSwitch(c, "Windows 시작 시 자동 실행", "", &d.Desktop.StartWithWindows)
	})
	settingsCard(c, func() {
		settingsRow(c, "선택한 텍스트 번역", "다른 앱에서 텍스트를 선택하고 단축키를 누르세요.", false, func() {
			a.hotkeySettingsControl(c)
		})
		if winapi.SupportsDoubleTap {
			settingsDivider(c)
			const label = "복사 단축키 두 번 누르기"
			combo := comboToAccelerator(a.settings.Hotkey.DoubleTapCombo())
			settingsRow(c, label, combo+"에서 보조 키를 누른 채 마지막 키를 빠르게 두 번 누르세요.", !d.HotkeyEnabled, func() {
				ui.Switch(c, &d.DoubleTapEnabled).Label(label).Shrink(0).Disabled(!d.HotkeyEnabled)
			})
		}
	})
	settingsCard(c, func() {
		settingsSwitch(c, "번역 히스토리 저장", "기본은 꺼짐 · 켜면 완료된 번역을 이 컴퓨터에만 저장해요.", &d.History.Enabled)
		settingsDivider(c)
		description := "기간이 지난 기록은 삭제됩니다. 저장을 꺼도 기존 기록은 유지됩니다."
		if !d.History.Enabled {
			description = "저장을 켜면 선택할 수 있어요."
		}
		settingsRow(c, "보관 기간", description, !d.History.Enabled, func() {
			ui.Select(c, &a.HistoryRetentionSel, historyRetentionLabels).Label("보관 기간").Width(120).Disabled(!d.History.Enabled)
			d.History.RetentionDays = historyRetentionValues[max(0, slices.Index(historyRetentionLabels, a.HistoryRetentionSel))]
		})
	})
}

func (a *App) hotkeySettingsControl(c *ui.Context) {
	d := &a.SettingsDraft
	theme := c.Theme()
	ui.Row(c).Shrink(0).Gap(9).AlignItems(ui.Center).Children(func() {
		if !a.HotkeyRecording {
			ui.Row(c.Key("chips")).Gap(3).Children(func() {
				for _, key := range strings.Split(hotkeyAccelerator(d.HotkeyCombo), "+") {
					ui.Text(c, key).FontSize(11).Padding(2, 5).Radius(4).Border(1, theme.Border).Background(theme.Surface)
				}
			})
		}
		label := "변경"
		if a.HotkeyRecording {
			label = "단축키를 눌러 주세요 · Esc 취소"
		}
		button := ui.Button(c.Key("record"), label).Disabled(!d.HotkeyEnabled).HandleInput(a.recordHotkeyInput)
		if a.HotkeyRecording {
			button.Focus()
		}
		if button.Clicked() {
			if a.HotkeyRecording {
				a.cancelHotkeyRecording()
			} else {
				a.startHotkeyRecording()
			}
		}
		ui.Switch(c.Key("enabled"), &d.HotkeyEnabled).Label("선택한 텍스트 번역")
		if !d.HotkeyEnabled && a.HotkeyRecording {
			a.cancelHotkeyRecording()
		}
	})
}

func (a *App) translationSettingsView(c *ui.Context) {
	prompt := &a.SettingsDraft.Prompt
	settingsCard(c, func() {
		settingsRow(c, "지시문 언어", "자동으로 두면 대상 언어에 맞는 지시문을 사용합니다.", false, func() {
			ui.Select(c, &a.PromptLanguageSel, promptLanguageLabels).Label("지시문 언어").Width(120)
			prompt.Language = promptLanguageValues[max(0, slices.Index(promptLanguageLabels, a.PromptLanguageSel))]
		})
		settingsDivider(c)
		settingsSwitch(c, "구분자 원형 보존", "코드에 사용된 구분자 등을 원형 그대로 유지하도록 지시합니다.", &prompt.PreserveDelimiters)
		settingsDivider(c)
		settingsSwitch(c, "번역 후 설명 추가", "주요 표현의 번역 이유를 생성합니다. 시간이 더 걸릴 수 있어요.", &prompt.Explain)
	})
	settingsCard(c, func() {
		settingsSwitch(c, "용어집 사용", "지정한 용어를 번역에 반영합니다.", &prompt.UseGlossary)
		if prompt.UseGlossary {
			settingsDivider(c)
			settingsRow(c, "용어집", "한 줄에 원문 => 번역 하나씩 입력하세요.", false, func() {
				ui.TextArea(c, &prompt.Glossary).Label("용어집").Width(250).Height(92)
			})
			settingsDivider(c)
			settingsRow(c, "스타일 지시문 (선택)", "번역에 사용할 말투나 문체를 입력하세요.", false, func() {
				ui.TextArea(c, &prompt.Style).Label("스타일 지시문").Width(250).Height(62)
			})
		}
	})
}

func (a *App) engineSettingsView(c *ui.Context) {
	form := &a.ServerForm
	ui.Text(c, "엔진을 중지한 상태에서 저장할 수 있습니다. 다음 엔진 시작부터 적용됩니다.").
		FontSize(12).TextColor(c.Theme().TextMuted)
	settingsCard(c, func() {
		settingsRow(c, "런타임 경로", "llama-server 실행 파일의 절대 경로 · 비우면 자동 탐색", false, func() {
			ui.TextInput(c, &form.RuntimePath).Label("런타임 경로").Width(240)
		})
		settingsDivider(c)
		settingsSwitch(c, "엔진 자동 시작", "앱을 실행할 때 로컬 번역 엔진을 함께 시작합니다.", &form.AutoStart)
	})
	settingsCard(c, func() {
		for i, field := range []struct {
			label, description string
			value              *string
		}{
			{"포트", "로컬 서버에 연결할 포트 · 1024~65535", &form.Port},
			{"컨텍스트 크기", "한 번에 처리할 토큰 창 크기 · 512~32768", &form.CtxSize},
			{"스레드", "엔진이 사용할 CPU 스레드 수 · 1~64", &form.Threads},
			{"GPU 레이어", "-1 자동 / 0 CPU / 최대 256", &form.GPULayers},
		} {
			if i != 0 {
				settingsDivider(c)
			}
			settingsRow(c, field.label, field.description, false, func() {
				ui.TextInput(c, field.value).Label(field.label).Width(120)
			})
		}
	})
}
