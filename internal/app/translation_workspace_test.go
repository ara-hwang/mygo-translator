package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"mygo-translator/internal/core"
)

func workspaceApp() *App {
	settings := core.DefaultSettings()
	return &App{
		settings:      settings,
		SourceSelName: languageName(settings.SourceLang),
		TargetSelName: languageName(settings.TargetLang),
	}
}

func TestWorkspaceLanguagePickersIncludeHyMT3Languages(t *testing.T) {
	targets := languageNames()
	sources := sourceLanguageNames()
	if len(targets) != 102 || len(sources) != 103 || sources[0] != autoSourceLabel {
		t.Fatalf("want 102 targets and 103 sources including auto, got %d targets and %d sources", len(targets), len(sources))
	}
	for i, lang := range core.Languages {
		if targets[i] != lang.NameKo || sources[i+1] != lang.NameKo || languageCodeByName(lang.NameKo) != lang.Code {
			t.Fatalf("picker mapping does not round-trip %q", lang.Code)
		}
	}
	settings := core.DefaultSettings()
	settings.SourceLang, settings.TargetLang = "kk-Cyrl", "mn-Cyrl"
	if got := settings.Sanitized(); got.SourceLang != settings.SourceLang || got.TargetLang != settings.TargetLang {
		t.Fatalf("settings rejected script-specific language codes: %q → %q", got.SourceLang, got.TargetLang)
	}
}

func writeTestModelFile(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("gguf"), 0o644); err != nil {
		t.Fatalf("write test model %s: %v", name, err)
	}
	return path
}

func TestWorkspaceLanguagePickersFilterByActiveModel(t *testing.T) {
	a := workspaceApp()
	a.settings.AutoSource = true
	dir := t.TempDir()
	hyMT2 := writeTestModelFile(t, dir, "Hy-MT2-1.8B-Q4_K_M.gguf")
	a.settings.Server.ModelPath = &hyMT2
	if got := len(a.targetLanguageNames()); got != core.HyMT2LanguageCount {
		t.Fatalf("Hy-MT2 target count = %d, want %d", got, core.HyMT2LanguageCount)
	}
	if got := len(a.sourceLanguageNames()); got != core.HyMT2LanguageCount+1 {
		t.Fatalf("Hy-MT2 source count = %d, want %d", got, core.HyMT2LanguageCount+1)
	}

	idx := writeTestModelFile(t, dir, "Index-Translate-2B.Q4_K_M.gguf")
	a.settings.Server.ModelPath = &idx
	if got, want := len(a.targetLanguageNames()), len(core.LanguagesForModel(core.ModelKindIndexTranslate)); got != want {
		t.Fatalf("Index-Translate target count = %d, want %d", got, want)
	}

	a.settings.SourceLang, a.settings.TargetLang = "el", "mn-Cyrl"
	a.settings.AutoSource = false
	a.SourceSelName, a.TargetSelName = languageName("el"), languageName("mn-Cyrl")
	a.settings.Server.ModelPath = &hyMT2
	if !a.reconcileLanguagesLocked() {
		t.Fatal("expected unsupported Hy-MT2 languages to clamp")
	}
	if a.settings.SourceLang != "ko" || a.settings.TargetLang != "en" ||
		a.SourceSelName != languageName("ko") || a.TargetSelName != languageName("en") {
		t.Fatalf("clamped state = (%q/%q, %q/%q)", a.settings.SourceLang, a.settings.TargetLang, a.SourceSelName, a.TargetSelName)
	}
}

func TestTargetPickerExcludesManualSourceOnly(t *testing.T) {
	a := workspaceApp()
	a.settings.SourceLang = "ja"
	a.settings.AutoSource = false
	if got := a.targetLanguageNames(); len(got) != len(core.Languages)-1 {
		t.Fatalf("manual target options = %d", len(got))
	} else {
		for _, name := range got {
			if name == languageName("ja") {
				t.Fatal("manual source was offered as a target")
			}
		}
	}
	a.settings.AutoSource = true
	if got := a.targetLanguageNames(); len(got) != len(core.Languages) {
		t.Fatalf("automatic target options = %d", len(got))
	}
}

