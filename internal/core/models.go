package core

import (
	"fmt"
	"path/filepath"
	"strings"
)

// ModelKind identifies the translation model family behind a GGUF file.
type ModelKind int

const (
	ModelKindUnknown ModelKind = iota
	ModelKindHyMT3
	ModelKindHyMT2
	ModelKindIndexTranslate
)

// DetectModelKind infers the model family from a GGUF file name or path.
func DetectModelKind(pathOrName string) ModelKind {
	name := strings.ToLower(filepath.Base(strings.TrimSpace(pathOrName)))
	switch {
	case strings.Contains(name, "hy-mt3") || strings.Contains(name, "hymt3"):
		return ModelKindHyMT3
	case strings.Contains(name, "hy-mt2") || strings.Contains(name, "hymt2"):
		return ModelKindHyMT2
	case strings.Contains(name, "index-translate") || strings.Contains(name, "indextranslate"):
		return ModelKindIndexTranslate
	default:
		return ModelKindUnknown
	}
}

// DisableThinking reports whether the model needs thinking mode explicitly
// disabled via chat_template_kwargs.
func (k ModelKind) DisableThinking() bool {
	return k == ModelKindIndexTranslate
}

// LanguageSummary returns a short Korean label describing supported language coverage.
func (k ModelKind) LanguageSummary() string {
	switch k {
	case ModelKindHyMT2:
		return "38개 언어"
	case ModelKindHyMT3:
		return "102개 언어"
	case ModelKindIndexTranslate:
		return fmt.Sprintf("150개 언어 (앱 %d개)", len(LanguagesForModel(k)))
	default:
		return fmt.Sprintf("%d개 언어", len(Languages))
	}
}

// ModelSpec describes hardware requirements and capabilities for a catalog model.
type ModelSpec struct {
	// Parameters is the parameter count label, e.g. "1.8B", "2B", "7B", "9B".
	Parameters string
	// Memory is the minimum and recommended system RAM.
	Memory string
	// VRAM is the GPU memory recommendation.
	VRAM string
	// Device summarizes CPU/GPU execution suitability.
	Device string
	// Context is the context window supported by the model.
	Context string
	// Summary is a compact one-line requirement badge shown when collapsed.
	Summary string
}

// ModelSpecItem is one label/value pair rendered in the expanded spec panel.
type ModelSpecItem struct {
	Label string
	Value string
}

// ModelSpecColumns chooses how many columns to use for the model requirement
// grid based on the available window width in logical pixels.
func ModelSpecColumns(windowWidth int) int {
	switch {
	case windowWidth >= 1060:
		return 3
	case windowWidth >= 820:
		return 2
	default:
		return 1
	}
}

// ModelOption is one downloadable model file.
type ModelOption struct {
	// ID is the stable identifier used by the UI.
	ID string
	// Family is the model family, e.g. "Hy-MT2-1.8B".
	Family string
	// Repo is the Hugging Face repository.
	Repo string
	// File is the exact file name inside the repository.
	File string
	// SizeBytes is the exact byte size from the Hugging Face API.
	SizeBytes int64
	// Note is a short description for the UI.
	Note string
	// Recommended marks the default for a typical Windows 11 PC.
	Recommended bool
	// Spec holds detailed hardware requirement metadata.
	Spec ModelSpec
}

// Kind returns the model family kind for this catalogue entry.
func (m ModelOption) Kind() ModelKind { return DetectModelKind(m.File) }

// FileName is the on-disk file name (the same as in the repository).
func (m ModelOption) FileName() string { return m.File }

func (m ModelOption) Quantization() string {
	stem := strings.TrimSuffix(m.File, filepath.Ext(m.File))
	for _, sep := range []string{"-", "."} {
		prefix := m.Family + sep
		if len(stem) >= len(prefix) && strings.EqualFold(stem[:len(prefix)], prefix) {
			return stem[len(prefix):]
		}
	}
	return ""
}

// QuantizationDetail returns the quantization name with a short Korean explanation.
func (m ModelOption) QuantizationDetail() string {
	q := m.Quantization()
	switch strings.ToUpper(q) {
	case "Q4_K_M":
		return q + " · 4-bit 균형형 (속도·용량 우선)"
	case "Q6_K":
		return q + " · 6-bit 고품질"
	case "Q8_0":
		return q + " · 8-bit 원본 근접 품질"
	default:
		return q
	}
}

