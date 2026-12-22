package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// OCRFile is one file of a text recognition model.
type OCRFile struct {
	// Name is the exact file name inside the repository.
	Name string
	// SizeBytes is the exact byte size from the Hugging Face API.
	SizeBytes int64
}

// OCRModel is a downloadable image model: the language model and its vision
// projector, both needed to run it.
type OCRModel struct {
	ID string
	// Name is shown in the UI.
	Name string
	Repo string
	// Weights and Projector are the two GGUF files.
	Weights   OCRFile
	Projector OCRFile
	// Prompt is the task text the model card gives for plain text.
	Prompt string
	Note   string
}

// OCRContextSize fits one image and the longest answer.
const OCRContextSize = 8192

// LocalOCRModel is the text recognition model this app offers. The file names
// and sizes come from the vendor's Hugging Face repository.
var LocalOCRModel = OCRModel{
	ID: "paddleocr-vl-1.8", Name: "PaddleOCR-VL-1.8", Repo: "PaddlePaddle/PaddleOCR-VL-1.8-GGUF",
	Weights:   OCRFile{Name: "PaddleOCR-VL-1.8-GGUF.gguf", SizeBytes: 935_768_736},
	Projector: OCRFile{Name: "PaddleOCR-VL-1.8-GGUF-mmproj.gguf", SizeBytes: 881_770_560},
	Prompt:    "OCR:",
	Note:      "이미지 속 글자를 읽는 모델. Windows 언어 추가 없이 여러 언어를 읽습니다.",
}

// Files lists the files to download.
func (m OCRModel) Files() []OCRFile { return []OCRFile{m.Weights, m.Projector} }

// SizeBytes is the total download size.
func (m OCRModel) SizeBytes() int64 {
	total := int64(0)
	for _, file := range m.Files() {
		total += file.SizeBytes
	}
	return total
}

// SizeLabel renders the total size.
func (m OCRModel) SizeLabel() string { return HumanSize(m.SizeBytes()) }

// DownloadURL builds the URL of one file on a Hugging Face compatible host.
func (m OCRModel) DownloadURL(base string, file OCRFile) string {
	return fmt.Sprintf("%s/%s/resolve/main/%s?download=true", strings.TrimSuffix(base, "/"), m.Repo, file.Name)
}

// Installed reports whether file is in dir with its full size.
func (f OCRFile) Installed(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, f.Name))
	return err == nil && !info.IsDir() && info.Size() == f.SizeBytes
}

// Installed reports whether every file of the model is in dir.
func (m OCRModel) Installed(dir string) bool {
	for _, file := range m.Files() {
		if !file.Installed(dir) {
			return false
		}
	}
	return true
}

// LaunchConfig is the server command for the model files in dir. The port is
// left for OCRServer to pick.
func (m OCRModel) LaunchConfig(runtime, dir string, settings ServerSettings) LaunchConfig {
	return LaunchConfig{
		ServerPath: runtime,
		ModelPath:  filepath.Join(dir, m.Weights.Name),
		MMProjPath: filepath.Join(dir, m.Projector.Name),
		CtxSize:    OCRContextSize,
		Threads:    settings.Threads,
		GPULayers:  settings.GPULayers,
		Alias:      m.ID,
	}
}