func TestStoppedEngineIgnoresMissingConfiguredModelPath(t *testing.T) {
	a := workspaceApp()
	dir := t.TempDir()
	missingHyMT2 := filepath.Join(dir, "Hy-MT2-1.8B-Q4_K_M.gguf")
	hyMT3 := writeTestModelFile(t, dir, "Hy-MT3-7B-Q4_K_M.gguf")
	a.settings.Server.ModelPath = &missingHyMT2
	a.ModelFiles = []string{hyMT3}
	a.EngineState = core.EngineState{Kind: core.EngineReady}
	a.runningModel = hyMT3
	a.settings.SourceLang, a.settings.TargetLang = "el", "mn-Cyrl"
	a.SourceSelName, a.TargetSelName = languageName("el"), languageName("mn-Cyrl")

	stopped := core.EngineState{Kind: core.EngineStopped}
	a.engineEventSink(core.EngineEvent{State: &stopped})

	if a.activeModelKind() != core.ModelKindHyMT3 {
		t.Fatalf("activeModelKind = %v, want ModelKindHyMT3", a.activeModelKind())
	}
	if a.settings.SourceLang != "el" || a.settings.TargetLang != "mn-Cyrl" {
		t.Fatalf("languages were overwritten to %q -> %q after engine stop", a.settings.SourceLang, a.settings.TargetLang)
	}
}

func TestOpenHistoryReconcilesLanguagesWithCurrentModel(t *testing.T) {
	a := workspaceApp()
	hyMT2 := writeTestModelFile(t, t.TempDir(), "Hy-MT2-1.8B-Q4_K_M.gguf")
	a.settings.Server.ModelPath = &hyMT2
	entry := core.HistoryEntry{SourceLang: "en", TargetLang: "el", Source: "Hello", Translation: "Γεια"}
	a.openHistoryEntry(entry)
	if a.Tab != tabTranslate || a.SourceText != entry.Source || a.settings.SourceLang != "en" ||
		a.settings.TargetLang != "ko" || a.TargetSelName != languageName("ko") || a.OutputText != "" {
		t.Fatalf("reopened entry: %s → %s, target label=%q, output=%q", a.settings.SourceLang, a.settings.TargetLang, a.TargetSelName, a.OutputText)
	}
	entry.TargetLang, entry.Translation = "ko", "안녕하세요"
	a.openHistoryEntry(entry)
	if a.OutputText != entry.Translation {
		t.Fatalf("supported translation was not restored: %q", a.OutputText)
	}
}

func TestOpenHistoryPreservesSupportedTargetWhenSourceIsUnsupported(t *testing.T) {
	a := workspaceApp()
	model := writeTestModelFile(t, t.TempDir(), "Hy-MT2-1.8B-Q4_K_M.gguf")
	a.settings.Server.ModelPath = &model
	entry := core.HistoryEntry{SourceLang: "el", TargetLang: "ko", Source: "Γεια", Translation: "안녕하세요"}
	a.openHistoryEntry(entry)
	if a.settings.SourceLang != "en" || a.SourceSelName != languageName("en") ||
		a.settings.TargetLang != "ko" || a.TargetSelName != languageName("ko") || a.OutputText != entry.Translation {
		t.Fatalf("reopened entry: %s → %s, labels=%q → %q, output=%q; want en → ko with the saved translation",
			a.settings.SourceLang, a.settings.TargetLang, a.SourceSelName, a.TargetSelName, a.OutputText)
	}
}

func TestRunningEngineKeepsLanguageFilterWhenNewModelDownloaded(t *testing.T) {
	a := workspaceApp()
	a.settings.Server.ModelPath = nil
	a.ModelFiles = []string{"C:/models/Hy-MT3-7B-Q4_K_M.gguf"}
	a.EngineState = core.EngineState{Kind: core.EngineReady}
	a.runningModel = "C:/models/Hy-MT3-7B-Q4_K_M.gguf"
	a.settings.SourceLang, a.settings.TargetLang = "el", "mn-Cyrl"
	a.SourceSelName, a.TargetSelName = languageName("el"), languageName("mn-Cyrl")

	// Adding a higher-scoring auto-pick model (Hy-MT2-1.8B) must not clamp
	// languages while the engine is still running Hy-MT3-7B.
	a.ModelFiles = append(a.ModelFiles, "C:/models/Hy-MT2-1.8B-Q4_K_M.gguf")
	if a.reconcileLanguagesLocked() {
		t.Fatal("downloading a model must not change languages while another model is running")
	}
	if a.activeModelKind() != core.ModelKindHyMT3 {
		t.Fatalf("activeModelKind = %v, want ModelKindHyMT3", a.activeModelKind())
	}
	if a.settings.SourceLang != "el" || a.settings.TargetLang != "mn-Cyrl" {
		t.Fatalf("languages changed to %q -> %q", a.settings.SourceLang, a.settings.TargetLang)
	}
}

