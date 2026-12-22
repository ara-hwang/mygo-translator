package app

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	stddraw "image/draw"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	_ "golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	maxImageBytes  = 64 << 20
	maxImagePixels = 100_000_000
	// maxImageSide keeps the text of a photo readable while bounding memory.
	maxImageSide = 4096
	// minImageSide is the side a crop is padded to: recognizers skip images
	// only a few dozen pixels high.
	minImageSide = 64
	thumbSide    = 256
)

var imageExtensions = []string{"png", "jpg", "jpeg", "webp", "bmp", "gif"}

func isImageFile(path string) bool {
	return slices.Contains(imageExtensions, strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), "."))
}

// sourceImage is the image being translated. It stays in memory only.
type sourceImage struct {
	pixels *image.RGBA
	thumb  *ui.Bitmap
}

func decodeSourceImage(data []byte) (*sourceImage, error) {
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, errors.New("이미지를 열 수 없습니다. PNG, JPEG, WebP, BMP, GIF만 지원합니다.")
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width > maxImagePixels/config.Height {
		return nil, errors.New("이미지가 너무 큽니다.")
	}
	decoded, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("이미지를 읽지 못했습니다: %v", err)
	}
	pixels := orientImage(scaleToWhite(decoded, maxImageSide), exifOrientation(data))
	return &sourceImage{pixels: padImage(pixels, minImageSide), thumb: ui.NewBitmap(scaleToWhite(pixels, thumbSide))}, nil
}

// scaleToWhite draws img on white, no longer than side on either side.
func scaleToWhite(img image.Image, side int) *image.RGBA {
	size := img.Bounds().Size()
	if longest := max(size.X, size.Y); longest > side {
		size = image.Pt(max(1, size.X*side/longest), max(1, size.Y*side/longest))
	}
	out := image.NewRGBA(image.Rectangle{Max: size})
	stddraw.Draw(out, out.Bounds(), image.White, image.Point{}, stddraw.Src)
	if size == img.Bounds().Size() {
		stddraw.Draw(out, out.Bounds(), img, img.Bounds().Min, stddraw.Over)
	} else {
		draw.CatmullRom.Scale(out, out.Bounds(), img, img.Bounds(), draw.Over, nil)
	}
	return out
}

// padImage centers a small image on its corner color.
func padImage(img *image.RGBA, side int) *image.RGBA {
	size := img.Bounds().Size()
	if size.X >= side && size.Y >= side {
		return img
	}
	out := image.NewRGBA(image.Rect(0, 0, max(size.X, side), max(size.Y, side)))
	stddraw.Draw(out, out.Bounds(), image.NewUniform(img.RGBAAt(0, 0)), image.Point{}, stddraw.Src)
	at := image.Pt((out.Rect.Dx()-size.X)/2, (out.Rect.Dy()-size.Y)/2)
	stddraw.Draw(out, image.Rectangle{Min: at, Max: at.Add(size)}, img, image.Point{}, stddraw.Src)
	return out
}

func encodePNG(img image.Image) ([]byte, error) {
	var out bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	err := encoder.Encode(&out, img)
	return out.Bytes(), err
}

// orientImage turns the pixels upright as an EXIF orientation (1-8) says.
func orientImage(img *image.RGBA, orientation int) *image.RGBA {
	if orientation < 2 || orientation > 8 {
		return img
	}
	w, h := img.Rect.Dx(), img.Rect.Dy()
	outW, outH := w, h
	if orientation >= 5 {
		outW, outH = h, w
	}
	out := image.NewRGBA(image.Rect(0, 0, outW, outH))
	for y := range outH {
		for x := range outW {
			var sx, sy int
			switch orientation {
			case 2:
				sx, sy = w-1-x, y
			case 3:
				sx, sy = w-1-x, h-1-y
			case 4:
				sx, sy = x, h-1-y
			case 5:
				sx, sy = y, x
			case 6:
				sx, sy = y, h-1-x
			case 7:
				sx, sy = w-1-y, h-1-x
			case 8:
				sx, sy = w-1-y, x
			}
			copy(out.Pix[out.PixOffset(x, y):][:4], img.Pix[img.PixOffset(sx, sy):][:4])
		}
	}
	return out
}

