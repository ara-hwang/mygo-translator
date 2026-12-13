package core

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// RuntimeReleaseTag is the pinned official llama.cpp release version installed
// by both the in-app downloader and scripts/setup-runtime.ps1.
const (
	RuntimeReleaseTag     = "b12973"
	RuntimeReleaseBaseURL = "https://github.com/ggml-org/llama.cpp/releases/download/" + RuntimeReleaseTag
	RuntimeReleasePageURL = "https://github.com/ggml-org/llama.cpp/releases/tag/" + RuntimeReleaseTag

	maxRuntimeExtractBytes = 2 << 30 // 2 GiB safety cap across all extracted binaries
)

// RuntimeVariantID identifies a pinned Windows x64 llama.cpp backend build.
type RuntimeVariantID string

const (
	RuntimeVariantCPU    RuntimeVariantID = "cpu"
	RuntimeVariantCUDA   RuntimeVariantID = "cuda"
	RuntimeVariantVulkan RuntimeVariantID = "vulkan"
	RuntimeVariantHIP    RuntimeVariantID = "hip"
)

// RuntimeAsset is one pinned release ZIP and its expected uppercase SHA-256 hex digest.
type RuntimeAsset struct {
	Name   string
	SHA256 string
}

// RuntimeVariant describes one selectable Windows x64 llama.cpp runtime build.
type RuntimeVariant struct {
	ID          RuntimeVariantID
	Label       string
	Description string
	Assets      []RuntimeAsset
}

// RuntimeVariants lists the pinned Windows x64 builds matching scripts/setup-runtime.ps1.
var RuntimeVariants = []RuntimeVariant{
	{
		ID:          RuntimeVariantCPU,
		Label:       "CPU (기본)",
		Description: "모든 Windows 64비트 PC에서 동작 · GPU 없이도 바로 사용 가능",
		Assets: []RuntimeAsset{
			{
				Name:   "llama-b12973-bin-win-cpu-x64.zip",
				SHA256: "617E10F8D9AD0029660FA2507C330E2141F98FB29C8712AF6F4E4AF7A2B3785F",
			},
		},
	},
	{
		ID:          RuntimeVariantCUDA,
		Label:       "NVIDIA GPU (CUDA 12.4)",
		Description: "NVIDIA GeForce · RTX 가속 · 엔진과 CUDA 12.4 DLL 2개 ZIP 자동 설치",
		Assets: []RuntimeAsset{
			{
				Name:   "llama-b12973-bin-win-cuda-12.4-x64.zip",
				SHA256: "A66111DF88E53AEF4CFB17309BE34B5F368B8A072168EFBF8764B49A7DFF7AA2",
			},
			{
				Name:   "cudart-llama-bin-win-cuda-12.4-x64.zip",
				SHA256: "8C79A9B226DE4B3CACFD1F83D24F962D0773BE79F1E7B75C6AF4DED7E32AE1D6",
			},
		},
	},
	{
		ID:          RuntimeVariantVulkan,
		Label:       "Vulkan GPU (AMD · Intel · NVIDIA)",
		Description: "별도 CUDA 드라이버 없이 다양한 GPU에서 범용 가속",
		Assets: []RuntimeAsset{
			{
				Name:   "llama-b12973-bin-win-vulkan-x64.zip",
				SHA256: "773341304D3CEC928B746586ECC2D7D08A8A03E12DBAEF13BC01B5353B1DE87E",
			},
		},
	},
	{
		ID:          RuntimeVariantHIP,
		Label:       "AMD GPU (ROCm)",
		Description: "ROCm 지원 AMD Radeon GPU 전용 빌드",
		Assets: []RuntimeAsset{
			{
				Name:   "llama-b12973-bin-win-rocm-10.0-x64.zip",
				SHA256: "4DD0D9D7F11D464C2F27D43A21428A2D4D381AA3DEF3DBD7C69359F9A3A0B924",
			},
		},
	},
}

// RuntimeVariantByID returns the matching runtime variant from RuntimeVariants.
func RuntimeVariantByID(id RuntimeVariantID) (RuntimeVariant, bool) {
	for _, v := range RuntimeVariants {
		if v.ID == id {
			return v, true
		}
	}
	return RuntimeVariant{}, false
}

// RuntimeAutoDownloadSupported reports whether the current OS/arch matches the
// pinned Windows x64 runtime ZIPs.
func RuntimeAutoDownloadSupported() bool {
	return runtime.GOOS == "windows" && runtime.GOARCH == "amd64"
}