func TestWorkspaceShortcutWithTabFocus(t *testing.T) {
	a := workspaceApp()
	tt := ui.NewTester(a.view, 920, 601)
	if err := tt.Click("번역"); err != nil {
		t.Fatal(err)
	}
	// Empty input reaches validation without starting an inference request.
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if a.translateSeq != 1 {
		t.Fatal("Ctrl+Enter did not reach translation while the tab had focus")
	}
	a.Streaming = true
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if a.translateSeq != 1 {
		t.Fatal("Ctrl+Enter restarted an active translation")
	}
}

func TestWorkspacePasteNormalizesWindowsNewlines(t *testing.T) {
	a := workspaceApp()
	tt := ui.NewTester(a.view, 920, 601)
	tt.SetClipboard(strings.Repeat("가", 1998) + "\r\n나")
	if err := tt.Click("붙여넣기"); err != nil {
		t.Fatal(err)
	}
	if strings.ContainsRune(a.SourceText, '\r') || utf8.RuneCountInString(a.SourceText) != 2000 {
		t.Fatal("clipboard CRLF was not normalized before counting the source")
	}
	if ok, reason := core.CanExplain(a.SourceText, "Translation"); !ok {
		t.Fatalf("a 2000-character Windows source lost its explanation: %s", reason)
	}
	tt.SetClipboard(" \r\n ")
	if err := tt.Click("붙여넣기"); err != nil {
		t.Fatal(err)
	}
	if utf8.RuneCountInString(a.SourceText) != 2000 {
		t.Fatal("empty clipboard erased the source")
	}
}

func TestWorkspaceShortcutDoesNotConsumeOtherTabInput(t *testing.T) {
	a := workspaceApp()
	a.Tab = tabHistory
	recorded := false
	tt := ui.NewTester(func(c *ui.Context) {
		a.view(c)
		ui.Box(c).Size(1, 1).Focusable().AutoFocus().HandleInput(func(event ui.InputEvent) bool {
			if event.Kind == ui.InputKeyDown && event.Mods == ui.Ctrl && event.Key == ui.KeyEnter {
				recorded = true
				return true
			}
			return false
		})
	}, 920, 601)
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if !recorded || a.translateSeq != 0 {
		t.Fatal("translation shortcut consumed another tab's keyboard input")
	}
}

func TestExpandedExplanationStaysInsideWorkspace(t *testing.T) {
	for _, size := range [][2]int{{920, 601}, {700, 441}} {
		a := workspaceApp()
		a.SourceText = "원문"
		a.OutputText, a.ExplainFor = "Translation", "Translation"
		a.ExplainExpanded = true
		a.ExplainNotes = []string{strings.Repeat("긴 번역 설명입니다. ", 100), "두 번째 설명"}
		tt := ui.NewTester(a.view, size[0], size[1])
		panel, panelOK := tt.Find("번역 결과 패널")
		notes, notesOK := tt.Find("번역 설명 본문")
		action, actionOK := tt.Find("번역하기")
		if !panelOK || !notesOK || !actionOK {
			t.Fatal("workspace controls missing")
		}
		if notes.Y+notes.H > panel.Y+panel.H+1 || notes.Y+notes.H > action.Y || notes.H <= 16 {
			t.Errorf("%v: notes %+v overflow panel %+v or action %+v", size, notes, panel, action)
		}
		if err := tt.Click("접기"); err != nil {
			t.Fatal(err)
		}
		if _, ok := tt.Find("번역 설명 본문"); ok {
			t.Fatal("collapsed explanation is still shown")
		}
	}
}

