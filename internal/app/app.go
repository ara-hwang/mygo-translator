// Package app wires the mygo window, tray, engine supervision, downloads,
// hotkeys and capture together: the UI shows state and fires events, the
// logic lives in internal/core.
package app

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"mygo-translator/internal/core"
	"mygo-translator/internal/winapi"
)

// CopyTranslation copies the current output without changing its whitespace.
func (a *App) CopyTranslation() {
	if strings.TrimSpace(a.OutputText) == "" {
		a.Mu.Lock()
		a.Notice = "복사할 번역 결과가 없습니다."
		a.Mu.Unlock()
		return
	}
	err := winapi.CopyText(a.OutputText)
	a.Mu.Lock()
	defer a.Mu.Unlock()
	if err != nil {
		a.Notice = fmt.Sprintf("번역 결과를 복사하지 못했습니다: %v", err)
		return
	}
	a.Notice = "번역 결과를 복사했습니다."
}

// UI tab indexes.
const (
	tabTranslate = 0
	tabModels    = 1
	tabSettings  = 2
	tabHistory   = 3
)

// autoSourceLabel is the source select's detect-language entry.
const autoSourceLabel = "자동"

// App is the shared state the UI reads and mutates. Fields written from
// goroutines are guarded by Mu; the view runs on the main thread.
type App struct {
	paths               core.AppPaths
	settings            core.Settings
	history             []core.HistoryEntry
	historyFailed       bool
	HistoryRetentionSel string
	core.SettingsDraft
	settingsSection     core.SettingsSection
	ModelSel            string
	ExpandedSpecs       map[string]bool
	SystemSpecs         core.SystemSpecs
	setupModelID        string
	setupRuntimeVariant core.RuntimeVariantID
	setupDetails        bool
	setupChoosingModel  bool

	Mu         sync.Mutex
	Tab        int
	SourceText string
	// PromptSituation is the background for the current text; it is never saved.
	PromptSituation    string
	situationOpen      bool
	confirmHistoryWipe bool
	OutputText         string
	OutputStats        string
	ExplainNotes       []string
	ExplainFor         string
	Explaining         bool
	ExplainExpanded    bool
	translateSeq       int
	Streaming          bool
	EngineState        core.EngineState
	runningModel       string
	EngineLinesRaw     []string
	guidedSetup        bool
	ModelFiles         []string
	DownloadID         string
	Download           core.DownloadProgress
	RuntimeDownloading bool
	RuntimeProgress    core.RuntimeInstallProgress
	RuntimeError       string
	appUpdate          appUpdateState
	Notice             string
	imageInput         imageInput
	SourceSelName      string
	TargetSelName      string
	AppearanceSel      int
	PromptLanguageSel  string
	OCREngineSel       int
	HotkeyRecording    bool

	winMu      sync.Mutex
	win        *mygo.Window
	invalidate func()

	supervisor       *core.Supervisor
	ocrServer        *core.OCRServer
	hotkeyReq        string
	stopDoubleTap    func()
	cancelMu         sync.Mutex
	translateC       context.CancelFunc
	downloadC        context.CancelFunc
	runtimeDownloadC context.CancelFunc
}

// New creates the application state and loads settings.
func New() *App {
	a := &App{}
	var migrationErr error
	a.paths, migrationErr = core.DetectPaths()
	_ = a.paths.Ensure()
	a.SystemSpecs = core.DetectSystemSpecs(a.paths.ModelsDir())
	a.setupRuntimeVariant = core.RecommendedRuntimeVariant(a.SystemSpecs)
	a.settings, a.Notice = core.LoadOrDefault(a.paths.SettingsFile())
	var historyErr error
	a.history, historyErr = core.LoadHistory(a.historyPath())
	if historyErr != nil {
		a.historyFailed = true
		a.Notice = fmt.Sprintf("히스토리를 읽지 못했습니다: %v", historyErr)
	} else {
		a.pruneHistoryLocked()
	}
	if migrationErr != nil {
		a.Notice = strings.TrimSpace(a.Notice + "\n" + fmt.Sprintf("기존 앱 데이터를 새 폴더로 옮기지 못했습니다: %v", migrationErr))
	}
	// AutoSource keeps the source select on 자동 across restarts; its stored
	// concrete language stays as the detect-failure fallback.
	if a.settings.AutoSource {
		a.SourceSelName = autoSourceLabel
	} else {
		a.SourceSelName = languageName(a.settings.SourceLang)
	}
	a.TargetSelName = languageName(a.settings.TargetLang)
	a.resetSettingsDraft(core.SettingsGeneral)
	a.resetSettingsDraft(core.SettingsTranslation)
	a.resetSettingsDraft(core.SettingsEngine)
	a.ModelSel = deref(a.settings.Server.ModelPath)
	if a.ModelSel == "" {
		a.ModelSel = autoModelLabel
	}
	return a
}