// exifOrientation reads the orientation tag of a JPEG file, 1 when absent.
func exifOrientation(data []byte) int {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return 1
	}
	for at := 2; at+4 <= len(data) && data[at] == 0xFF; {
		marker, size := data[at+1], int(binary.BigEndian.Uint16(data[at+2:]))
		if marker == 0xDA || size < 2 || at+2+size > len(data) {
			return 1
		}
		segment := data[at+4 : at+2+size]
		if marker == 0xE1 && bytes.HasPrefix(segment, []byte("Exif\x00\x00")) {
			return tiffOrientation(segment[6:])
		}
		at += 2 + size
	}
	return 1
}

func tiffOrientation(tiff []byte) int {
	if len(tiff) < 8 {
		return 1
	}
	var order binary.ByteOrder = binary.BigEndian
	if tiff[0] == 'I' {
		order = binary.LittleEndian
	}
	at := int64(order.Uint32(tiff[4:]))
	if at+2 > int64(len(tiff)) {
		return 1
	}
	entries := int(order.Uint16(tiff[at:]))
	at += 2
	for range entries {
		if at+12 > int64(len(tiff)) {
			return 1
		}
		if order.Uint16(tiff[at:]) == 0x0112 {
			if value := int(order.Uint16(tiff[at+8:])); value >= 1 && value <= 8 {
				return value
			}
			return 1
		}
		at += 12
	}
	return 1
}

// pasteImage takes an image, or an image file copied in Explorer, from the
// clipboard and reports whether there was one.
func (a *App) pasteImage(services ui.Services) bool {
	data := services.ReadClipboardData(transfer.PNG, transfer.FileList)
	if content, err := data.Read(transfer.PNG); err == nil && len(content) > 0 {
		go a.openImage(func() ([]byte, error) { return content, nil })
		return true
	}
	files, _ := data.Files()
	return a.openImageFiles(files)
}

// openImageFiles opens the first image among paths.
func (a *App) openImageFiles(paths []string) bool {
	i := slices.IndexFunc(paths, isImageFile)
	if i < 0 {
		return false
	}
	path := paths[i]
	go a.openImage(func() ([]byte, error) { return readImageFile(path) })
	return true
}

func readImageFile(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("이미지 파일을 열지 못했습니다: %v", err)
	}
	if !info.Mode().IsRegular() || info.Size() > maxImageBytes {
		return nil, fmt.Errorf("%d MB 이하의 이미지 파일을 선택하세요.", maxImageBytes>>20)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("이미지 파일을 열지 못했습니다: %v", err)
	}
	return data, nil
}

func (a *App) browseImage() {
	parent := a.window()
	go func() {
		picked, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:  parent,
			Title:   "번역할 이미지 선택",
			Filters: []mygo.FileFilter{{Name: "이미지", Extensions: imageExtensions}},
		})
		if err != nil || len(picked) == 0 {
			return
		}
		a.openImage(func() ([]byte, error) { return readImageFile(picked[0]) })
	}()
}

// openImage loads an image and starts reading its text.
func (a *App) openImage(load func() ([]byte, error)) {
	data, err := load()
	var img *sourceImage
	if err == nil {
		img, err = decodeSourceImage(data)
	}
	if err != nil {
		a.Mu.Lock()
		a.Notice = err.Error()
		a.Mu.Unlock()
		a.Invalidate()
		return
	}
	a.Mu.Lock()
	a.dropImageLocked()
	a.imageInput.image = img
	a.Tab = tabTranslate
	a.Mu.Unlock()
	a.startOCR()
}