func TestModelCatalogSpecsCollapseAndAdaptToWidth(t *testing.T) {
	a := workspaceApp()
	a.Tab = tabModels
	a.ModelSel = autoModelLabel

	tt := ui.NewTester(a.view, 920, 640)
	if _, ok := tt.Find("다운로드"); !ok {
		t.Fatal("expected 다운로드 button in model catalog")
	}
	if _, ok := tt.Find("필요 RAM"); ok {
		t.Fatal("model specs should start collapsed")
	}

	if err := tt.Click("사양 보기"); err != nil {
		t.Fatalf("click expand spec: %v", err)
	}
	if !a.specExpanded(core.Catalog[0].ID) {
		t.Fatal("first catalog model spec did not expand")
	}
	ramWide, ramOK := tt.Find("필요 RAM")
	vramWide, vramOK := tt.Find("GPU VRAM")
	if !ramOK || !vramOK {
		t.Fatal("expanded spec labels missing")
	}
	if vramWide.X <= ramWide.X {
		t.Fatalf("expected horizontal layout at 920px: ram=%+v vram=%+v", ramWide, vramWide)
	}

	if err := tt.Click("사양 접기"); err != nil {
		t.Fatalf("click collapse spec: %v", err)
	}
	if a.specExpanded(core.Catalog[0].ID) {
		t.Fatal("first catalog model spec did not collapse")
	}

	if err := tt.Click("전체 사양 펼치기"); err != nil {
		t.Fatalf("click expand all: %v", err)
	}
	if !a.allSpecsExpanded() {
		t.Fatal("expected all specs expanded")
	}
	if err := tt.Click("전체 사양 접기"); err != nil {
		t.Fatalf("click collapse all: %v", err)
	}
	if a.allSpecsExpanded() || len(a.ExpandedSpecs) != 0 {
		t.Fatal("expected all specs collapsed")
	}

	// Narrow window (700px) stacks spec items vertically (1 column).
	a.toggleSpec(core.Catalog[0].ID)
	narrow := ui.NewTester(a.view, 700, 640)
	ramNarrow, ramNarrowOK := narrow.Find("필요 RAM")
	vramNarrow, vramNarrowOK := narrow.Find("GPU VRAM")
	if !ramNarrowOK || !vramNarrowOK {
		t.Fatal("narrow spec labels missing")
	}
	if vramNarrow.Y <= ramNarrow.Y {
		t.Fatalf("expected vertical layout at 700px: ram=%+v vram=%+v", ramNarrow, vramNarrow)
	}

	// Wide window (1120px) lays out 3 items horizontally on the first row.
	wide := ui.NewTester(a.view, 1120, 640)
	ramW, ok1 := wide.Find("필요 RAM")
	vramW, ok2 := wide.Find("GPU VRAM")
	devW, ok3 := wide.Find("실행 환경")
	if !ok1 || !ok2 || !ok3 {
		t.Fatal("wide spec labels missing")
	}
	if !(ramW.X < vramW.X && vramW.X < devW.X) {
		t.Fatalf("expected 3-column horizontal layout at 1120px: ram=%+v vram=%+v dev=%+v", ramW, vramW, devW)
	}
}

func TestModelCatalogShowsHardwareFitBadges(t *testing.T) {
	const gb = 1024 * 1024 * 1024
	a := workspaceApp()
	a.Tab = tabModels
	a.ModelSel = autoModelLabel
	a.SystemSpecs = core.SystemSpecs{
		TotalRAMBytes: 16 * gb,
		VRAMBytes:     0,
		VRAMDetected:  true,
		FreeDiskBytes: 20 * gb,
	}
	// Expand both a small CPU-friendly model (충분 + CPU 가능) and a 9B Q8_0 model (가능 + 부족).
	a.toggleSpec("hy-mt3-1.8b-q4-k-m")
	a.toggleSpec("index-translate-9b-q8-0")

	tt := ui.NewTester(a.view, 920, 900)
	if _, ok := tt.Find("내 PC: RAM 16 GB · 전용 GPU 없음 · 디스크 여유 20.00 GB"); !ok {
		t.Fatal("expected PC hardware summary in model catalog header")
	}
	if _, ok := tt.Find("충분"); !ok {
		t.Fatal("expected 충분 badge")
	}
	if _, ok := tt.Find("CPU 가능"); !ok {
		t.Fatal("expected CPU 가능 badge")
	}
	if _, ok := tt.Find("부족"); !ok {
		t.Fatal("expected 부족 badge")
	}

	// refreshLocalModels updates FreeDiskBytes from the models directory volume.
	a.paths = core.AppPathsFromRoot(t.TempDir())
	a.SystemSpecs.FreeDiskBytes = 1
	a.refreshLocalModels()
	if got := a.systemSpecsView().FreeDiskBytes; got <= 1 {
		t.Fatalf("refreshLocalModels did not update FreeDiskBytes: got %d", got)
	}
}