// SpecItems returns structured label/value pairs describing this model's
// hardware requirements and capabilities.
func (m ModelOption) SpecItems() []ModelSpecItem {
	return []ModelSpecItem{
		{Label: "필요 RAM", Value: m.Spec.Memory},
		{Label: "GPU VRAM", Value: m.Spec.VRAM},
		{Label: "실행 환경", Value: m.Spec.Device},
		{Label: "양자화", Value: m.QuantizationDetail()},
		{Label: "파일 크기", Value: m.SizeLabel()},
		{Label: "규모 · 지원", Value: fmt.Sprintf("%s · %s · 문맥 %s", m.Spec.Parameters, m.Kind().LanguageSummary(), m.Spec.Context)},
	}
}

// DownloadURL builds the download URL on a Hugging Face compatible host.
func (m ModelOption) DownloadURL(base string) string {
	base = strings.TrimSuffix(base, "/")
	return fmt.Sprintf("%s/%s/resolve/main/%s?download=true", base, m.Repo, m.File)
}

// SizeLabel renders the human-readable size, e.g. "1.06 GB".
func (m ModelOption) SizeLabel() string { return HumanSize(m.SizeBytes) }

// DefaultModelID is the model offered as the default on first run.
const DefaultModelID = "hy-mt3-1.8b-q4-k-m"

