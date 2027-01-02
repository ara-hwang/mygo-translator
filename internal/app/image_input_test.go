package app

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"mygo-translator/internal/core"
	"mygo-translator/internal/winapi"
)

// textImage draws lines in the app font, black on white.
func textImage(t *testing.T, size float64, lines ...string) image.Image {
	t.Helper()
	parsed, err := opentype.Parse(appFontTTF)
	if err != nil {
		t.Fatal(err)
	}
	face, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: size, DPI: 72})
	if err != nil {
		t.Fatal(err)
	}
	defer face.Close()
	img := image.NewRGBA(image.Rect(0, 0, 900, int(size*1.6)*len(lines)+40))
	for i := range img.Pix {
		img.Pix[i] = 0xFF
	}
	for i, line := range lines {
		drawer := font.Drawer{Dst: img, Src: image.Black, Face: face,
			Dot: fixed.P(20, 20+int(size)+i*int(size*1.6))}
		drawer.DrawString(line)
	}
	return img
}

func pngBytes(t *testing.T, img image.Image) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// imageApp is an app whose built-in recognizer is recognize and whose
// translation server answers "translated".
func imageApp(t *testing.T, recognize func(context.Context, *image.RGBA, string) (core.OCRResult, error)) *App {
	t.Helper()
	oldRecognize, oldBuiltin := recognizeBuiltin, builtinOCR
	recognizeBuiltin, builtinOCR = recognize, true
	t.Cleanup(func() { recognizeBuiltin, builtinOCR = oldRecognize, oldBuiltin })
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"translated\"}}]}\n\ndata: [DONE]\n\n")
	}))
	t.Cleanup(server.Close)
	a := workspaceApp()
	a.paths = core.AppPathsFromRoot(t.TempDir())
	a.settings.OCR.Engine = core.OCRWindows
	a.settings.Server.Port = server.Listener.Addr().(*net.TCPAddr).Port
	return a
}

func waitFor(t *testing.T, a *App, what string, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		a.Mu.Lock()
		ok, input, notice := done(), a.imageInput, a.Notice
		a.Mu.Unlock()
		if ok {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s: step %d %q, notice %q", what, input.step, input.detail, notice)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestPastedImageIsReadAndTranslated(t *testing.T) {
	tags := make(chan string, 4)
	a := imageApp(t, func(_ context.Context, img *image.RGBA, tag string) (core.OCRResult, error) {
		tags <- tag
		return core.OCRResult{Text: "안녕하세요", Language: "ko"}, nil
	})
	a.settings.SourceLang, a.settings.TargetLang = "ko", "en"
	view := ui.NewTester(a.view, 920, 640)
	view.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, pngBytes(t, textImage(t, 30, "안녕"))))))
	view.Key(ui.Ctrl, ui.KeyV)
	translated := func() bool { return a.OutputText == "translated" && !a.Streaming }
	waitFor(t, a, "the translation", translated)
	if tag := <-tags; tag != "ko" {
		t.Fatalf("read with language %q", tag)
	}
	if a.SourceText != "안녕하세요" || a.imageInput.image == nil || a.imageInput.detail != "인식 언어 · 한국어" {
		t.Fatalf("source %q, row %+v", a.SourceText, a.imageInput)
	}

	// The automatic source leaves the language to Windows.
	a.settings.AutoSource = true
	a.OutputText = ""
	view.Frame()
	if err := view.Click("다시 읽기"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, a, "the second translation", translated)
	if tag := <-tags; tag != "" {
		t.Fatalf("automatic source read with language %q", tag)
	}
	captured := "다른 글"
	a.startTranslate(&captured)
	if a.imageInput.image != nil {
		t.Fatal("captured text kept the previous image")
	}
	waitFor(t, a, "the captured translation", translated)
}

func TestPasteIntoTheFocusedEditorPrefersText(t *testing.T) {
	a := imageApp(t, func(context.Context, *image.RGBA, string) (core.OCRResult, error) {
		return core.OCRResult{Text: "읽은 글"}, nil
	})
	view := ui.NewTester(a.view, 920, 640)
	picture := transfer.Bytes(transfer.PNG, pngBytes(t, textImage(t, 30, "가")))
	if err := view.Click("원문"); err != nil {
		t.Fatal(err)
	}
	view.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.Text, []byte("표의 글")), picture)))
	view.Key(ui.Ctrl, ui.KeyV)
	if a.SourceText != "표의 글" || a.imageInput.image != nil {
		t.Fatalf("text with a picture beside it pasted as %q", a.SourceText)
	}
	view.SetClipboardData(transfer.New(transfer.NewItem(picture)))
	view.Key(ui.Ctrl, ui.KeyV)
	waitFor(t, a, "the image", func() bool { return a.OutputText == "translated" && !a.Streaming })
	view.Frame()
	if a.SourceText != "읽은 글" {
		t.Fatalf("the focused editor kept %q", a.SourceText)
	}
}