// Invalidate refreshes the window from any goroutine.
func (a *App) Invalidate() {
	a.winMu.Lock()
	invalidate := a.invalidate
	a.winMu.Unlock()
	if invalidate != nil {
		invalidate()
	}
}

// noticeLock is a compile-time assertion the notice lives behind Mu.
func (a *App) noticeLock() { a.Mu.Lock(); a.Mu.Unlock() }

// themeSource maps the stored appearance onto mygo's theme source.
func (a *App) themeSource() mygo.ThemeSource {
	switch a.settings.Appearance {
	case core.AppearanceLight:
		return mygo.ThemeLight
	case core.AppearanceDark:
		return mygo.ThemeDark
	default:
		return mygo.ThemeSystem
	}
}

// languageIndexOf resolves a code into the language table index.
func languageIndexOf(code string) int {
	for i, lang := range core.Languages {
		if lang.Code == code {
			return i
		}
	}
	return 1 // en
}

// languageName maps a settings code onto the select label used in the UI.
func languageName(code string) string {
	return core.Languages[languageIndexOf(code)].NameKo
}

// syncLanguageSelects copies the select names back into the settings. The
// 자동 entry only flips AutoSource: the stored source language stays as the
// detect-failure fallback.
func (a *App) syncLanguageSelects() {
	a.Mu.Lock()
	kind := a.activeModelKindLocked()
	target := languageCodeByName(a.TargetSelName)
	if a.SourceSelName == autoSourceLabel {
		a.settings.AutoSource = true
	} else if source := languageCodeByName(a.SourceSelName); source != "" && core.ModelSupportsLanguage(kind, source) {
		a.settings.AutoSource = false
		a.settings.SourceLang = source
	}
	if target != "" && (a.settings.AutoSource || target != a.settings.SourceLang) && core.ModelSupportsLanguage(kind, target) {
		a.settings.TargetLang = target
	}
	a.reconcileLanguagesLocked()
	a.Mu.Unlock()
	go a.persistSettings()
}

// reconcileLanguagesLocked ensures the stored and displayed languages are
// valid for the active model, returning true if either stored code changed.
func (a *App) reconcileLanguagesLocked() bool {
	kind := a.activeModelKindLocked()
	source, target := a.settings.SourceLang, a.settings.TargetLang
	src, tgt, _ := core.ClampLanguagesForModel(kind, source, target)
	if a.settings.AutoSource && src == target {
		src, tgt = tgt, src
	}
	a.settings.SourceLang = src
	a.settings.TargetLang = tgt
	if a.settings.AutoSource {
		a.SourceSelName = autoSourceLabel
	} else {
		a.SourceSelName = languageName(src)
	}
	a.TargetSelName = languageName(tgt)
	return src != source || tgt != target
}

// languageCodeByName resolves a select label back to a stable code.
func languageCodeByName(name string) string {
	for _, lang := range core.Languages {
		if lang.NameKo == name {
			return lang.Code
		}
	}
	return ""
}

// SaveSettings persists the current settings asynchronously and re-applies
// desktop behavior and hotkeys.
func (a *App) SaveSettings() {
	go a.persistSettings()
	a.applyDesktop()
	a.applyHotkey()
	a.Invalidate()
}

func (a *App) persistSettings() {
	a.Mu.Lock()
	err := a.settings.Save(a.paths.SettingsFile())
	if err != nil {
		a.Notice = fmt.Sprintf("설정을 저장하지 못했습니다: %v", err)
	}
	a.Mu.Unlock()
	if err != nil {
		a.Invalidate()
	}
}

func (a *App) applyDesktop() {
	if a.settings.Desktop.StartWithWindows != mygo.App.OpenAtLogin() {
		_ = mygo.App.SetOpenAtLogin(a.settings.Desktop.StartWithWindows)
	}
}

// applyHotkey (re)registers the configured global shortcut.
func (a *App) applyHotkey() {
	if err := a.registerHotkey(a.settings.Hotkey); err != nil {
		a.Mu.Lock()
		a.Notice = err.Error()
		a.Mu.Unlock()
		a.Invalidate()
	}
}

