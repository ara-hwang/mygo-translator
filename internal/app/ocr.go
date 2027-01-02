package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"mygo-translator/internal/core"
	"mygo-translator/internal/winapi"
)

// ocrStep is what the image row shows.
type ocrStep int

const (
	ocrIdle ocrStep = iota
	ocrReading
	ocrDone
	ocrFailed
	ocrNeedsLanguage
	ocrNeedsModel
	ocrNeedsRuntime
)

// localOCRSide bounds the image sent to the local model, which scales it to
// its own limit anyway.
const localOCRSide = 2048

// imageInput is the image on the translate tab and the state of reading it.
type imageInput struct {
	image  *sourceImage
	step   ocrStep
	detail string
	cancel context.CancelFunc
	// seq drops the outcome of a reading that was replaced or cancelled.
	seq int
}

func (i *imageInput) reading() bool { return i.step == ocrReading }

// recognizeBuiltin is the recognizer built into Windows, replaced in tests.
var recognizeBuiltin = winapi.RecognizeText

// builtinOCR tells whether that recognizer exists here.
var builtinOCR = winapi.SupportsOCR

// dropImageLocked forgets the image and stops reading it.
func (a *App) dropImageLocked() {
	if a.imageInput.cancel != nil {
		a.imageInput.cancel()
	}
	a.imageInput = imageInput{seq: a.imageInput.seq + 1}
}

func (a *App) removeImage() {
	a.Mu.Lock()
	a.dropImageLocked()
	a.Mu.Unlock()
	a.Invalidate()
}

// cancelOCR stops reading; the image stays so that it can be read again.
func (a *App) cancelOCR() {
	a.Mu.Lock()
	if a.imageInput.reading() {
		a.imageInput.cancel()
		a.imageInput.seq++
		a.imageInput.step, a.imageInput.detail, a.imageInput.cancel = ocrIdle, "", nil
	}
	a.Mu.Unlock()
	a.Invalidate()
}

func (a *App) imageInputView() imageInput {
	a.Mu.Lock()
	defer a.Mu.Unlock()
	return a.imageInput
}

// startOCR reads the current image into the source editor and translates it.
func (a *App) startOCR() {
	a.Mu.Lock()
	input := &a.imageInput
	if input.image == nil || input.reading() {
		a.Mu.Unlock()
		return
	}
	if a.Streaming {
		a.CancelTranslate()
		a.Streaming, a.Explaining = false, false
	}
	a.translateSeq++
	ctx, cancel := context.WithTimeout(context.Background(), core.OCRTimeout)
	input.seq++
	seq, img := input.seq, input.image
	input.step, input.detail, input.cancel = ocrReading, "글자 읽는 중…", cancel
	settings := a.settings
	a.Mu.Unlock()
	a.Invalidate()

	go func() {
		defer cancel()
		result, err := a.recognize(ctx, seq, img, settings)
		a.finishOCR(seq, result, err)
	}()
}

var (
	errOCRModelMissing   = errors.New("글자 인식 모델이 없습니다.")
	errOCRRuntimeMissing = errors.New("llama.cpp 런타임이 없습니다.")
)

// recognize tries the chosen engine first and, when Fallback is on, the
// other engine after a failure or an empty read. The first outcome is kept
// when every attempt fails, so its actionable error (missing language or
// model) is what the image row offers to fix.
func (a *App) recognize(ctx context.Context, seq int, img *sourceImage, settings core.Settings) (core.OCRResult, error) {
	attempts := settings.OCR.Attempts(builtinOCR)
	var result core.OCRResult
	var err error
	for i, engine := range attempts {
		if i > 0 {
			a.setOCRDetail(seq, "다른 방식으로 다시 읽는 중…")
		}
		r, e := a.recognizeWith(ctx, seq, img, settings, engine)
		if i == 0 {
			result, err = r, e
		}
		if e == nil && strings.TrimSpace(r.Text) != "" {
			return r, nil
		}
		if ctx.Err() != nil {
			break
		}
	}
	return result, err
}