// RecommendedRuntimeVariant chooses the safest default runtime variant for the
// detected hardware: NVIDIA dedicated GPUs with >=2 GiB VRAM use CUDA, other
// dedicated GPUs with >=2 GiB VRAM use Vulkan, and all other PCs use CPU.
func RecommendedRuntimeVariant(specs SystemSpecs) RuntimeVariantID {
	if !specs.VRAMDetected || specs.VRAMBytes < 2*giB {
		return RuntimeVariantCPU
	}
	gpu := strings.ToLower(strings.TrimSpace(specs.GPUName))
	if gpu == "" {
		return RuntimeVariantCPU
	}
	for _, token := range []string{"nvidia", "geforce", "rtx", "gtx", "quadro", "tesla"} {
		if strings.Contains(gpu, token) {
			return RuntimeVariantCUDA
		}
	}
	return RuntimeVariantVulkan
}

// RuntimeInstallPhase describes the active stage of an in-app runtime install.
type RuntimeInstallPhase int

const (
	RuntimePhaseDownloading RuntimeInstallPhase = iota
	RuntimePhaseVerifying
	RuntimePhaseExtracting
)

// RuntimeInstallProgress reports progress across one or more release ZIPs.
type RuntimeInstallProgress struct {
	Phase      RuntimeInstallPhase
	AssetName  string
	AssetIndex int // 1-based
	AssetCount int
	Downloaded int64
	Total      int64
}

// Fraction returns overall installation progress in [0.0, 1.0].
func (p RuntimeInstallProgress) Fraction() float64 {
	count := p.AssetCount
	if count <= 0 {
		count = 1
	}
	idx := p.AssetIndex
	if idx < 1 {
		idx = 1
	}
	if idx > count {
		idx = count
	}
	switch p.Phase {
	case RuntimePhaseExtracting:
		return 1.0
	case RuntimePhaseVerifying:
		return float64(idx) / float64(count)
	default:
		var part float64
		if p.Total > 0 {
			part = float64(p.Downloaded) / float64(p.Total)
			if part > 1 {
				part = 1
			}
			if part < 0 {
				part = 0
			}
		}
		return (float64(idx-1) + part) / float64(count)
	}
}

// Label renders a human-readable Korean status line for the progress bar.
func (p RuntimeInstallProgress) Label() string {
	prefix := ""
	if p.AssetCount > 1 && p.AssetIndex > 0 {
		prefix = fmt.Sprintf("[%d/%d] ", p.AssetIndex, p.AssetCount)
	}
	switch p.Phase {
	case RuntimePhaseVerifying:
		return fmt.Sprintf("%s%s · SHA-256 무결성 검증 중…", prefix, p.AssetName)
	case RuntimePhaseExtracting:
		return "압축 해제 및 런타임 설치 중…"
	default:
		if p.Total > 0 {
			pct := float64(p.Downloaded) / float64(p.Total) * 100
			if pct > 100 {
				pct = 100
			}
			return fmt.Sprintf("%s%s · %.0f%% · %s / %s", prefix, p.AssetName, pct, HumanSize(p.Downloaded), HumanSize(p.Total))
		}
		return fmt.Sprintf("%s%s · %s 다운로드 중…", prefix, p.AssetName, HumanSize(p.Downloaded))
	}
}

// RuntimeInstallOptions customizes InstallRuntime for production and tests.
type RuntimeInstallOptions struct {
	BaseURL    string
	Client     *http.Client
	OnProgress func(RuntimeInstallProgress)
}

// InstallRuntime downloads all pinned ZIPs for variantID, verifies every ZIP's
// SHA-256 before extracting anything, extracts *.exe and *.dll files safely
// into a staging folder, and installs them into destDir.
// On any error or cancellation, destDir is left untouched unless installation
// had already passed all verification and extraction checks.
func InstallRuntime(ctx context.Context, variantID RuntimeVariantID, destDir string, opts RuntimeInstallOptions) (string, error) {
	variant, ok := RuntimeVariantByID(variantID)
	if !ok {
		return "", fmt.Errorf("알 수 없는 런타임 빌드입니다: %q", variantID)
	}
	return installRuntimeVariant(ctx, variant, destDir, opts)
}

