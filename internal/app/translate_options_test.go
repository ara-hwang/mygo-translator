package app

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"mygo-translator/internal/core"
)

func choose(t *testing.T, tt *ui.Tester, control, option string) {
	t.Helper()
	if err := tt.Click(control); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click(option); err != nil {
		t.Fatal(err)
	}
}

func waitForSavedStyle(t *testing.T, a *App, want string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		a.Mu.Lock()
		saved, _ := core.LoadOrDefault(a.paths.SettingsFile())
		a.Mu.Unlock()
		if saved.Prompt.Style == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("style was not saved")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestStyleSelectAppliesAndSavesImmediately(t *testing.T) {
	a := workspaceApp()
	a.paths = core.AppPathsFromRoot(t.TempDir())
	a.resetSettingsDraft(core.SettingsTranslation)
	tt := ui.NewTester(a.view, 920, 640)
	choose(t, tt, defaultStyleLabel, "격식체")
	want := stylePresets[1].prompt
	if a.settings.Prompt.Style != want || a.SettingsDraft.Prompt.Style != want {
		t.Fatalf("style = %q, draft = %q", a.settings.Prompt.Style, a.SettingsDraft.Prompt.Style)
	}
	waitForSavedStyle(t, a, want)
}

func TestStyleSelectKeepsUnsavedStyleDraft(t *testing.T) {
	a := workspaceApp()
	a.paths = core.AppPathsFromRoot(t.TempDir())
	a.SettingsDraft.Prompt.Style = "편집 중"
	a.selectStyle("구어체")
	waitForSavedStyle(t, a, stylePresets[2].prompt)
	if a.SettingsDraft.Prompt.Style != "편집 중" || styleLabel(a.settings.Prompt.Style) != "구어체" {
		t.Fatalf("style = %q, draft = %q", a.settings.Prompt.Style, a.SettingsDraft.Prompt.Style)
	}
}

func TestPromptFeatureStatusNamesDisplacedOptions(t *testing.T) {
	a := workspaceApp()
	a.settings.Prompt = core.PromptSettings{Style: "격식체", UseGlossary: true, Glossary: "API=>인터페이스"}
	tt := ui.NewTester(a.view, 920, 640)
	if !tt.HasText("용어집 적용 중 · 말투 미적용") {
		t.Fatal("displaced style is not shown")
	}
	a.PromptSituation = "고객 안내"
	tt.Frame()
	if !tt.HasText("상황 적용 중 · 용어집·말투 미적용") {
		t.Fatal("options displaced by the situation are not shown")
	}
}

func TestSituationReachesPromptAndClearsForCapturedText(t *testing.T) {
	bodies := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		bodies <- string(body)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: [DONE]\n\n")
	}))
	defer server.Close()
	a := workspaceApp()
	a.paths = core.AppPathsFromRoot(t.TempDir())
	a.settings.Server.Port = server.Listener.Addr().(*net.TCPAddr).Port
	defer a.CancelTranslate()

	tt := ui.NewTester(a.view, 920, 640)
	if err := tt.Click("상황 추가"); err != nil {
		t.Fatal(err)
	}
	tt.Type("집주인에게 보내는 문의")
	if err := tt.Click("완료"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("상황 편집") || a.situationOpen {
		t.Fatal("situation was not kept after closing the popover")
	}
	a.SourceText = "난방이 고장났습니다"
	a.StartTranslate()
	next := func() string {
		select {
		case body := <-bodies:
			return body
		case <-time.After(5 * time.Second):
			t.Fatal("no request")
			return ""
		}
	}
	if body := next(); !strings.Contains(body, "[Background Information]") || !strings.Contains(body, "집주인에게 보내는 문의") {
		t.Fatalf("situation missing from the prompt: %s", body)
	}
	captured := "다른 앱의 글"
	a.startTranslate(&captured)
	if body := next(); strings.Contains(body, "Background Information") {
		t.Fatalf("captured text reused the earlier situation: %s", body)
	}
}

func TestSourceSelectShowsAutomaticLanguage(t *testing.T) {
	a := workspaceApp()
	a.paths = core.AppPathsFromRoot(t.TempDir())
	a.settings.AutoSource = true
	a.settings.SourceLang, a.settings.TargetLang = "en", "ko"
	a.SourceSelName, a.TargetSelName = autoSourceLabel, languageName("ko")
	tt := ui.NewTester(a.view, 920, 640)
	for text, want := range map[string]string{
		"":            "자동",
		"いつ修理されますか":   "자동 · 일본어 감지",
		"Hello there": "자동 · 영어",
	} {
		a.SourceText = text
		tt.Frame()
		if !tt.HasText(want) || a.SourceSelName != autoSourceLabel {
			t.Fatalf("%q: want %q, stored %q", text, want, a.SourceSelName)
		}
	}
	choose(t, tt, "원문 언어", "일본어")
	if a.settings.AutoSource || a.settings.SourceLang != "ja" {
		t.Fatalf("manual source not applied: %+v", a.settings.SourceLang)
	}
	a.SourceText = "いつ修理されますか"
	tt.Frame()
	choose(t, tt, "원문 언어", "자동")
	if !a.settings.AutoSource || a.SourceSelName != autoSourceLabel {
		t.Fatal("automatic source not restored")
	}
}

func TestTranslateOptionsFitMinimumWindow(t *testing.T) {
	a := workspaceApp()
	a.PromptSituation = "문의"
	tt := ui.NewTester(a.view, 700, 480)
	previous := float32(0)
	for _, label := range []string{"원문 언어", "언어 바꾸기", "번역 언어", "상황 편집"} {
		rect, ok := tt.Find(label)
		if !ok || rect.X < previous || rect.X+rect.W > 700-16 {
			t.Fatalf("%s out of place: %+v (after %v)", label, rect, previous)
		}
		previous = rect.X + rect.W
	}
}

func TestClearingHistoryAsksFirst(t *testing.T) {
	a := workspaceApp()
	a.paths = core.AppPathsFromRoot(t.TempDir())
	if err := os.MkdirAll(a.paths.Root(), 0o755); err != nil {
		t.Fatal(err)
	}
	a.Tab = tabHistory
	a.settings.History.RetentionDays = 0
	a.history = []core.HistoryEntry{{CreatedAt: time.Now(), SourceLang: "en", TargetLang: "ko", Source: "Hello", Translation: "안녕"}}
	tt := ui.NewTester(a.view, 920, 640)
	for _, step := range []struct {
		button string
		left   int
	}{{"취소", 1}, {"삭제", 0}} {
		if err := tt.Click("전체 삭제"); err != nil {
			t.Fatal(err)
		}
		if len(a.history) == 0 {
			t.Fatal("history was deleted without confirmation")
		}
		if err := tt.Click(step.button); err != nil {
			t.Fatal(err)
		}
		if len(a.history) != step.left {
			t.Fatalf("%s left %d entries, want %d", step.button, len(a.history), step.left)
		}
	}
}