func (a *App) recognizeWith(ctx context.Context, seq int, img *sourceImage, settings core.Settings, engine core.OCREngine) (core.OCRResult, error) {
	if engine == core.OCRWindows {
		tag := ""
		if !settings.AutoSource {
			tag = core.OCRLanguageTag(settings.SourceLang)
		}
		pixels := img.pixels
		if limit := winapi.OCRMaxDimension(); limit > 0 && max(pixels.Rect.Dx(), pixels.Rect.Dy()) > limit {
			pixels = scaleToWhite(pixels, limit)
		}
		return recognizeBuiltin(ctx, pixels, tag)
	}
	model, dir := core.LocalOCRModel, a.paths.OCRModelsDir()
	if !model.Installed(dir) {
		return core.OCRResult{}, errOCRModelMissing
	}
	runtime := core.ResolveEngineSetup(exeDir(), a.paths, settings.Server).Runtime
	if runtime == "" {
		return core.OCRResult{}, errOCRRuntimeMissing
	}
	data, err := encodePNG(scaleToWhite(img.pixels, localOCRSide))
	if err != nil {
		return core.OCRResult{}, err
	}
	a.setOCRDetail(seq, "글자 인식 모델 불러오는 중…")
	endpoint, release, err := a.ocrServer.Acquire(ctx, model.LaunchConfig(runtime, dir, settings.Server))
	if err != nil {
		return core.OCRResult{}, err
	}
	defer release()
	a.setOCRDetail(seq, "글자 읽는 중…")
	return core.RecognizeImage(ctx, endpoint, model, data)
}

// useLocalOCR makes the downloaded text recognition model the primary
// engine and saves the choice, keeping the fallback setting as it is.
func (a *App) useLocalOCR() {
	a.Mu.Lock()
	if a.settings.OCR.Engine == core.OCRLocal {
		a.Mu.Unlock()
		return
	}
	prevEngine, prevDraft := a.settings.OCR.Engine, a.SettingsDraft.OCREngine
	a.settings.OCR.Engine = core.OCRLocal
	a.SettingsDraft.OCREngine = core.OCRLocal
	a.OCREngineSel = max(0, slices.Index(ocrEngineValues, core.OCRLocal))
	if err := a.settings.Save(a.paths.SettingsFile()); err != nil {
		a.settings.OCR.Engine = prevEngine
		a.SettingsDraft.OCREngine = prevDraft
		a.OCREngineSel = max(0, slices.Index(ocrEngineValues, prevEngine))
		a.Notice = fmt.Sprintf("글자 인식 설정을 저장하지 못했습니다: %v", err)
	}
	a.Mu.Unlock()
	a.Invalidate()
}

func (a *App) setOCRDetail(seq int, detail string) {
	a.Mu.Lock()
	if a.imageInput.seq == seq {
		a.imageInput.detail = detail
	}
	a.Mu.Unlock()
	a.Invalidate()
}

func (a *App) finishOCR(seq int, result core.OCRResult, err error) {
	var missing *core.OCRLanguageError
	step, detail := ocrDone, ""
	switch {
	case errors.As(err, &missing):
		step, detail = ocrNeedsLanguage, err.Error()
	case errors.Is(err, errOCRModelMissing):
		step, detail = ocrNeedsModel, err.Error()
	case errors.Is(err, errOCRRuntimeMissing):
		step, detail = ocrNeedsRuntime, err.Error()
	case errors.Is(err, context.DeadlineExceeded):
		step, detail = ocrFailed, "글자를 읽는 데 시간이 너무 오래 걸려 중지했습니다."
	case err != nil:
		step, detail = ocrFailed, err.Error()
	case strings.TrimSpace(result.Text) == "":
		step, detail = ocrFailed, "이미지에서 글자를 찾지 못했습니다."
	case result.Truncated:
		detail = "글자가 많아 앞부분만 읽었습니다."
	case result.Language != "":
		detail = "인식 언어 · " + core.OCRLanguageName(result.Language)
	default:
		detail = core.LocalOCRModel.Name
	}
	a.Mu.Lock()
	if a.imageInput.seq != seq {
		a.Mu.Unlock()
		return
	}
	a.imageInput.step, a.imageInput.detail, a.imageInput.cancel = step, detail, nil
	a.Mu.Unlock()
	a.Invalidate()
	if step == ocrDone {
		a.onMain(func() { a.translateImageText(seq, result.Text) })
	}
}

// translateImageText replaces the source text unless the image was dropped or
// replaced meanwhile.
func (a *App) translateImageText(seq int, text string) {
	a.Mu.Lock()
	current := a.imageInput.seq == seq
	a.Mu.Unlock()
	if current {
		a.translate(&text, true)
	}
}

// onMain runs fn where the editors are, so that it does not race with typing.
func (a *App) onMain(fn func()) {
	if a.window() == nil {
		fn()
		return
	}
	mygo.RunOnMain(fn)
}

// openLanguageSettings opens the Windows page where languages, and their text
// recognition, are added.
func (a *App) openLanguageSettings() {
	go func() {
		if err := mygo.Shell.OpenExternal("ms-settings:regionlanguage"); err != nil {
			a.Mu.Lock()
			a.Notice = "Windows 설정을 열지 못했습니다. 설정 > 시간 및 언어 > 언어 및 지역에서 언어를 추가하세요."
			a.Mu.Unlock()
			a.Invalidate()
		}
	}()
}