// Catalog is every model this app offers to download, newest family first.
// File names and sizes come from the official Hugging Face repositories
// (tencent/Hy-MT3-*-GGUF, IndexTeam/Index-Translate-*-GGUF, and
// tencent/Hy-MT2-*-GGUF). The 30B mixture-of-experts models stay out of
// the one-click list: their 4-bit files need roughly 18 GB of RAM/VRAM.
var Catalog = []ModelOption{
	{
		ID: "hy-mt3-1.8b-q4-k-m", Family: "Hy-MT3-1.8B", Repo: "tencent/Hy-MT3-1.8B-GGUF", File: "Hy-MT3-1.8B-Q4_K_M.gguf", SizeBytes: 1_348_432_160,
		Note: "최신 3세대. CPU에서도 빠릅니다. 대부분의 PC에 권장합니다.", Recommended: true,
		Spec: ModelSpec{Parameters: "1.8B", Memory: "최소 3 GB · 권장 4 GB+", VRAM: "선택 (사용 시 2 GB+)", Device: "CPU 단독 가능 (빠름)", Context: "4K", Summary: "RAM 4GB+ · CPU 가능"},
	},
	{
		ID: "hy-mt3-1.8b-q8-0", Family: "Hy-MT3-1.8B", Repo: "tencent/Hy-MT3-1.8B-GGUF", File: "Hy-MT3-1.8B-Q8_0.gguf", SizeBytes: 1_908_528_448,
		Note: "최신 3세대, 원본에 가까운 품질. RAM 4GB 이상 권장.",
		Spec: ModelSpec{Parameters: "1.8B", Memory: "최소 4 GB · 권장 6 GB+", VRAM: "선택 (사용 시 3 GB+)", Device: "CPU 단독 가능 (보통)", Context: "4K", Summary: "RAM 6GB+ · CPU 가능"},
	},
	{
		ID: "hy-mt3-7b-q4-k-m", Family: "Hy-MT3-7B", Repo: "tencent/Hy-MT3-7B-GGUF", File: "Hy-MT3-7B-Q4_K_M.gguf", SizeBytes: 5_145_531_232,
		Note: "최신 3세대 품질 우선. RAM 8GB 이상 또는 GPU 권장.",
		Spec: ModelSpec{Parameters: "7B", Memory: "최소 8 GB · 권장 12 GB+", VRAM: "권장 6 GB+", Device: "CPU 가능 · GPU 가속 권장", Context: "4K", Summary: "RAM 8GB+ · VRAM 6GB+ 권장"},
	},
	{
		ID: "hy-mt3-7b-q8-0", Family: "Hy-MT3-7B", Repo: "tencent/Hy-MT3-7B-GGUF", File: "Hy-MT3-7B-Q8_0.gguf", SizeBytes: 8_725_748_608,
		Note: "최신 3세대 7B 최고 품질. RAM 12GB 이상 권장.",
		Spec: ModelSpec{Parameters: "7B", Memory: "최소 12 GB · 권장 16 GB+", VRAM: "권장 10 GB+", Device: "GPU 권장 (CPU 느림)", Context: "4K", Summary: "RAM 12GB+ · VRAM 10GB+ 권장"},
	},
	{
		ID: "index-translate-2b-q4-k-m", Family: "Index-Translate-2B", Repo: "IndexTeam/Index-Translate-2B-GGUF", File: "Index-Translate-2B.Q4_K_M.gguf", SizeBytes: 1_312_164_352,
		Note: "Index-Translate 2B. 용어집·서식 유지에 강한 경량 모델. CPU에서도 빠릅니다.",
		Spec: ModelSpec{Parameters: "2B", Memory: "최소 3 GB · 권장 4 GB+", VRAM: "선택 (사용 시 2 GB+)", Device: "CPU 단독 가능 (빠름)", Context: "최대 32K", Summary: "RAM 4GB+ · CPU 가능"},
	},
	{
		ID: "index-translate-2b-q8-0", Family: "Index-Translate-2B", Repo: "IndexTeam/Index-Translate-2B-GGUF", File: "Index-Translate-2B.Q8_0.gguf", SizeBytes: 2_076_674_560,
		Note: "Index-Translate 2B 고품질. RAM 4GB 이상 권장.",
		Spec: ModelSpec{Parameters: "2B", Memory: "최소 4 GB · 권장 6 GB+", VRAM: "선택 (사용 시 3 GB+)", Device: "CPU 단독 가능 (보통)", Context: "최대 32K", Summary: "RAM 6GB+ · CPU 가능"},
	},
	{
		ID: "index-translate-9b-q4-k-m", Family: "Index-Translate-9B", Repo: "IndexTeam/Index-Translate-9B-GGUF", File: "Index-Translate-9B.Q4_K_M.gguf", SizeBytes: 5_780_090_304,
		Note: "Index-Translate 9B 품질 우선. 용어집·서식·긴 문서 강점. RAM 10GB 이상 또는 GPU 권장.",
		Spec: ModelSpec{Parameters: "9B", Memory: "최소 10 GB · 권장 16 GB+", VRAM: "권장 8 GB+", Device: "CPU 가능 · GPU 가속 권장", Context: "최대 32K", Summary: "RAM 10GB+ · VRAM 8GB+ 권장"},
	},
	{
		ID: "index-translate-9b-q8-0", Family: "Index-Translate-9B", Repo: "IndexTeam/Index-Translate-9B-GGUF", File: "Index-Translate-9B.Q8_0.gguf", SizeBytes: 9_786_060_224,
		Note: "Index-Translate 9B 최고 품질. RAM 16GB 이상 권장.",
		Spec: ModelSpec{Parameters: "9B", Memory: "최소 16 GB · 권장 24 GB+", VRAM: "권장 12 GB+", Device: "GPU 권장 (CPU 매우 느림)", Context: "최대 32K", Summary: "RAM 16GB+ · VRAM 12GB+ 권장"},
	},
	{
		ID: "hy-mt2-1.8b-q4-k-m", Family: "Hy-MT2-1.8B", Repo: "tencent/Hy-MT2-1.8B-GGUF", File: "Hy-MT2-1.8B-Q4_K_M.gguf", SizeBytes: 1_133_080_448,
		Note: "이전 세대(38개 언어). 가장 가볍고 CPU에서도 빠릅니다.",
		Spec: ModelSpec{Parameters: "1.8B", Memory: "최소 3 GB · 권장 4 GB+", VRAM: "선택 (사용 시 2 GB+)", Device: "CPU 단독 가능 (매우 빠름)", Context: "4K", Summary: "RAM 4GB+ · CPU 가능"},
	},
	{
		ID: "hy-mt2-1.8b-q6-k", Family: "Hy-MT2-1.8B", Repo: "tencent/Hy-MT2-1.8B-GGUF", File: "Hy-MT2-1.8B-Q6_K.gguf", SizeBytes: 1_474_785_120,
		Note: "이전 세대(38개 언어). 조금 더 높은 품질, 메모리 여유가 있을 때.",
		Spec: ModelSpec{Parameters: "1.8B", Memory: "최소 3 GB · 권장 4 GB+", VRAM: "선택 (사용 시 2 GB+)", Device: "CPU 단독 가능 (빠름)", Context: "4K", Summary: "RAM 4GB+ · CPU 가능"},
	},
	{
		ID: "hy-mt2-1.8b-q8-0", Family: "Hy-MT2-1.8B", Repo: "tencent/Hy-MT2-1.8B-GGUF", File: "Hy-MT2-1.8B-Q8_0.gguf", SizeBytes: 1_908_528_192,
		Note: "이전 세대(38개 언어). 거의 원본에 가까운 품질. RAM 4GB 이상 권장.",
		Spec: ModelSpec{Parameters: "1.8B", Memory: "최소 4 GB · 권장 6 GB+", VRAM: "선택 (사용 시 3 GB+)", Device: "CPU 단독 가능 (보통)", Context: "4K", Summary: "RAM 6GB+ · CPU 가능"},
	},
	{
		ID: "hy-mt2-7b-q4-k-m", Family: "Hy-MT2-7B", Repo: "tencent/Hy-MT2-7B-GGUF", File: "Hy-MT2-7B-Q4_K_M.gguf", SizeBytes: 4_624_648_896,
		Note: "이전 세대(38개 언어). 품질 우선. RAM 8GB 이상 또는 GPU 권장.",
		Spec: ModelSpec{Parameters: "7B", Memory: "최소 8 GB · 권장 12 GB+", VRAM: "권장 6 GB+", Device: "CPU 가능 · GPU 가속 권장", Context: "4K", Summary: "RAM 8GB+ · VRAM 6GB+ 권장"},
	},
	{
		ID: "hy-mt2-7b-q6-k", Family: "Hy-MT2-7B", Repo: "tencent/Hy-MT2-7B-GGUF", File: "HY-MT2-7B-Q6_K.gguf", SizeBytes: 6_164_482_720,
		Note: "이전 세대(38개 언어). 7B 고품질. RAM 10GB 이상 권장.",
		Spec: ModelSpec{Parameters: "7B", Memory: "최소 10 GB · 권장 16 GB+", VRAM: "권장 8 GB+", Device: "CPU 가능 · GPU 가속 권장", Context: "4K", Summary: "RAM 10GB+ · VRAM 8GB+ 권장"},
	},
	{
		ID: "hy-mt2-7b-q8-0", Family: "Hy-MT2-7B", Repo: "tencent/Hy-MT2-7B-GGUF", File: "HY-MT2-7B-Q8_0.gguf", SizeBytes: 7_981_928_896,
		Note: "이전 세대(38개 언어). 7B 최고 품질. RAM 12GB 이상 권장.",
		Spec: ModelSpec{Parameters: "7B", Memory: "최소 12 GB · 권장 16 GB+", VRAM: "권장 10 GB+", Device: "GPU 권장 (CPU 느림)", Context: "4K", Summary: "RAM 12GB+ · VRAM 10GB+ 권장"},
	},
}