func installRuntimeVariant(ctx context.Context, variant RuntimeVariant, destDir string, opts RuntimeInstallOptions) (string, error) {
	destDir = strings.TrimSpace(destDir)
	if destDir == "" {
		return "", errors.New("런타임 설치 경로가 비어 있습니다")
	}
	baseURL := strings.TrimRight(strings.TrimSpace(opts.BaseURL), "/")
	if baseURL == "" {
		baseURL = RuntimeReleaseBaseURL
	}
	client := opts.Client
	if client == nil {
		client = http.DefaultClient
	}
	emit := func(p RuntimeInstallProgress) {
		if opts.OnProgress != nil {
			opts.OnProgress(p)
		}
	}

	tempDir, err := createRuntimeStagingDir(destDir)
	if err != nil {
		return "", fmt.Errorf("임시 폴더를 만들지 못했습니다: %w", err)
	}
	defer os.RemoveAll(tempDir)

	// 1. Download and verify every ZIP before extracting anything.
	zipPaths := make([]string, 0, len(variant.Assets))
	assetCount := len(variant.Assets)
	for i, asset := range variant.Assets {
		zipPath := filepath.Join(tempDir, asset.Name)
		url := baseURL + "/" + asset.Name
		if err := downloadAndVerifyRuntimeAsset(ctx, client, url, zipPath, asset, i+1, assetCount, emit); err != nil {
			return "", err
		}
		zipPaths = append(zipPaths, zipPath)
	}

	// 2. Extract *.exe and *.dll from all verified ZIPs into staging.
	emit(RuntimeInstallProgress{
		Phase:      RuntimePhaseExtracting,
		AssetIndex: assetCount,
		AssetCount: assetCount,
	})
	extractDir := filepath.Join(tempDir, "extract")
	if err := os.MkdirAll(extractDir, 0o755); err != nil {
		return "", fmt.Errorf("압축 해제 폴더를 만들지 못했습니다: %w", err)
	}
	var totalExtracted int64
	extractedFiles := make(map[string]string) // lowercase name -> staged path
	serverName := ""
	for _, zipPath := range zipPaths {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if err := extractRuntimeZip(ctx, zipPath, extractDir, &totalExtracted, extractedFiles, &serverName); err != nil {
			return "", err
		}
	}
	if serverName == "" {
		return "", fmt.Errorf("다운로드한 압축 파일에서 %s를 찾지 못했습니다", ServerBinary())
	}

	// 3. Install verified binaries into destDir.
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", fmt.Errorf("런타임 폴더를 만들지 못했습니다: %w", err)
	}
	for _, stagedPath := range extractedFiles {
		name := filepath.Base(stagedPath)
		targetPath := filepath.Join(destDir, name)
		if err := installFileAtomic(stagedPath, targetPath); err != nil {
			return "", fmt.Errorf("런타임 파일을 설치하지 못했습니다(%s): %w", name, err)
		}
	}
	return filepath.Join(destDir, serverName), nil
}

func createRuntimeStagingDir(destDir string) (string, error) {
	parent := filepath.Dir(destDir)
	if parent != "" && parent != "." {
		if err := os.MkdirAll(parent, 0o755); err == nil {
			if dir, err := os.MkdirTemp(parent, "mygo-runtime-*"); err == nil {
				return dir, nil
			}
		}
	}
	return os.MkdirTemp("", "mygo-runtime-*")
}

func downloadAndVerifyRuntimeAsset(
	ctx context.Context,
	client *http.Client,
	url, zipPath string,
	asset RuntimeAsset,
	assetIndex, assetCount int,
	emit func(RuntimeInstallProgress),
) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("다운로드 요청을 만들지 못했습니다(%s): %w", asset.Name, err)
	}
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("%s 다운로드에 실패했습니다: %w", asset.Name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s 다운로드에 실패했습니다 (HTTP %d)", asset.Name, resp.StatusCode)
	}

	out, err := os.OpenFile(zipPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("임시 파일을 열지 못했습니다(%s): %w", asset.Name, err)
	}
	hasher := sha256.New()
	total := resp.ContentLength
	if total < 0 {
		total = 0
	}
	emit(RuntimeInstallProgress{
		Phase:      RuntimePhaseDownloading,
		AssetName:  asset.Name,
		AssetIndex: assetIndex,
		AssetCount: assetCount,
		Downloaded: 0,
		Total:      total,
	})

	buf := make([]byte, 256*1024)
	var written int64
	var lastEmit time.Time
	for {
		nn, readErr := resp.Body.Read(buf)
		if nn > 0 {
			if _, werr := out.Write(buf[:nn]); werr != nil {
				out.Close()
				return fmt.Errorf("임시 파일에 쓰지 못했습니다(%s): %w", asset.Name, werr)
			}
			_, _ = hasher.Write(buf[:nn])
			written += int64(nn)
			if time.Since(lastEmit) > 120*time.Millisecond {
				lastEmit = time.Now()
				emit(RuntimeInstallProgress{
					Phase:      RuntimePhaseDownloading,
					AssetName:  asset.Name,
					AssetIndex: assetIndex,
					AssetCount: assetCount,
					Downloaded: written,
					Total:      total,
				})
			}
		}
		if ctx.Err() != nil {
			out.Close()
			return ctx.Err()
		}
		if readErr != nil {
			if !errors.Is(readErr, io.EOF) {
				out.Close()
				return fmt.Errorf("%s 다운로드 중 오류가 발생했습니다: %w", asset.Name, readErr)
			}
			break
		}
	}
	if err := out.Close(); err != nil {
		return fmt.Errorf("임시 파일을 닫지 못했습니다(%s): %w", asset.Name, err)
	}

	emit(RuntimeInstallProgress{
		Phase:      RuntimePhaseVerifying,
		AssetName:  asset.Name,
		AssetIndex: assetIndex,
		AssetCount: assetCount,
		Downloaded: written,
		Total:      total,
	})
	actual := strings.ToUpper(hex.EncodeToString(hasher.Sum(nil)))
	expected := strings.ToUpper(strings.TrimSpace(asset.SHA256))
	if actual != expected {
		return fmt.Errorf("SHA-256 검증 실패 (%s): 예상 %s, 실제 %s. 설치를 중단했습니다", asset.Name, expected, actual)
	}
	return nil
}

