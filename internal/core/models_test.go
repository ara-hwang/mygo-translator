package core

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestCatalogueEntriesAreConsistent(t *testing.T) {
	if _, ok := ModelByID(DefaultModelID); !ok {
		t.Fatal("default id missing")
	}
	if !RecommendedModel().Recommended {
		t.Fatal("recommended flag wrong")
	}
	for _, option := range Catalog {
		if !strings.HasSuffix(option.File, ".gguf") {
			t.Fatalf("%s must be gguf", option.File)
		}
		if option.SizeBytes <= 100_000_000 {
			t.Fatalf("%s suspicious size", option.ID)
		}
		if !strings.Contains(option.DownloadURL("https://huggingface.co"), option.Repo) {
			t.Fatalf("url for %s", option.ID)
		}
		if option.Note == "" {
			t.Fatalf("note for %s", option.ID)
		}
		if option.Quantization() == "" {
			t.Fatalf("quantization for %s (%s)", option.ID, option.File)
		}
		if option.Kind() == ModelKindUnknown {
			t.Fatalf("kind for %s (%s)", option.ID, option.File)
		}
		if option.Spec.Summary == "" || option.Spec.Memory == "" || option.Spec.VRAM == "" || option.Spec.Device == "" || option.Spec.Parameters == "" || option.Spec.Context == "" {
			t.Fatalf("incomplete spec for %s: %+v", option.ID, option.Spec)
		}
		items := option.SpecItems()
		if len(items) != 6 {
			t.Fatalf("spec items for %s = %d, want 6", option.ID, len(items))
		}
		for _, item := range items {
			if item.Label == "" || item.Value == "" {
				t.Fatalf("empty spec item for %s: %+v", option.ID, item)
			}
		}
	}
}

func TestModelSpecColumnsAdaptsToWindowWidth(t *testing.T) {
	if got := ModelSpecColumns(700); got != 1 {
		t.Fatalf("700px columns = %d, want 1", got)
	}
	if got := ModelSpecColumns(819); got != 1 {
		t.Fatalf("819px columns = %d, want 1", got)
	}
	if got := ModelSpecColumns(820); got != 2 {
		t.Fatalf("820px columns = %d, want 2", got)
	}
	if got := ModelSpecColumns(920); got != 2 {
		t.Fatalf("920px columns = %d, want 2", got)
	}
	if got := ModelSpecColumns(1060); got != 3 {
		t.Fatalf("1060px columns = %d, want 3", got)
	}
}

func TestCatalogueListsHyMT3FirstAndIncludesIndexTranslateAndHyMT2(t *testing.T) {
	if !strings.HasPrefix(Catalog[0].Family, "Hy-MT3") || !Catalog[0].Recommended {
		t.Fatalf("first entry = %+v", Catalog[0])
	}
	seen := map[string]bool{}
	recommended := 0
	for _, option := range Catalog {
		if seen[option.ID] {
			t.Fatalf("duplicate id %s", option.ID)
		}
		seen[option.ID] = true
		if option.Recommended {
			recommended++
		}
		wantRepo := "tencent/" + option.Family + "-GGUF"
		if option.Kind() == ModelKindIndexTranslate {
			wantRepo = "IndexTeam/" + option.Family + "-GGUF"
		}
		if option.Repo != wantRepo {
			t.Fatalf("%s repo %s does not match expected %s", option.ID, option.Repo, wantRepo)
		}
	}
	if recommended != 1 {
		t.Fatalf("recommended entries = %d", recommended)
	}
	for _, id := range []string{
		"hy-mt3-1.8b-q4-k-m", "hy-mt3-1.8b-q8-0", "hy-mt3-7b-q4-k-m", "hy-mt3-7b-q8-0",
		"index-translate-2b-q4-k-m", "index-translate-2b-q8-0", "index-translate-9b-q4-k-m", "index-translate-9b-q8-0",
		"hy-mt2-1.8b-q4-k-m", "hy-mt2-7b-q8-0",
	} {
		if !seen[id] {
			t.Fatalf("missing %s", id)
		}
	}
	idx, ok := ModelByID("index-translate-2b-q4-k-m")
	if !ok || idx.Quantization() != "Q4_K_M" || !idx.Kind().DisableThinking() {
		t.Fatalf("index-translate entry = %+v quant=%q", idx, idx.Quantization())
	}
}

func TestBuildsDownloadURLsForHuggingFaceAndMirrors(t *testing.T) {
	option := RecommendedModel()
	if got := option.DownloadURL("https://huggingface.co/"); got !=
		"https://huggingface.co/tencent/Hy-MT3-1.8B-GGUF/resolve/main/Hy-MT3-1.8B-Q4_K_M.gguf?download=true" {
		t.Fatalf("url = %s", got)
	}
	if got := option.DownloadURL("https://hf-mirror.com"); got !=
		"https://hf-mirror.com/tencent/Hy-MT3-1.8B-GGUF/resolve/main/Hy-MT3-1.8B-Q4_K_M.gguf?download=true" {
		t.Fatalf("mirror url = %s", got)
	}
}

func TestFormatsSizes(t *testing.T) {
	if HumanSize(1_133_080_448) != "1.06 GB" {
		t.Fatal("gb format wrong")
	}
	if HumanSize(5*1024*1024) != "5 MB" {
		t.Fatal("mb format wrong")
	}
	if HumanSize(999) != "999 B" {
		t.Fatal("b format wrong")
	}
}

func TestCurlArgsResumeAndVerify(t *testing.T) {
	args := CurlArgs("https://example.com/model.gguf", "C:/models/model.gguf.part")
	hasResume := false
	for i := 0; i < len(args)-1; i++ {
		if args[i] == "-C" && args[i+1] == "-" {
			hasResume = true
		}
	}
	if !hasResume {
		t.Fatal("missing -C -")
	}
	found := false
	for _, arg := range args {
		if arg == "--fail" {
			found = true
		}
	}
	if !found {
		t.Fatal("missing --fail")
	}
	if args[len(args)-1] != "https://example.com/model.gguf" {
		t.Fatal("url must be last")
	}
	for i := 0; i < len(args)-1; i++ {
		if args[i] == "-o" && args[i+1] != "C:/models/model.gguf.part" {
			t.Fatal("-o target wrong")
		}
	}
}

func TestPartPathKeepsTheModelName(t *testing.T) {
	dst := filepath.Join("tmp", "Hy-MT2-1.8B-Q4_K_M.gguf")
	if got := PartPath(dst); got != dst+".part" {
		t.Fatalf("part = %s", got)
	}
}

func TestProgressIsClampedAndReadable(t *testing.T) {
	p := NewDownloadProgress(512, 1024)
	if p.Fraction() != 0.5 || !strings.Contains(p.Label(), "50%") {
		t.Fatalf("p = %v %s", p.Fraction(), p.Label())
	}
	over := NewDownloadProgress(4096, 1024)
	if over.Fraction() != 1.0 {
		t.Fatal("over must clamp to 1.0")
	}
	if NewDownloadProgress(0, 0).Fraction() != 0 {
		t.Fatal("zero total must be 0")
	}
}

func TestRecognizesGgufFilesCaseInsensitively(t *testing.T) {
	if !IsModelFile("a.GGUF") {
		t.Fatal("upper gguf rejected")
	}
	if IsModelFile("a.part") {
		t.Fatal("part accepted")
	}
}