func TestDroppedFilesOpenOnlyImages(t *testing.T) {
	a := imageApp(t, func(context.Context, *image.RGBA, string) (core.OCRResult, error) {
		return core.OCRResult{Text: "끌어온 글"}, nil
	})
	dir := t.TempDir()
	picture := filepath.Join(dir, "사진.PNG")
	if err := os.WriteFile(picture, pngBytes(t, textImage(t, 30, "가")), 0o644); err != nil {
		t.Fatal(err)
	}
	view := ui.NewTester(a.view, 920, 640)
	view.DropFiles(200, 300, filepath.Join(dir, "note.txt"))
	if a.imageInput.image != nil {
		t.Fatal("a text file was opened as an image")
	}
	view.DropFiles(200, 300, picture)
	waitFor(t, a, "the dropped image", func() bool { return a.SourceText == "끌어온 글" && !a.Streaming })
}

func TestReadingCanBeStoppedAndKeepsTheText(t *testing.T) {
	started := make(chan struct{})
	a := imageApp(t, func(ctx context.Context, _ *image.RGBA, _ string) (core.OCRResult, error) {
		close(started)
		<-ctx.Done()
		return core.OCRResult{Text: "늦은 결과"}, nil
	})
	a.SourceText = "쓰던 글"
	img, err := decodeSourceImage(pngBytes(t, textImage(t, 30, "가")))
	if err != nil {
		t.Fatal(err)
	}
	a.imageInput.image = img
	a.startOCR()
	<-started
	view := ui.NewTester(a.view, 920, 640)
	a.StartTranslate()
	if a.Streaming {
		t.Fatal("translated the old text while an image was being read")
	}
	if err := view.Click("중지"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	a.Mu.Lock()
	defer a.Mu.Unlock()
	if a.SourceText != "쓰던 글" || a.imageInput.step != ocrIdle || a.imageInput.image == nil {
		t.Fatalf("after stopping: %q, %+v", a.SourceText, a.imageInput)
	}
}

func TestUnreadableImageOffersTheNextStep(t *testing.T) {
	for _, tc := range []struct {
		name   string
		engine core.OCREngine
		result core.OCRResult
		err    error
		text   string
		button string
	}{
		{"missing language", core.OCRWindows, core.OCRResult{}, &core.OCRLanguageError{Tag: "ja"}, "Windows에 일본어 글자 인식 언어가 없습니다.", "Windows 언어 설정 열기"},
		{"missing model", core.OCRLocal, core.OCRResult{}, nil, "글자 인식 모델이 없습니다.", "다운로드"},
		{"no text", core.OCRWindows, core.OCRResult{Text: " \n"}, nil, "이미지에서 글자를 찾지 못했습니다.", "다시 읽기"},
		{"failure", core.OCRWindows, core.OCRResult{}, errors.New("실패 이유"), "실패 이유", "다시 읽기"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := imageApp(t, func(context.Context, *image.RGBA, string) (core.OCRResult, error) { return tc.result, tc.err })
			a.settings.OCR.Engine = tc.engine
			a.SourceText = "쓰던 글"
			a.openImage(func() ([]byte, error) { return pngBytes(t, textImage(t, 30, "가")), nil })
			waitFor(t, a, "the outcome", func() bool { return !a.imageInput.reading() })
			view := ui.NewTester(a.view, 700, 480)
			if !view.HasText(tc.text) || !view.HasText(tc.button) {
				t.Fatalf("missing %q or %q", tc.text, tc.button)
			}
			if a.SourceText != "쓰던 글" || a.Streaming {
				t.Fatalf("failure replaced the text with %q", a.SourceText)
			}
		})
	}
}

func TestOCRFallsBackToTheOtherEngine(t *testing.T) {
	a := imageApp(t, func(context.Context, *image.RGBA, string) (core.OCRResult, error) {
		return core.OCRResult{Text: "폴백 글", Language: "ko"}, nil
	})
	// Local is primary but its model is not in this app's folder; the
	// built-in recognizer is the fallback.
	a.settings.OCR.Engine = core.OCRLocal
	a.openImage(func() ([]byte, error) { return pngBytes(t, textImage(t, 30, "가")), nil })
	waitFor(t, a, "the fallback translation", func() bool { return a.OutputText == "translated" && !a.Streaming })
	if a.SourceText != "폴백 글" || a.imageInput.detail != "인식 언어 · 한국어" {
		t.Fatalf("source %q, row %+v", a.SourceText, a.imageInput)
	}
}

func TestDecodeSourceImage(t *testing.T) {
	if _, err := decodeSourceImage([]byte("not an image")); err == nil {
		t.Fatal("accepted garbage")
	}
	tiny, err := decodeSourceImage(pngBytes(t, image.NewGray(image.Rect(0, 0, 20, 10))))
	if err != nil || tiny.pixels.Rect.Dx() != minImageSide || tiny.pixels.Rect.Dy() != minImageSide {
		t.Fatalf("small crop: %v, %v", tiny, err)
	}
	wide, err := decodeSourceImage(pngBytes(t, image.NewGray(image.Rect(0, 0, 8192, 100))))
	if err != nil || wide.pixels.Rect.Dx() != maxImageSide {
		t.Fatalf("wide image was not reduced: %v", err)
	}
}