func (a *App) unregisterHotkeys() {
	if a.stopDoubleTap != nil {
		a.stopDoubleTap()
		a.stopDoubleTap = nil
	}
	if a.hotkeyReq != "" {
		mygo.GlobalShortcut.Unregister(a.hotkeyReq)
		a.hotkeyReq = ""
	}
}

func (a *App) registerHotkey(settings core.HotkeySettings) error {
	a.unregisterHotkeys()
	if !settings.Enabled {
		return nil
	}
	combo := core.DefaultHotkeyCombo()
	if settings.Combo != nil {
		if !settings.Combo.IsValid() {
			return fmt.Errorf("단축키 조합이 유효하지 않습니다. 설정 파일을 확인하세요.")
		}
		combo = *settings.Combo
	}
	accel := comboToAccelerator(combo)
	doubleTap := winapi.SupportsDoubleTap && settings.DoubleTapEnabled
	doubleCombo := settings.DoubleTapCombo()
	if doubleTap && accel == comboToAccelerator(doubleCombo) {
		return fmt.Errorf("한 번 누르기와 두 번 누르기에 같은 단축키를 사용할 수 없습니다(%s).", accel)
	}
	if err := mygo.GlobalShortcut.Register(accel, func() {
		go a.captureSelection()
	}); err != nil {
		return fmt.Errorf("단축키를 등록하지 못했습니다(%s): %v", accel, err)
	}
	a.hotkeyReq = accel
	if doubleTap {
		if err := a.startDoubleTap(doubleCombo); err != nil {
			return fmt.Errorf("두 번 누르기 단축키를 시작하지 못했습니다: %v", err)
		}
	}
	return nil
}

func (a *App) startDoubleTap(combo core.HotkeyCombo) error {
	copies, stop, err := winapi.ObserveDoubleTap(combo)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.stopDoubleTap = func() {
		cancel()
		stop()
	}
	go func() {
		for baseline := range copies {
			if text := winapi.ReadDoubleTapCopy(ctx, baseline); text != "" {
				mygo.RunOnMain(func() {
					if ctx.Err() == nil {
						a.startTranslate(&text)
						if win := a.window(); win != nil {
							win.Show()
							win.Restore()
							win.Focus()
							winapi.EnsureForeground(win.NativeHandle())
						}
					}
				})
			}
		}
	}()
	return nil
}

// comboToAccelerator renders a combo as a mygo accelerator string.
func comboToAccelerator(combo core.HotkeyCombo) string {
	var b strings.Builder
	if combo.Ctrl {
		b.WriteString("Ctrl+")
	}
	if combo.Alt {
		b.WriteString("Alt+")
	}
	if combo.Shift {
		b.WriteString("Shift+")
	}
	if combo.Win {
		b.WriteString("Win+")
	}
	key := core.NormalizeHotkeyKey(combo.Key)
	switch key {
	case "space":
		b.WriteString("Space")
	case "tab":
		b.WriteString("Tab")
	case "enter":
		b.WriteString("Enter")
	default:
		b.WriteString(strings.ToUpper(key))
	}
	return b.String()
}

// SwapLanguages exchanges the source and target languages. With the source
// select on 자동 the direction is resolved from the source text first, since
// auto cannot move to the target side: the resolved pair becomes the newly
// stored manual selection.
func (a *App) SwapLanguages() {
	a.Mu.Lock()
	sourceCode, targetCode := a.settings.SourceLang, a.settings.TargetLang
	if a.settings.AutoSource {
		sourceCode, targetCode, _, _ = core.ResolveDirectionForModel(a.activeModelKindLocked(), a.SourceText, sourceCode, targetCode)
		a.settings.AutoSource = false
	}
	a.settings.SourceLang, a.settings.TargetLang = targetCode, sourceCode
	a.reconcileLanguagesLocked()
	a.Mu.Unlock()
	go a.persistSettings()
	a.Invalidate()
}

// captureSelection copies the selected text of the focused application into
// the source editor, shows the window and starts translating.
func (a *App) captureSelection() {
	text, err := winapi.CaptureSelected()
	if err != nil {
		a.Mu.Lock()
		a.Notice = err.Error()
		a.Mu.Unlock()
		a.Invalidate()
		return
	}
	a.translateCapturedText(text)
}

func (a *App) translateCapturedText(text string) {
	a.startTranslate(&text)
	if win := a.window(); win != nil {
		win.Show()
		win.Focus()
	}
}

func (a *App) window() *mygo.Window {
	a.winMu.Lock()
	defer a.winMu.Unlock()
	return a.win
}

type activatableWindow interface {
	Show()
	Restore()
	Focus()
}

