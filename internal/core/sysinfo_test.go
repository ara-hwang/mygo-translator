package core

import (
	"strings"
	"testing"
)

func TestDetectSystemSpecsReturnsRAMAndDisk(t *testing.T) {
	specs := DetectSystemSpecs(t.TempDir())
	if specs.TotalRAMBytes == 0 {
		t.Fatal("expected TotalRAMBytes > 0")
	}
	if specs.FreeDiskBytes == 0 {
		t.Fatal("expected FreeDiskBytes > 0")
	}
	if summary := specs.Summary(); !strings.Contains(summary, "내 PC:") || !strings.Contains(summary, "RAM ") {
		t.Fatalf("unexpected summary: %q", summary)
	}
}

func TestSystemSpecsSummaryFormatsVariants(t *testing.T) {
	if got := (SystemSpecs{}).Summary(); got != "" {
		t.Fatalf("empty specs summary = %q, want empty", got)
	}
	withGPU := SystemSpecs{
		TotalRAMBytes: 32 * giB,
		VRAMBytes:     12 * giB,
		VRAMDetected:  true,
		FreeDiskBytes: 120 * giB,
	}
	got := withGPU.Summary()
	if !strings.Contains(got, "RAM 32 GB") || !strings.Contains(got, "VRAM 12 GB") || !strings.Contains(got, "디스크 여유") {
		t.Fatalf("withGPU summary = %q", got)
	}
	noGPU := SystemSpecs{
		TotalRAMBytes: 16 * giB,
		VRAMDetected:  true,
		FreeDiskBytes: 50 * giB,
	}
	if got := noGPU.Summary(); !strings.Contains(got, "전용 GPU 없음") {
		t.Fatalf("noGPU summary = %q", got)
	}
}

func TestSpecItemsForEvaluatesRAMVRAMAndDisk(t *testing.T) {
	small, ok := ModelByID("hy-mt3-1.8b-q4-k-m")
	if !ok {
		t.Fatal("missing hy-mt3-1.8b-q4-k-m")
	}
	large, ok := ModelByID("index-translate-9b-q8-0")
	if !ok {
		t.Fatal("missing index-translate-9b-q8-0")
	}

	// 16 GB PC (reporting 15.8 GiB usable), no dedicated GPU, 4 GB free disk.
	pc := SystemSpecs{
		TotalRAMBytes: 158 * giB / 10,
		VRAMBytes:     0,
		VRAMDetected:  true,
		FreeDiskBytes: 4 * giB,
	}

	smallItems := small.SpecItemsFor(pc, false)
	if smallItems[0].Fit != FitGood || smallItems[0].FitLabel != "충분" {
		t.Fatalf("small RAM fit = %+v, want FitGood 충분", smallItems[0])
	}
	if smallItems[1].Fit != FitTight || smallItems[1].FitLabel != "CPU 가능" {
		t.Fatalf("small VRAM fit = %+v, want FitTight CPU 가능", smallItems[1])
	}
	if smallItems[4].Fit != FitGood || smallItems[4].FitLabel != "충분" {
		t.Fatalf("small Disk fit = %+v, want FitGood 충분", smallItems[4])
	}

	// 9B Q8_0 requires 16 GB min / 24 GB rec RAM (so 15.8 GiB meets min via 5% tolerance -> 가능),
	// 12 GB VRAM (no GPU -> 부족), and ~9.1 GB disk (4 GB free -> 부족).
	largeItems := large.SpecItemsFor(pc, false)
	if largeItems[0].Fit != FitTight || largeItems[0].FitLabel != "가능" {
		t.Fatalf("large RAM fit = %+v, want FitTight 가능", largeItems[0])
	}
	if largeItems[1].Fit != FitLow || largeItems[1].FitLabel != "부족" {
		t.Fatalf("large VRAM fit = %+v, want FitLow 부족", largeItems[1])
	}
	if largeItems[4].Fit != FitLow || largeItems[4].FitLabel != "부족" {
		t.Fatalf("large Disk fit = %+v, want FitLow 부족", largeItems[4])
	}

	// When already installed, disk badge shows 설치됨 even if free space is smaller.
	largeInstalled := large.SpecItemsFor(pc, true)
	if largeInstalled[4].Fit != FitGood || largeInstalled[4].FitLabel != "설치됨" {
		t.Fatalf("installed Disk fit = %+v, want FitGood 설치됨", largeInstalled[4])
	}

	// Low-RAM PC (2 GB) -> 부족 on small model; high-end GPU PC (32 GB RAM, 16 GB VRAM) -> 충분 on large model.
	lowPC := SystemSpecs{TotalRAMBytes: 2 * giB, VRAMDetected: false}
	if got := small.SpecItemsFor(lowPC, false); got[0].Fit != FitLow || got[0].FitLabel != "부족" || got[1].Fit != FitUnknown {
		t.Fatalf("lowPC small = RAM:%+v VRAM:%+v", got[0], got[1])
	}
	highPC := SystemSpecs{TotalRAMBytes: 32 * giB, VRAMBytes: 16 * giB, VRAMDetected: true, GPUName: "RTX 4080", FreeDiskBytes: 100 * giB}
	if got := large.SpecItemsFor(highPC, false); got[0].Fit != FitGood || got[1].Fit != FitGood || got[4].Fit != FitGood {
		t.Fatalf("highPC large = RAM:%+v VRAM:%+v Disk:%+v", got[0], got[1], got[4])
	}
	// Full disk (0 bytes free, detected) must report 부족 rather than unknown.
	fullDiskPC := SystemSpecs{TotalRAMBytes: 16 * giB, FreeDiskBytes: 0, FreeDiskDetected: true}
	if got := small.SpecItemsFor(fullDiskPC, false); got[4].Fit != FitLow || got[4].FitLabel != "부족" {
		t.Fatalf("fullDiskPC Disk fit = %+v, want FitLow 부족", got[4])
	}
	if got := fullDiskPC.Summary(); !strings.Contains(got, "디스크 여유 0 B") {
		t.Fatalf("fullDiskPC summary = %q", got)
	}
}

func TestCatalogSpecNumericThresholdsPopulated(t *testing.T) {
	for _, option := range Catalog {
		if option.Spec.MinRAMGB <= 0 || option.Spec.RecRAMGB < option.Spec.MinRAMGB || option.Spec.RecVRAMGB <= 0 {
			t.Fatalf("model %s has invalid spec thresholds: %+v", option.ID, option.Spec)
		}
	}
}

func TestRecommendedServerTuning(t *testing.T) {
	cases := []struct {
		name      string
		specs     SystemSpecs
		numCPU    int
		wantTh    int
		wantLayer int
	}{
		{"cpu only 4 cores", SystemSpecs{VRAMDetected: true, VRAMBytes: 0}, 4, 4, 0},
		{"low vram stays cpu", SystemSpecs{VRAMDetected: true, VRAMBytes: 1 * giB}, 16, 8, 0},
		{"dedicated gpu 8gb", SystemSpecs{VRAMDetected: true, VRAMBytes: 8 * giB}, 12, 8, -1},
		{"single core clamps to 2", SystemSpecs{}, 1, 2, 0},
	}
	for _, tc := range cases {
		th, ngl := RecommendedServerTuning(tc.specs, tc.numCPU)
		if th != tc.wantTh || ngl != tc.wantLayer {
			t.Errorf("%s: got (%d, %d), want (%d, %d)", tc.name, th, ngl, tc.wantTh, tc.wantLayer)
		}
	}
}
