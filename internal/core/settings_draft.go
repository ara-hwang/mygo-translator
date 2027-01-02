package core

type SettingsSection int

const (
	SettingsGeneral SettingsSection = iota
	SettingsTranslation
	SettingsEngine
)

// SettingsDraft isolates edits from the settings currently in use.
type SettingsDraft struct {
	Appearance       Appearance
	AccentColor      AccentColor
	UIScale          UIScale
	Desktop          DesktopSettings
	History          HistorySettings
	HotkeyEnabled    bool
	HotkeyCombo      *HotkeyCombo
	DoubleTapEnabled bool
	Prompt           PromptSettings
	OCREngine        OCREngine
	OCRFallback      bool
	ServerForm       ServerForm
}

// Revert reloads one section without discarding edits in the other sections.
func (d *SettingsDraft) Revert(section SettingsSection, s Settings) {
	switch section {
	case SettingsGeneral:
		d.Appearance, d.AccentColor, d.UIScale, d.Desktop, d.History = s.Appearance, s.AccentColor, s.UIScale, s.Desktop, s.History
		d.HotkeyEnabled = s.Hotkey.Enabled
		d.DoubleTapEnabled = s.Hotkey.DoubleTapEnabled
		d.HotkeyCombo = nil
		if s.Hotkey.Combo != nil {
			combo := *s.Hotkey.Combo
			d.HotkeyCombo = &combo
		}
	case SettingsTranslation:
		d.Prompt, d.OCREngine, d.OCRFallback = s.Prompt, s.OCR.Engine, s.OCR.Fallback
	case SettingsEngine:
		d.ServerForm = NewServerForm(s.Server)
	}
}

// ResetToDefaults loads default settings for only the requested section.
func (d *SettingsDraft) ResetToDefaults(section SettingsSection) {
	d.Revert(section, DefaultSettings())
}

// IsDefault reports whether the draft for section already matches DefaultSettings.
func (d SettingsDraft) IsDefault(section SettingsSection) bool {
	return d.DirtyCount(section, DefaultSettings()) == 0
}

// Apply updates only the settings owned by section, using the latest base.
func (d SettingsDraft) Apply(section SettingsSection, s Settings) (Settings, error) {
	switch section {
	case SettingsGeneral:
		s.Appearance, s.AccentColor, s.Desktop, s.History = d.Appearance, d.AccentColor, d.Desktop, d.History
		s.UIScale = UIScale(ClampUIScale(int(d.UIScale)))
		s.Hotkey.Enabled, s.Hotkey.Combo = d.HotkeyEnabled, sanitizeHotkeyCombo(d.HotkeyCombo)
		s.Hotkey.DoubleTapEnabled = d.DoubleTapEnabled
	case SettingsTranslation:
		s.Prompt, s.OCR.Engine, s.OCR.Fallback = d.Prompt, d.OCREngine, d.OCRFallback
		sanitized := s.Sanitized()
		s.Prompt, s.OCR = sanitized.Prompt, sanitized.OCR
	case SettingsEngine:
		server, err := d.ServerForm.Apply(s.Server)
		if err != nil {
			return s, err
		}
		s.Server = server
	}
	return s, nil
}

// HotkeyChanged compares the draft with the saved binding, not its registration.
func (d SettingsDraft) HotkeyChanged(saved HotkeySettings) bool {
	return d.HotkeyEnabled != saved.Enabled || !sameHotkeyCombo(d.HotkeyCombo, saved.Combo) ||
		d.DoubleTapEnabled != saved.DoubleTapEnabled
}

// DirtyCount counts edited fields in the requested section.
func (d SettingsDraft) DirtyCount(section SettingsSection, s Settings) int {
	var changes []bool
	switch section {
	case SettingsGeneral:
		changes = []bool{
			d.Appearance != s.Appearance,
			d.AccentColor != s.AccentColor,
			d.UIScale != s.UIScale,
			d.Desktop.KeepInTray != s.Desktop.KeepInTray,
			d.Desktop.StartWithWindows != s.Desktop.StartWithWindows,
			d.HotkeyEnabled != s.Hotkey.Enabled,
			!sameHotkeyCombo(d.HotkeyCombo, s.Hotkey.Combo),
			d.DoubleTapEnabled != s.Hotkey.DoubleTapEnabled,
			d.History.Enabled != s.History.Enabled,
			d.History.RetentionDays != s.History.RetentionDays,
		}
	case SettingsTranslation:
		changes = []bool{
			d.Prompt.Language != s.Prompt.Language,
			d.Prompt.PreserveDelimiters != s.Prompt.PreserveDelimiters,
			d.Prompt.Explain != s.Prompt.Explain,
			d.Prompt.UseGlossary != s.Prompt.UseGlossary,
			d.Prompt.Glossary != s.Prompt.Glossary,
			d.Prompt.Style != s.Prompt.Style,
			d.OCREngine != s.OCR.Engine,
			d.OCRFallback != s.OCR.Fallback,
		}
	case SettingsEngine:
		base := NewServerForm(s.Server)
		changes = []bool{
			d.ServerForm.RuntimePath != base.RuntimePath,
			d.ServerForm.Port != base.Port,
			d.ServerForm.CtxSize != base.CtxSize,
			d.ServerForm.Threads != base.Threads,
			d.ServerForm.GPULayers != base.GPULayers,
			d.ServerForm.AutoStart != base.AutoStart,
		}
	}
	count := 0
	for _, changed := range changes {
		if changed {
			count++
		}
	}
	return count
}

func sameHotkeyCombo(a, b *HotkeyCombo) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