func activateWindow(win activatableWindow) {
	win.Show()
	win.Restore()
	win.Focus()
}

// Run is the app entry: single instance lock, theme, window and tray.
func Run() {
	mygo.App.SetName("mygo-translator")
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	a := New()
	mygo.App.SetVersion(core.Version)
	// Register the embedded font once, before the first frame; a failure
	// keeps the system font instead. See ui.go for the family's use.
	_ = registerAppFont()
	mygo.Theme.SetSource(a.themeSource())
	if a.settings.Desktop.StartWithWindows {
		_ = mygo.App.SetOpenAtLogin(true)
	}
	// The desktop toggles the Run key; settings windows later re-apply it.
	_ = a.settings.Desktop.StartWithWindows

	quitting := false
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { quitting = true })
	mygo.App.OnSecondInstance(func(args []string, cwd string) {
		if win := a.window(); win != nil {
			activateWindow(win)
		}
	})
	mygo.App.OnWindowAllClosed(func() {
		// Keep running with the tray while the user asked to stay resident.
		if !a.settings.Desktop.KeepInTray {
			mygo.App.Quit()
		}
	})

	a.refreshLocalModels()
	a.guidedSetup = a.resolveSetup().Step() != core.SetupStart
	if a.guidedSetup {
		a.Tab = tabModels
	}
	supervisor := core.SpawnSupervisor(a.paths.EngineLog())
	defer supervisor.Shutdown()
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		a.cancelAppUpdate()
		a.CancelRuntimeDownload()
		a.CancelDownload()
		a.unregisterHotkeys()
		a.cancelOCR()
		a.ocrServer.Shutdown()
		supervisor.Shutdown()
	})
	a.supervisor = supervisor
	a.ocrServer = core.NewOCRServer(a.paths.OCRLog(), core.OCRIdleTimeout)
	defer a.ocrServer.Shutdown()
	go a.pumpEvents()

	mygo.App.WhenReady(func() {
		hidden := startedAtLogin(a)
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:     "mygo-translator",
			Page:      mygo.PageOptions{DevTools: mygo.DevToolsDisabled},
			Width:     920,
			MinWidth:  700,
			Height:    640,
			MinHeight: 480,
			StateKey:  "main",
			Content:   ui.View(a.view),
			Hidden:    hidden,
		})
		a.winMu.Lock()
		a.win = win
		a.invalidate = win.Invalidate
		a.winMu.Unlock()
		_ = win.SetIcon(windowIconPNG)
		win.OnClose(func(e *mygo.CloseEvent) {
			if !quitting && a.settings.Desktop.KeepInTray {
				e.PreventDefault()
				win.Hide()
			}
		})
		tray, err := mygo.NewTray(mygo.TrayOptions{
			Icon:    trayIconPNG,
			ToolTip: "mygo-translator",
			Menu: mygo.NewMenu([]*mygo.MenuItem{
				{Label: "열기", Click: func(*mygo.MenuItem, *mygo.Window) {
					activateWindow(win)
				}},
				mygo.Separator(),
				{Role: mygo.RoleQuit},
			}),
		})
		if err != nil {
			// Without a tray the desktop app behaves like a normal one.
			mygo.App.OnWindowAllClosed(func() {})
		} else {
			tray.OnClick(func() { activateWindow(win) })
		}
		a.applyHotkey()
		if a.settings.Server.AutoStart && !a.needsSetup() {
			a.StartEngine()
		}
	})

	if err := mygo.App.Run(); err != nil {
		fmt.Println(err)
	}
}

// startedAtLogin hides the first window when a login launch asked for it.
func startedAtLogin(a *App) bool {
	if !mygo.App.WasOpenedAtLogin() {
		return false
	}
	return true
}

// textSize is the shared editor text size.
func (a *App) textSize() int {
	a.Mu.Lock()
	defer a.Mu.Unlock()
	return int(a.settings.TextSize)
}

// uiScale is the whole-window UI scale percentage; unset settings keep the
// native scale.
func (a *App) uiScale() core.UIScale {
	a.Mu.Lock()
	defer a.Mu.Unlock()
	if a.settings.UIScale == 0 {
		return core.UIScale(core.UIScaleDefault)
	}
	return core.UIScale(core.ClampUIScale(int(a.settings.UIScale)))
}

// zoomText applies one text zoom step.
func (a *App) zoomText(zoom core.TextZoom) {
	a.Mu.Lock()
	a.settings.TextSize = core.FlexInt(core.ZoomTextSize(int(a.settings.TextSize), zoom))
	a.Mu.Unlock()
	a.SaveSettings()
}