func extractRuntimeZip(
	ctx context.Context,
	zipPath, extractDir string,
	totalExtracted *int64,
	extractedFiles map[string]string,
	serverName *string,
) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("압축 파일을 열지 못했습니다(%s): %w", filepath.Base(zipPath), err)
	}
	defer zr.Close()

	for _, f := range zr.File {
		if err := ctx.Err(); err != nil {
			return err
		}
		if f.FileInfo().IsDir() || !f.Mode().IsRegular() {
			continue
		}
		normalized := strings.ReplaceAll(f.Name, "\\", "/")
		if strings.HasPrefix(normalized, "/") || hasParentTraversal(normalized) {
			return fmt.Errorf("압축 파일에 안전하지 않은 경로가 포함되어 있습니다(%s)", f.Name)
		}
		base := filepath.Base(normalized)
		if base == "" || base == "." || base == ".." || strings.ContainsAny(base, `/\`) {
			continue
		}
		ext := strings.ToLower(filepath.Ext(base))
		if ext != ".exe" && ext != ".dll" {
			continue
		}
		remaining := maxRuntimeExtractBytes - *totalExtracted
		if remaining <= 0 {
			return errors.New("압축 해제 크기가 허용 한도를 초과해 설치를 중단했습니다")
		}
		rc, err := f.Open()
		if err != nil {
			return fmt.Errorf("압축 항목을 읽지 못했습니다(%s): %w", base, err)
		}
		dstPath := filepath.Join(extractDir, base)
		dst, err := os.OpenFile(dstPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o755)
		if err != nil {
			rc.Close()
			return fmt.Errorf("압축 해제 파일을 만들지 못했습니다(%s): %w", base, err)
		}
		n, copyErr := io.Copy(dst, io.LimitReader(rc, remaining+1))
		closeErr := errors.Join(dst.Close(), rc.Close())
		if copyErr != nil {
			return fmt.Errorf("압축 해제 중 오류가 발생했습니다(%s): %w", base, copyErr)
		}
		if closeErr != nil {
			return fmt.Errorf("압축 해제 파일을 저장하지 못했습니다(%s): %w", base, closeErr)
		}
		if n > remaining {
			return errors.New("압축 해제 크기가 허용 한도를 초과해 설치를 중단했습니다")
		}
		*totalExtracted += n
		extractedFiles[strings.ToLower(base)] = dstPath
		if strings.EqualFold(base, "llama-server.exe") || strings.EqualFold(base, ServerBinary()) {
			*serverName = base
		}
	}
	return nil
}

func installFileAtomic(srcPath, dstPath string) error {
	if err := os.Rename(srcPath, dstPath); err == nil {
		return nil
	}
	// Fallback when temp dir and destDir are on different volumes.
	src, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer src.Close()

	tmp, err := os.CreateTemp(filepath.Dir(dstPath), ".runtime-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if _, err := io.Copy(tmp, src); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, dstPath)
}

func hasParentTraversal(slashPath string) bool {
	for _, part := range strings.Split(slashPath, "/") {
		if part == ".." {
			return true
		}
	}
	return false
}
