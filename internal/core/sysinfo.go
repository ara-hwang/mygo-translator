package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const giB = 1024 * 1024 * 1024

// SystemSpecs describes the local PC's hardware capacity used to compare
// against catalog model requirements. Zero byte counts mean unavailable.
type SystemSpecs struct {
	TotalRAMBytes    uint64
	VRAMBytes        uint64
	VRAMDetected     bool
	GPUName          string
	FreeDiskBytes    uint64
	FreeDiskDetected bool
}

// DetectSystemSpecs queries the current machine's RAM, dedicated GPU VRAM,
// and free disk space on the volume containing modelsDir.
func DetectSystemSpecs(modelsDir string) SystemSpecs {
	return detectSystemSpecs(modelsDir)
}

// DetectFreeDiskBytes queries available free disk space on the volume
// containing modelsDir without re-querying RAM or GPU hardware.
// ok is false only when the OS query fails; a full disk returns (0, true).
func DetectFreeDiskBytes(modelsDir string) (uint64, bool) {
	return detectFreeDiskBytes(modelsDir)
}

// Summary returns a concise Korean summary of detected local hardware,
// or an empty string if nothing was detected.
func (s SystemSpecs) Summary() string {
	var parts []string
	if s.TotalRAMBytes > 0 {
		parts = append(parts, "RAM "+formatGiB(s.TotalRAMBytes))
	}
	if s.VRAMDetected {
		if s.VRAMBytes > 0 {
			parts = append(parts, "VRAM "+formatGiB(s.VRAMBytes))
		} else {
			parts = append(parts, "전용 GPU 없음")
		}
	}
	if s.FreeDiskDetected || s.FreeDiskBytes > 0 {
		parts = append(parts, "디스크 여유 "+HumanSize(int64(s.FreeDiskBytes)))
	}
	if len(parts) == 0 {
		return ""
	}
	return "내 PC: " + strings.Join(parts, " · ")
}

// RecommendedServerTuning returns recommended llama-server CPU thread and GPU
// layer settings for this PC. Dedicated GPUs with at least 2 GiB VRAM use auto
// GPU offload (-1); otherwise CPU-only (0) is selected.
func RecommendedServerTuning(specs SystemSpecs, numCPU int) (threads int, gpuLayers int) {
	threads = numCPU
	if threads <= 0 {
		threads = DefaultThreads()
	}
	if threads > 8 {
		threads = 8
	}
	if threads < 2 {
		threads = 2
	}
	if specs.VRAMDetected && specs.VRAMBytes >= 2*giB {
		gpuLayers = -1
	}
	return threads, gpuLayers
}

func formatGiB(bytes uint64) string {
	gb := float64(bytes) / float64(giB)
	if gb >= 10 {
		return fmt.Sprintf("%.0f GB", gb)
	}
	return fmt.Sprintf("%.1f GB", gb)
}

// meetsGiB reports whether available bytes satisfy a GiB requirement,
// allowing a 5% margin for hardware-reserved memory on Windows PCs.
func meetsGiB(availBytes uint64, requiredGiB int) bool {
	if requiredGiB <= 0 {
		return true
	}
	threshold := uint64(requiredGiB) * giB * 95 / 100
	return availBytes >= threshold
}

func existingParentDir(dir string) string {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		if wd, err := os.Getwd(); err == nil {
			return wd
		}
		return ""
	}
	cur := filepath.Clean(dir)
	for {
		if info, err := os.Stat(cur); err == nil && info.IsDir() {
			return cur
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return cur
		}
		cur = parent
	}
}
