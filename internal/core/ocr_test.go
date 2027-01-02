package core

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// ocrHelperMode makes the test binary stand in for llama-server.
const ocrHelperMode = "MYGO_TRANSLATOR_TEST_OCR_SERVER"

func serveOCRHelper() {
	port := ""
	for i, arg := range os.Args {
		if arg == "--port" && i+1 < len(os.Args) {
			port = os.Args[i+1]
		}
	}
	_ = http.ListenAndServe("127.0.0.1:"+port, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"status":"ok"}`)
	}))
}

func TestOCREngineFallsBackToTheLocalModelOffWindows(t *testing.T) {
	for _, tc := range []struct {
		engine    OCREngine
		supported bool
		want      OCREngine
	}{
		{OCRWindows, true, OCRWindows}, {OCRLocal, true, OCRLocal}, {"", true, OCRWindows},
		{OCRWindows, false, OCRLocal}, {OCRLocal, false, OCRLocal},
	} {
		if got := (OCRSettings{Engine: tc.engine}).Effective(tc.supported); got != tc.want {
			t.Errorf("%q supported=%v: got %q, want %q", tc.engine, tc.supported, got, tc.want)
		}
	}
	for _, tc := range []struct {
		settings  OCRSettings
		supported bool
		want      []OCREngine
	}{
		{OCRSettings{Engine: OCRWindows, Fallback: true}, true, []OCREngine{OCRWindows, OCRLocal}},
		{OCRSettings{Engine: OCRLocal, Fallback: true}, true, []OCREngine{OCRLocal, OCRWindows}},
		{OCRSettings{Engine: OCRWindows}, true, []OCREngine{OCRWindows}},
		{OCRSettings{Engine: OCRWindows, Fallback: true}, false, []OCREngine{OCRLocal}},
	} {
		if got := tc.settings.Attempts(tc.supported); !slices.Equal(got, tc.want) {
			t.Errorf("%+v supported=%v: got %q, want %q", tc.settings, tc.supported, got, tc.want)
		}
	}
	if !DefaultSettings().OCR.Fallback {
		t.Fatal("a fresh install should fall back to the other engine")
	}
}

func TestOCRSettingIsSavedWithTheTranslationSection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"source_lang":"en"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	saved, _ := LoadOrDefault(path)
	if saved.OCR.Engine != OCRWindows {
		t.Fatalf("an older settings file gave %q", saved.OCR.Engine)
	}
	var draft SettingsDraft
	draft.Revert(SettingsTranslation, saved)
	draft.OCREngine = OCRLocal
	if draft.DirtyCount(SettingsTranslation, saved) != 1 {
		t.Fatal("the engine change was not counted")
	}
	next, err := draft.Apply(SettingsTranslation, saved)
	if err != nil {
		t.Fatal(err)
	}
	if err := next.Save(path); err != nil {
		t.Fatal(err)
	}
	if reloaded, _ := LoadOrDefault(path); reloaded.OCR.Engine != OCRLocal {
		t.Fatalf("reloaded %q", reloaded.OCR.Engine)
	}
	next.OCR.Engine = "nonsense"
	if got := next.Sanitized().OCR.Engine; got != OCRWindows {
		t.Fatalf("an unknown engine became %q", got)
	}
}

func TestOCRLanguageTagsAndNames(t *testing.T) {
	for code, want := range map[string]string{"ko": "ko", "zh": "zh-Hans", "zh-Hant": "zh-Hant", "yue": "zh-Hant", "tl": "fil", "kk-Cyrl": "kk"} {
		if got := OCRLanguageTag(code); got != want {
			t.Errorf("tag of %s = %s, want %s", code, got, want)
		}
	}
	for tag, want := range map[string]string{
		"ko": "한국어", "en-US": "영어", "ja": "일본어", "zh-Hans-CN": "중국어(간체)", "zh-Hant-TW": "중국어(번체)",
		"zh-TW": "중국어(번체)", "fil-PH": "필리핀어", "xx-YY": "xx-YY", "": "",
	} {
		if got := OCRLanguageName(tag); got != want {
			t.Errorf("name of %q = %q, want %q", tag, got, want)
		}
	}
}

func TestJoinOCRLinesKeepsKoreanSpacesOnly(t *testing.T) {
	got := JoinOCRLines([]string{"日 本 語 の テ ス ト 、 で す 。", " ", "한국어 띄어쓰기 유지", "Windows 11 の 設 定", "你 好 ， 世 界 ！"})
	want := "日本語のテスト、です。\n한국어 띄어쓰기 유지\nWindows 11 の設定\n你好，世界！"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestRecognizeImageSendsTheImageBeforeTheTask(t *testing.T) {
	var body struct {
		Temperature float64 `json:"temperature"`
		Messages    []struct {
			Role    string `json:"role"`
			Content []struct {
				Type     string            `json:"type"`
				Text     string            `json:"text"`
				ImageURL map[string]string `json:"image_url"`
			} `json:"content"`
		} `json:"messages"`
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		sseStep(`{"choices":[{"delta":{"content":"첫 줄\n둘째 줄<|im_end|>"},"finish_reason":"length"}]}`, "[DONE]")(w)
	}))
	defer server.Close()
	result, err := RecognizeImage(ctxOf(t), mustParse(t, server.URL), LocalOCRModel, []byte("png"))
	if err != nil || result.Text != "첫 줄\n둘째 줄" || !result.Truncated {
		t.Fatalf("result = %+v, %v", result, err)
	}
	if len(body.Messages) != 1 || body.Messages[0].Role != "user" || len(body.Messages[0].Content) != 2 || body.Temperature != 0 {
		t.Fatalf("request = %+v", body)
	}
	image, task := body.Messages[0].Content[0], body.Messages[0].Content[1]
	if image.ImageURL["url"] != "data:image/png;base64,"+base64.StdEncoding.EncodeToString([]byte("png")) || task.Text != "OCR:" {
		t.Fatalf("content = %+v, %+v", image, task)
	}
}

func TestOCRModelNeedsBothCompleteFiles(t *testing.T) {
	dir := t.TempDir()
	model := OCRModel{ID: "m", Repo: "vendor/repo", Weights: OCRFile{"a.gguf", 3}, Projector: OCRFile{"a-mmproj.gguf", 2}}
	write := func(name, data string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.gguf", "abc")
	if model.Installed(dir) {
		t.Fatal("installed without the projector")
	}
	write("a-mmproj.gguf", "x")
	if model.Installed(dir) {
		t.Fatal("installed with a short projector")
	}
	write("a-mmproj.gguf", "xy")
	if !model.Installed(dir) || model.SizeBytes() != 5 {
		t.Fatal("complete model was not recognized")
	}
	if got := model.DownloadURL("https://host/", model.Projector); got != "https://host/vendor/repo/resolve/main/a-mmproj.gguf?download=true" {
		t.Fatal(got)
	}
	config := model.LaunchConfig("/rt/llama-server", dir, DefaultServerSettings())
	if args := strings.Join(config.Args(), " "); !strings.HasSuffix(args, "--mmproj "+filepath.Join(dir, "a-mmproj.gguf")) {
		t.Fatal(args)
	}
}

func TestOCRModelStaysOutOfTranslationModels(t *testing.T) {
	paths := AppPathsFromRoot(t.TempDir())
	if err := os.MkdirAll(paths.OCRModelsDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(paths.OCRModelsDir(), LocalOCRModel.Weights.Name), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if found := ScanGGUF(paths.ModelsDir()); len(found) != 0 {
		t.Fatalf("offered as translation models: %v", found)
	}
}

func ocrServerConfig(t *testing.T) LaunchConfig {
	t.Helper()
	t.Setenv(ocrHelperMode, "1")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return LaunchConfig{ServerPath: exe, ModelPath: "ocr.gguf", MMProjPath: "ocr-mmproj.gguf", CtxSize: OCRContextSize, Threads: 2, Alias: "ocr"}
}

func TestOCRServerIsReusedAndStopsWhenIdle(t *testing.T) {
	server := NewOCRServer(filepath.Join(t.TempDir(), "ocr.log"), 300*time.Millisecond)
	defer server.Shutdown()
	config := ocrServerConfig(t)
	first, release, err := server.Acquire(ctxOf(t), config)
	if err != nil {
		t.Fatal(err)
	}
	second, releaseSecond, err := server.Acquire(ctxOf(t), config)
	if err != nil || second != first {
		t.Fatalf("server was not reused: %v then %v, %v", first, second, err)
	}
	release()
	time.Sleep(500 * time.Millisecond)
	if health, err := ProbeHealth(ctxOf(t), first, HealthTimeout); err != nil || !health.Ready {
		t.Fatalf("stopped while still in use: %+v, %v", health, err)
	}
	releaseSecond()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := ProbeHealth(ctxOf(t), first, HealthTimeout); err != nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("idle server kept running")
		}
		time.Sleep(50 * time.Millisecond)
	}
	if _, release, err = server.Acquire(ctxOf(t), config); err != nil {
		t.Fatalf("server did not start again: %v", err)
	}
	release()
}

func TestOCRServerReportsAFailedLaunchAndHonorsCancel(t *testing.T) {
	server := NewOCRServer(filepath.Join(t.TempDir(), "ocr.log"), time.Minute)
	config := ocrServerConfig(t)
	missing := config
	missing.ServerPath = filepath.Join(t.TempDir(), "missing")
	if _, _, err := server.Acquire(ctxOf(t), missing); err == nil {
		t.Fatal("missing runtime was not reported")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := server.Acquire(ctx, config); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled wait returned %v", err)
	}
	server.Shutdown()
	if _, _, err := server.Acquire(ctxOf(t), config); err == nil {
		t.Fatal("started again after Shutdown")
	}
}

func TestCleanOCRTable(t *testing.T) {
	for _, tc := range []struct{ name, raw, want string }{
		// The first case is an answer of PaddleOCR-VL-1.8.
		{"table", "품목<fcel>수량<fcel>단가<fcel>합계<nl><fcel>사과<fcel>12<fcel>1,500<fcel>18,000<nl><fcel>총계<fcel>21<ecel><fcel>44,400<nl>",
			"품목 | 수량 | 단가 | 합계\n사과 | 12 | 1,500 | 18,000\n총계 | 21 |  | 44,400"},
		{"merged cells", "<fcel>A<lcel><fcel>B<nl><ucel><xcel><fcel>C<nl>", "A |  | B\n |  | C"},
		{"plain text", "if a <b> | c\n취소 저장", "if a <b> | c\n취소 저장"},
	} {
		if got := cleanOCRTable(tc.raw); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}
