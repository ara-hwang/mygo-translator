package core

import "testing"

func TestLanguagesHasNoDuplicates(t *testing.T) {
	seen := map[string]bool{}
	englishNames := map[string]bool{}
	pickerNames := map[string]bool{}
	for _, l := range Languages {
		if seen[l.Code] {
			t.Fatalf("duplicate code %q", l.Code)
		}
		if englishNames[l.NameEn] || pickerNames[l.NameKo] {
			t.Fatalf("duplicate name %q", l.NameEn)
		}
		if l.NameEn == "" || l.NameKo == "" || l.NameZh == "" {
			t.Fatalf("empty names for %q", l.Code)
		}
		seen[l.Code], englishNames[l.NameEn], pickerNames[l.NameKo] = true, true, true
	}
}

func TestLanguagesCoverModelCard(t *testing.T) {
	if len(Languages) != 102 {
		t.Fatalf("want 102 languages, got %d", len(Languages))
	}
	for _, code := range []string{
		"zh", "en", "fr", "pt", "es", "ja", "tr", "ru", "ar", "ko", "th", "it", "de", "vi",
		"ms", "id", "tl", "hi", "zh-Hant", "pl", "cs", "nl", "km", "my", "fa", "gu", "ur",
		"te", "mr", "he", "bn", "ta", "uk", "bo", "kk", "mn", "ug", "yue",
		"el", "ro", "hu", "bg", "sr", "hr", "sk", "sl", "sq", "mk", "be",
		"lt", "lv", "et", "fi", "sv", "da", "nb", "nn", "is", "ga", "gd",
		"cy", "ca", "gl", "eu", "af", "lb", "mt", "eo", "yi", "hy", "ka",
		"az", "uz", "ky", "tk", "tg", "tt", "ba", "ku", "ckb", "ps", "ne",
		"si", "pa", "sd", "as", "or", "kn", "ml", "sa", "lo", "jv", "su",
		"ceb", "war", "sw", "am", "so", "mg", "ht", "kk-Cyrl", "mn-Cyrl",
	} {
		if _, ok := ByCode(code); !ok {
			t.Fatalf("missing %q", code)
		}
	}
}

func TestChineseScriptLanguages(t *testing.T) {
	for _, code := range []string{"zh", "zh-Hant", "yue"} {
		if l, _ := ByCode(code); !l.IsChinese() {
			t.Fatalf("%s should be Chinese script", code)
		}
	}
	for _, code := range []string{"ja", "ko"} {
		if l, _ := ByCode(code); l.IsChinese() {
			t.Fatalf("%s should not be Chinese script", code)
		}
	}
}

func TestDetectCommonScripts(t *testing.T) {
	cases := map[string]string{
		"안녕하세요":              "ko",
		"こんにちは":              "ja",
		"今天天气真好":             "zh",
		"Привет":             "ru",
		"Слава Україні":      "uk",
		"Сәлеметсіз бе":      "kk",
		"Түвшин өөрчлөгдлөө": "mn",
		"שלום עולם":          "he",
		"مرحبا بالعالم":      "ar",
		"چه خبر":             "fa",
		"تم کیسے ہو":         "ur",
		"سالام سىزگە":        "ug",
		"नमस्ते दुनिया":      "hi",
		"নমস্কার":            "bn",
		"வணக்கம்":            "ta",
		"నమస్కారం":           "te",
		"નમસ્તે":             "gu",
		"สวัสดีครับ":         "th",
		"မင်္ဂလာပါ":          "my",
		"សួស្តី":             "km",
		"བཀྲ་ཤིས་བདེ་ལེགས།":  "bo",
	}
	for text, want := range cases {
		if l, ok := Detect(text); !ok || l.Code != want {
			t.Fatalf("Detect(%q) = %v ok=%v, want %s", text, l, ok, want)
		}
	}
	for _, text := range []string{"Hello there", "12345", "Hello world Привет"} {
		if _, ok := Detect(text); ok {
			t.Fatalf("Detect(%q) should fail", text)
		}
	}
}

func TestDetectMixedLatinKeepsScriptLanguages(t *testing.T) {
	// Another detectable script must still win over an embedded Latin word,
	// while Latin-only text stays undetected.
	if l, ok := Detect("이것은 Hello World test 입니다"); !ok || l.Code != "ko" {
		t.Fatalf("hangul should beat latin: %v ok=%v", l, ok)
	}
}

func TestDetectDoesNotLetMinorityScriptOverrideSource(t *testing.T) {
	for _, text := range []string{
		"Please translate this English sentence for our catalog. The label contains の as a product symbol.",
		"Le café propose des pâtisseries et du thé dans notre boutique 京都.",
	} {
		if lang, ok := Detect(text); ok {
			t.Fatalf("Detect(%q) = %v; dominant Latin should stay undetected", text, lang)
		}
	}
	if lang, ok := Detect("안녕하세요 친구 여러분 の"); !ok || lang.Code != "ko" {
		t.Fatalf("minority kana overrode Korean: %v, %v", lang, ok)
	}
	if src, tgt, _, swapped := ResolveDirectionForModel(ModelKindHyMT2, "The label includes の for its logo.", "en", "ja"); src != "en" || tgt != "ja" || swapped {
		t.Fatalf("ResolveDirectionForModel = %s → %s, swapped=%t", src, tgt, swapped)
	}
}

