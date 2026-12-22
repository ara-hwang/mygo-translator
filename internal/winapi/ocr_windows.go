//go:build windows

package winapi

import (
	"context"
	"errors"
	"fmt"
	"image"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"mygo-translator/internal/core"
)

// SupportsOCR reports whether the system has a built-in text recognizer.
const SupportsOCR = true

var (
	combase                    = windows.NewLazySystemDLL("combase.dll")
	procRoInitialize           = combase.NewProc("RoInitialize")
	procRoUninitialize         = combase.NewProc("RoUninitialize")
	procRoGetActivationFactory = combase.NewProc("RoGetActivationFactory")
	procWindowsCreateString    = combase.NewProc("WindowsCreateString")
	procWindowsDeleteString    = combase.NewProc("WindowsDeleteString")
	procWindowsGetStringBuffer = combase.NewProc("WindowsGetStringRawBuffer")
)

const (
	roInitMultithreaded = 1
	rpcEChangedMode     = 0x80010106
	bitmapPixelBgra8    = 87

	asyncStarted   = 0
	asyncCompleted = 1
	asyncCanceled  = 2
)

var (
	iidOcrEngineStatics    = windows.GUID{Data1: 0x5bffa85a, Data2: 0x3384, Data3: 0x3540, Data4: [8]byte{0x99, 0x40, 0x69, 0x91, 0x20, 0xd4, 0x28, 0xa8}}
	iidSoftwareBitmap      = windows.GUID{Data1: 0xdf0385db, Data2: 0x672f, Data3: 0x4a9d, Data4: [8]byte{0x80, 0x6e, 0xc2, 0x44, 0x2f, 0x34, 0x3e, 0x86}}
	iidCryptographicBuffer = windows.GUID{Data1: 0x320b7e22, Data2: 0x3cb0, Data3: 0x4cdf, Data4: [8]byte{0x86, 0x63, 0x1d, 0x28, 0x91, 0x00, 0x65, 0xeb}}
	iidLanguageFactory     = windows.GUID{Data1: 0x9b0252ac, Data2: 0x0c27, Data3: 0x44f8, Data4: [8]byte{0xb7, 0x92, 0x97, 0x93, 0xfb, 0x66, 0xc6, 0x3e}}
	iidAsyncInfo           = windows.GUID{Data1: 0x00000036, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
)

// Vtable slots. IUnknown takes 0-2 and IInspectable 3-5, so the methods of a
// Windows Runtime interface start at 6 in the order of its definition.
const (
	slotQueryInterface = 0
	slotRelease        = 2

	slotMaxImageDimension    = 6 // IOcrEngineStatics
	slotAvailableLanguages   = 7
	slotCreateFromLanguage   = 9
	slotCreateFromProfile    = 10
	slotRecognizeAsync       = 6 // IOcrEngine
	slotRecognizerLanguage   = 7
	slotResultLines          = 6 // IOcrResult
	slotLineText             = 7 // IOcrLine
	slotLanguageTag          = 6 // ILanguage
	slotCreateLanguage       = 6 // ILanguageFactory
	slotVectorGetAt          = 6 // IVectorView<T>
	slotVectorSize           = 7
	slotAsyncStatus          = 7 // IAsyncInfo
	slotAsyncErrorCode       = 8
	slotAsyncCancel          = 9
	slotAsyncGetResults      = 8 // IAsyncOperation<T>
	slotBitmapCopyFromBuffer = 9 // ISoftwareBitmapStatics
	slotCreateFromByteArray  = 9 // ICryptographicBufferStatics
)

// comObject is a COM interface pointer; the memory belongs to Windows.
type comObject struct {
	vtbl *[32]uintptr
}

// call invokes a method. The directive keeps Go memory passed as uintptr in
// the argument list alive and in place, as for LazyProc.Call.
//
//go:uintptrescapes
func (o *comObject) call(slot int, args ...uintptr) error {
	all := append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)
	hr, _, _ := syscall.SyscallN(o.vtbl[slot], all...)
	return hresult(hr)
}

func (o *comObject) release() {
	if o != nil {
		syscall.SyscallN(o.vtbl[slotRelease], uintptr(unsafe.Pointer(o)))
	}
}

func hresult(hr uintptr) error {
	if int32(hr) < 0 {
		return windows.Errno(uint32(hr))
	}
	return nil
}

// OCRMaxDimension is the longest image side the recognizer takes, 0 when it
// cannot be asked.
func OCRMaxDimension() int {
	limit := 0
	_ = withWinRT(func() error {
		statics, err := activationFactory("Windows.Media.Ocr.OcrEngine", &iidOcrEngineStatics)
		if err != nil {
			return err
		}
		defer statics.release()
		limit, err = maxDimension(statics)
		return err
	})
	return limit
}

func maxDimension(statics *comObject) (int, error) {
	var limit uint32
	err := statics.call(slotMaxImageDimension, uintptr(unsafe.Pointer(&limit)))
	return int(limit), err
}

