package core

import "testing"

func TestResolveAutoSource(t *testing.T) {
	for _, tc := range []struct {
		name, text, source, target string
		language                   string
		detected, needsSelection   bool
	}{
		{"detected script", "こんにちは", "en", "ko", "ja", true, false},
		{"English with English fallback", "Hello there", "en", "ko", "en", false, false},
		{"Latin text into a non-Latin target", "Hello there", "ko", "ja", "", false, false},
		{"Latin text may already be the target", "Hello there", "ko", "en", "", false, true},
		{"unrecognized script", "Καλημέρα", "en", "ko", "", false, true},
		{"no letters", "1234", "en", "ko", "", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := ResolveAutoSource(ModelKindUnknown, tc.text, tc.source, tc.target)
			if got.Language.Code != tc.language || got.Detected != tc.detected || got.NeedsSelection != tc.needsSelection {
				t.Fatalf("got %+v", got)
			}
		})
	}
}

func TestLatinScriptCodesExist(t *testing.T) {
	for code := range latinScript {
		if _, ok := ByCode(code); !ok {
			t.Errorf("unknown language code %q", code)
		}
	}
}