func TestResolveDirectionKeepsChineseTargetForKanjiHeavyJapanese(t *testing.T) {
	const title = "全国高等学校野球選手権大会の歴史"
	src, tgt, detected, swapped := ResolveDirectionForModel(ModelKindHyMT2, title, "en", "zh")
	if src != "ja" || tgt != "zh" || !detected || swapped {
		t.Fatalf("ResolveDirectionForModel(%q) = %s → %s, detected=%t, swapped=%t; want ja → zh, detected and not swapped", title, src, tgt, detected, swapped)
	}
}

func TestResolveDirection(t *testing.T) {
	cases := []struct {
		name             string
		text             string
		source, target   string
		wantSrc, wantTgt string
		wantSwap         bool
	}{
		{"same as fallback", "안녕하세요", "ko", "en", "ko", "en", false},
		{"detected other", "こんにちは", "ko", "en", "ja", "en", false},
		{"detected equals target", "今天天气真好", "ko", "zh", "zh", "ko", true},
		{"detected Kazakh keeps Cyrillic target", "Сәлеметсіз бе", "ko", "kk-Cyrl", "kk", "kk-Cyrl", false},
		{"detected Mongolian keeps Cyrillic target", "Түвшин өөрчлөгдлөө", "ko", "mn-Cyrl", "mn", "mn-Cyrl", false},
		{"detected Kazakh matches legacy target", "Сәлеметсіз бе", "ko", "kk", "kk", "ko", true},
		{"Russian to Cyrillic Kazakh", "Привет", "ko", "kk-Cyrl", "ru", "kk-Cyrl", false},
		{"Cyrillic Kazakh to Cyrillic Mongolian", "Сәлеметсіз бе", "ko", "mn-Cyrl", "kk", "mn-Cyrl", false},
		{"undetected", "Hello world", "ko", "en", "ko", "en", false},
		{"empty", "", "ko", "en", "ko", "en", false},
	}
	for _, tc := range cases {
		src, tgt, swapped := ResolveDirection(tc.text, tc.source, tc.target)
		if src != tc.wantSrc || tgt != tc.wantTgt || swapped != tc.wantSwap {
			t.Fatalf("%s: got (%s, %s, %v), want (%s, %s, %v)",
				tc.name, src, tgt, swapped, tc.wantSrc, tc.wantTgt, tc.wantSwap)
		}
	}
}

func TestResolveDirectionKeepsCyrillicTarget(t *testing.T) {
	for _, tc := range []struct {
		name, text, source, target string
	}{
		{"Kyrgyz to Cyrillic Mongolian", "Күн", "ko", "mn-Cyrl"},
		{"Tatar to Cyrillic Kazakh", "Сәлам", "ko", "kk-Cyrl"},
		{"Kazakh variants", "Сәлеметсіз бе", "kk", "kk-Cyrl"},
		{"Mongolian variants", "Түвшин өөрчлөгдлөө", "mn", "mn-Cyrl"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src, tgt := tc.source, tc.target
			for attempt := 1; attempt <= 2; attempt++ {
				var swapped bool
				src, tgt, swapped = ResolveDirection(tc.text, src, tgt)
				if tgt != tc.target || swapped {
					t.Errorf("attempt %d: got (%s, %s, %v), want target %s without a swap", attempt, src, tgt, swapped, tc.target)
				}
			}
		})
	}
}

func TestLanguagesForModelAndClamp(t *testing.T) {
	if got := len(LanguagesForModel(ModelKindHyMT2)); got != HyMT2LanguageCount {
		t.Fatalf("Hy-MT2 count = %d, want %d", got, HyMT2LanguageCount)
	}
	if got := len(LanguagesForModel(ModelKindHyMT3)); got != len(Languages) {
		t.Fatalf("Hy-MT3 count = %d, want %d", got, len(Languages))
	}
	if got := len(LanguagesForModel(ModelKindIndexTranslate)); got != len(Languages)-3 {
		t.Fatalf("Index-Translate count = %d, want %d", got, len(Languages)-3)
	}
	for _, code := range []string{"zh-Hant", "sa", "war"} {
		if ModelSupportsLanguage(ModelKindIndexTranslate, code) {
			t.Fatalf("Index-Translate must not claim unsupported language %q", code)
		}
	}
	if ModelSupportsLanguage(ModelKindHyMT2, "el") || ModelSupportsLanguage(ModelKindHyMT2, "mn-Cyrl") {
		t.Fatal("Hy-MT2 must not claim Hy-MT3-only languages")
	}
	if !ModelSupportsLanguage(ModelKindHyMT2, "ko") || !ModelSupportsLanguage(ModelKindHyMT2, "en") {
		t.Fatal("Hy-MT2 must support core languages")
	}
	src, tgt, changed := ClampLanguagesForModel(ModelKindIndexTranslate, "zh-Hant", "sa")
	if !changed || src != "ko" || tgt != "en" {
		t.Fatalf("Index-Translate clamped = (%q, %q, %v), want (ko, en, true)", src, tgt, changed)
	}
	src, tgt, changed = ClampLanguagesForModel(ModelKindHyMT2, "el", "mn-Cyrl")
	if !changed || src != "ko" || tgt != "en" {
		t.Fatalf("clamped = (%q, %q, %v), want (ko, en, true)", src, tgt, changed)
	}
	src, tgt, changed = ClampLanguagesForModel(ModelKindHyMT2, "en", "el")
	if !changed || src != "en" || tgt != "ko" {
		t.Fatalf("clamped target collision = (%q, %q, %v), want (en, ko, true)", src, tgt, changed)
	}
}