// RecognizeText reads img with the recognizer built into Windows. tag is a
// BCP 47 language; empty uses the languages of the user's profile. It returns
// a core.OCRLanguageError when the recognizer language is not installed.
func RecognizeText(ctx context.Context, img *image.RGBA, tag string) (core.OCRResult, error) {
	var result core.OCRResult
	err := withWinRT(func() error {
		var err error
		result, err = recognizeText(ctx, img, tag)
		return err
	})
	return result, err
}

// withWinRT runs fn on one OS thread with the Windows Runtime initialized.
func withWinRT(fn func() error) error {
	if err := procRoGetActivationFactory.Find(); err != nil {
		return err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := procRoInitialize.Call(roInitMultithreaded)
	switch {
	case uint32(hr) == rpcEChangedMode:
		// The thread is already initialized in another mode, which works too
		// and is not ours to undo.
	case hresult(hr) != nil:
		return fmt.Errorf("Windows 런타임을 시작하지 못했습니다: %w", hresult(hr))
	default:
		defer procRoUninitialize.Call()
	}
	return fn()
}

func recognizeText(ctx context.Context, img *image.RGBA, tag string) (core.OCRResult, error) {
	statics, err := activationFactory("Windows.Media.Ocr.OcrEngine", &iidOcrEngineStatics)
	if err != nil {
		return core.OCRResult{}, fmt.Errorf("Windows 글자 인식을 시작하지 못했습니다: %w", err)
	}
	defer statics.release()
	size := img.Bounds().Size()
	if limit, err := maxDimension(statics); err == nil && max(size.X, size.Y) > limit {
		return core.OCRResult{}, fmt.Errorf("이미지가 너무 큽니다. 긴 변이 %d픽셀 이하여야 합니다.", limit)
	}
	engine, err := ocrEngine(statics, tag)
	if err != nil {
		return core.OCRResult{}, err
	}
	defer engine.release()
	bitmap, err := softwareBitmap(img)
	if err != nil {
		return core.OCRResult{}, fmt.Errorf("이미지를 Windows 글자 인식에 넘기지 못했습니다: %w", err)
	}
	defer bitmap.release()

	var operation *comObject
	if err := engine.call(slotRecognizeAsync, uintptr(unsafe.Pointer(bitmap)), uintptr(unsafe.Pointer(&operation))); err != nil {
		return core.OCRResult{}, fmt.Errorf("Windows 글자 인식에 실패했습니다: %w", err)
	}
	defer operation.release()
	if err := waitAsync(ctx, operation); err != nil {
		if ctx.Err() != nil {
			return core.OCRResult{}, ctx.Err()
		}
		return core.OCRResult{}, fmt.Errorf("Windows 글자 인식에 실패했습니다: %w", err)
	}
	var recognized *comObject
	if err := operation.call(slotAsyncGetResults, uintptr(unsafe.Pointer(&recognized))); err != nil {
		return core.OCRResult{}, fmt.Errorf("Windows 글자 인식에 실패했습니다: %w", err)
	}
	defer recognized.release()
	lines, err := resultLines(recognized)
	if err != nil {
		return core.OCRResult{}, fmt.Errorf("Windows 글자 인식 결과를 읽지 못했습니다: %w", err)
	}
	return core.OCRResult{Text: core.JoinOCRLines(lines), Language: engineLanguage(engine)}, nil
}

// ocrEngine creates the recognizer of one language. Windows answers with no
// engine, rather than an error, for a language that is not installed.
func ocrEngine(statics *comObject, tag string) (*comObject, error) {
	var engine *comObject
	if tag == "" {
		if err := statics.call(slotCreateFromProfile, uintptr(unsafe.Pointer(&engine))); err == nil && engine != nil {
			return engine, nil
		}
		// None of the profile's languages has a recognizer: take any.
		languages, err := availableLanguages(statics)
		if err != nil || len(languages) == 0 {
			return nil, &core.OCRLanguageError{}
		}
		tag = languages[0]
	}
	language, err := newLanguage(tag)
	if err != nil {
		return nil, &core.OCRLanguageError{Tag: tag}
	}
	defer language.release()
	if err := statics.call(slotCreateFromLanguage, uintptr(unsafe.Pointer(language)), uintptr(unsafe.Pointer(&engine))); err != nil || engine == nil {
		return nil, &core.OCRLanguageError{Tag: tag}
	}
	return engine, nil
}

func availableLanguages(statics *comObject) ([]string, error) {
	var vector *comObject
	if err := statics.call(slotAvailableLanguages, uintptr(unsafe.Pointer(&vector))); err != nil {
		return nil, err
	}
	defer vector.release()
	return vectorStrings(vector, slotLanguageTag)
}

func engineLanguage(engine *comObject) string {
	var language *comObject
	if err := engine.call(slotRecognizerLanguage, uintptr(unsafe.Pointer(&language))); err != nil || language == nil {
		return ""
	}
	defer language.release()
	tag, _ := stringProperty(language, slotLanguageTag)
	return tag
}

func resultLines(result *comObject) ([]string, error) {
	var vector *comObject
	if err := result.call(slotResultLines, uintptr(unsafe.Pointer(&vector))); err != nil {
		return nil, err
	}
	defer vector.release()
	return vectorStrings(vector, slotLineText)
}

// vectorStrings reads one string property of every item in a vector view.
func vectorStrings(vector *comObject, slot int) ([]string, error) {
	var size uint32
	if err := vector.call(slotVectorSize, uintptr(unsafe.Pointer(&size))); err != nil {
		return nil, err
	}
	values := make([]string, 0, size)
	for i := range size {
		var item *comObject
		if err := vector.call(slotVectorGetAt, uintptr(i), uintptr(unsafe.Pointer(&item))); err != nil {
			return nil, err
		}
		value, err := stringProperty(item, slot)
		item.release()
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, nil
}

// softwareBitmap copies img into a Windows bitmap in the BGRA order the
// recognizer takes.
func softwareBitmap(img *image.RGBA) (*comObject, error) {
	size := img.Bounds().Size()
	if size.X <= 0 || size.Y <= 0 {
		return nil, errors.New("empty image")
	}
	pixels := make([]byte, 0, size.X*size.Y*4)
	for y := range size.Y {
		row := img.Pix[y*img.Stride:][:size.X*4]
		for x := 0; x < len(row); x += 4 {
			pixels = append(pixels, row[x+2], row[x+1], row[x], row[x+3])
		}
	}
	buffers, err := activationFactory("Windows.Security.Cryptography.CryptographicBuffer", &iidCryptographicBuffer)
	if err != nil {
		return nil, err
	}
	defer buffers.release()
	var buffer *comObject
	if err := buffers.call(slotCreateFromByteArray, uintptr(uint32(len(pixels))),
		uintptr(unsafe.Pointer(&pixels[0])), uintptr(unsafe.Pointer(&buffer))); err != nil {
		return nil, err
	}
	defer buffer.release()
	bitmaps, err := activationFactory("Windows.Graphics.Imaging.SoftwareBitmap", &iidSoftwareBitmap)
	if err != nil {
		return nil, err
	}
	defer bitmaps.release()
	var bitmap *comObject
	err = bitmaps.call(slotBitmapCopyFromBuffer, uintptr(unsafe.Pointer(buffer)), bitmapPixelBgra8,
		uintptr(int32(size.X)), uintptr(int32(size.Y)), uintptr(unsafe.Pointer(&bitmap)))
	return bitmap, err
}

// waitAsync polls an operation; a completion handler would have to be a COM
// object of our own.
func waitAsync(ctx context.Context, operation *comObject) error {
	var info *comObject
	if err := operation.call(slotQueryInterface, uintptr(unsafe.Pointer(&iidAsyncInfo)), uintptr(unsafe.Pointer(&info))); err != nil {
		return err
	}
	defer info.release()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		var status int32
		if err := info.call(slotAsyncStatus, uintptr(unsafe.Pointer(&status))); err != nil {
			return err
		}
		switch status {
		case asyncStarted:
		case asyncCompleted:
			return nil
		case asyncCanceled:
			return context.Canceled
		default:
			var code int32
			if err := info.call(slotAsyncErrorCode, uintptr(unsafe.Pointer(&code))); err != nil {
				return err
			}
			return windows.Errno(uint32(code))
		}
		select {
		case <-ctx.Done():
			_ = info.call(slotAsyncCancel)
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func newLanguage(tag string) (*comObject, error) {
	factory, err := activationFactory("Windows.Globalization.Language", &iidLanguageFactory)
	if err != nil {
		return nil, err
	}
	defer factory.release()
	name, err := newHString(tag)
	if err != nil {
		return nil, err
	}
	defer procWindowsDeleteString.Call(name)
	var language *comObject
	err = factory.call(slotCreateLanguage, name, uintptr(unsafe.Pointer(&language)))
	return language, err
}

func activationFactory(class string, iid *windows.GUID) (*comObject, error) {
	name, err := newHString(class)
	if err != nil {
		return nil, err
	}
	defer procWindowsDeleteString.Call(name)
	var factory *comObject
	hr, _, _ := procRoGetActivationFactory.Call(name, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&factory)))
	return factory, hresult(hr)
}

func newHString(text string) (uintptr, error) {
	chars, err := windows.UTF16FromString(text)
	if err != nil {
		return 0, err
	}
	var handle uintptr
	hr, _, _ := procWindowsCreateString.Call(uintptr(unsafe.Pointer(&chars[0])), uintptr(len(chars)-1), uintptr(unsafe.Pointer(&handle)))
	return handle, hresult(hr)
}

// stringProperty calls a getter that returns an HSTRING.
func stringProperty(object *comObject, slot int) (string, error) {
	var handle uintptr
	if err := object.call(slot, uintptr(unsafe.Pointer(&handle))); err != nil {
		return "", err
	}
	defer procWindowsDeleteString.Call(handle)
	var length uint32
	chars, _, _ := procWindowsGetStringBuffer.Call(handle, uintptr(unsafe.Pointer(&length)))
	if chars == 0 || length == 0 {
		return "", nil
	}
	buffer := *(**uint16)(unsafe.Pointer(&chars))
	return windows.UTF16ToString(unsafe.Slice(buffer, length)), nil
}