// A phone photo stores its rows sideways with an EXIF note.
func TestDecodeSourceImageTurnsPhotosUpright(t *testing.T) {
	stored := image.NewRGBA(image.Rect(0, 0, 200, 100))
	for y := range 100 {
		for x := range 200 {
			c := color.RGBA{255, 255, 255, 255}
			if x < 100 {
				c = color.RGBA{0, 0, 0, 255}
			}
			stored.SetRGBA(x, y, c)
		}
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, stored, nil); err != nil {
		t.Fatal(err)
	}
	tiff := []byte("MM\x00\x2a\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x06\x00\x00\x00\x00\x00\x00")
	segment := append([]byte("Exif\x00\x00"), tiff...)
	photo := append([]byte{0xFF, 0xD8, 0xFF, 0xE1}, binary.BigEndian.AppendUint16(nil, uint16(len(segment)+2))...)
	photo = append(append(photo, segment...), out.Bytes()[2:]...)
	img, err := decodeSourceImage(photo)
	if err != nil {
		t.Fatal(err)
	}
	if size := img.pixels.Rect.Size(); size != image.Pt(100, 200) {
		t.Fatalf("size %v", size)
	}
	// Rotated 90° clockwise, the stored left half is on top.
	if top, bottom := img.pixels.RGBAAt(50, 20).R, img.pixels.RGBAAt(50, 180).R; top > 60 || bottom < 200 {
		t.Fatalf("top %d, bottom %d", top, bottom)
	}
}

func TestOCRModelDownloadKeepsFinishedFiles(t *testing.T) {
	model := core.OCRModel{ID: "m", Name: "m", Repo: "v/r", Weights: core.OCRFile{Name: "a.gguf", SizeBytes: 3}, Projector: core.OCRFile{Name: "b.gguf", SizeBytes: 2}}
	var requested []string
	broken := true
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := filepath.Base(r.URL.Path)
		requested = append(requested, name)
		if name == "b.gguf" && broken {
			http.Error(w, "later", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, map[string]string{"a.gguf": "abc", "b.gguf": "xy"}[name])
	}))
	defer server.Close()
	a := workspaceApp()
	a.paths = core.AppPathsFromRoot(t.TempDir())
	a.DownloadID = model.ID
	a.runOCRDownload(t.Context(), model, server.URL)
	if model.Installed(a.paths.OCRModelsDir()) || a.DownloadID != "" || !strings.Contains(a.Notice, "503") {
		t.Fatalf("failed download: id %q, notice %q", a.DownloadID, a.Notice)
	}
	broken, a.DownloadID, a.Notice = false, model.ID, ""
	a.runOCRDownload(t.Context(), model, server.URL)
	if !model.Installed(a.paths.OCRModelsDir()) || a.Notice != "" {
		t.Fatalf("not installed: %q", a.Notice)
	}
	if got := strings.Join(requested, " "); got != "a.gguf b.gguf b.gguf" {
		t.Fatalf("requested %s", got)
	}
}

func TestOCREngineSettingIsSaved(t *testing.T) {
	a := imageApp(t, nil)
	a.Tab, a.settingsSection = tabSettings, core.SettingsTranslation
	a.resetSettingsDraft(core.SettingsTranslation)
	view := ui.NewTester(a.view, 920, 640)
	if err := view.Click("로컬 모델"); err != nil {
		t.Fatal(err)
	}
	if err := view.Click("번역 · 용어집 설정 저장"); err != nil {
		t.Fatal(err)
	}
	if saved, _ := core.LoadOrDefault(a.paths.SettingsFile()); saved.OCR.Engine != core.OCRLocal || a.settings.OCR.Engine != core.OCRLocal {
		t.Fatalf("saved %q, in use %q", saved.OCR.Engine, a.settings.OCR.Engine)
	}
}

// TestBuiltinRecognizerReadsText runs the real Windows recognizer, for the
// languages this machine has.
func TestBuiltinRecognizerReadsText(t *testing.T) {
	if !winapi.SupportsOCR {
		t.Skip("no built-in recognizer on this platform")
	}
	for _, tc := range []struct {
		tag  string
		want []string
	}{
		{"en", []string{"Open the settings", "Version 1.27"}},
		{"ko", []string{"설정을 열어 주세요", "번역할 언어 선택"}},
	} {
		t.Run(tc.tag, func(t *testing.T) {
			img := scaleToWhite(textImage(t, 40, tc.want...), maxImageSide)
			result, err := winapi.RecognizeText(t.Context(), img, tc.tag)
			var missing *core.OCRLanguageError
			if errors.As(err, &missing) {
				t.Skipf("not installed: %v", err)
			}
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%s, limit %d: %q", result.Language, winapi.OCRMaxDimension(), result.Text)
			if got := strings.Join(strings.Fields(result.Text), ""); got != strings.Join(strings.Fields(strings.Join(tc.want, "")), "") {
				t.Fatalf("read %q, want %q", result.Text, tc.want)
			}
		})
	}
	if _, err := winapi.RecognizeText(t.Context(), image.NewRGBA(image.Rect(0, 0, 64, 64)), "eo"); err == nil {
		t.Fatal("Esperanto has no recognizer, yet one was used")
	}
}