// ModelByID looks a catalogue entry up by id.
func ModelByID(id string) (ModelOption, bool) {
	for _, option := range Catalog {
		if option.ID == id {
			return option, true
		}
	}
	return ModelOption{}, false
}

// RecommendedModel is the default catalogue entry.
func RecommendedModel() ModelOption {
	option, ok := ModelByID(DefaultModelID)
	if !ok {
		panic("default model exists")
	}
	return option
}

// IsModelFile reports whether the path looks like a runnable GGUF translation
// model file, excluding multimodal vision projector sidecars (mmproj).
func IsModelFile(name string) bool {
	if !strings.EqualFold(filepath.Ext(name), ".gguf") {
		return false
	}
	return !isProjectorFile(name)
}

func isProjectorFile(name string) bool {
	return strings.Contains(strings.ToLower(filepath.Base(name)), "mmproj")
}

// HumanSize formats a byte count as B/MB/GB.
func HumanSize(bytes int64) string {
	const mb = 1024.0 * 1024.0
	const gb = mb * 1024.0
	f := float64(bytes)
	switch {
	case f >= gb:
		return fmt.Sprintf("%.2f GB", f/gb)
	case f >= mb:
		return fmt.Sprintf("%.0f MB", f/mb)
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

// PartPath is the temporary file used while downloading.
func PartPath(destination string) string {
	name := filepath.Base(destination)
	if name == "" || name == "." || name == "/" {
		name = "model.gguf"
	}
	return filepath.Join(filepath.Dir(destination), name+".part")
}

// CurlArgs builds the arguments for the bundled `curl.exe` downloader.
// Windows 11 ships curl.exe, which supports resuming (-C -), redirects and
// retries, so no TLS stack has to be linked for a one-time model fetch.
func CurlArgs(url, part string) []string {
	return []string{
		"-L", "--fail", "--retry", "3", "--retry-delay", "2",
		"--connect-timeout", "30", "--silent", "--show-error",
		"-C", "-", "-o", part, url,
	}
}

// DownloadProgress derives download progress from the size of the .part file.
type DownloadProgress struct {
	Downloaded int64 // bytes already written
	Total      int64 // expected size
}

// NewDownloadProgress builds a progress reading, clamping to the total.
func NewDownloadProgress(downloaded, total int64) DownloadProgress {
	if downloaded > total {
		downloaded = total
	}
	return DownloadProgress{Downloaded: downloaded, Total: total}
}

// Fraction in 0.0..=1.0.
func (p DownloadProgress) Fraction() float64 {
	if p.Total == 0 {
		return 0
	}
	f := float64(p.Downloaded) / float64(p.Total)
	if f > 1 {
		f = 1
	}
	return f
}

// Label renders "42% · 480 MB / 1.06 GB".
func (p DownloadProgress) Label() string {
	return fmt.Sprintf("%.0f%% · %s / %s", p.Fraction()*100, HumanSize(p.Downloaded), HumanSize(p.Total))
}
