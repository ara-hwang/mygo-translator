package core

import (
	"reflect"
	"strings"
	"testing"
)

func ja() Language { l, _ := ByCode("ja"); return l }

func TestExplanationPromptQuotesSourceAndTranslation(t *testing.T) {
	got := BuildExplanationPrompt("  わざわざ挟む\n", "굳이 끼워 넣는 ", ja(), ko())
	want := "Below are a Japanese source text and its Korean translation. Explain the key translation choices to a Korean reader, in Korean.\n" +
		"Write 2 to 4 bullet points. Each bullet starts with \"- \", quotes a source phrase and the translated phrase as \"source\" → \"translation\", " +
		"and then briefly explains why it was translated that way (nuance, idiom, tone, or words added or omitted).\n" +
		"Output only the bullet points.\n\n" +
		"[Source Text]\nわざわざ挟む\n\n[Translation]\n굳이 끼워 넣는"
	if got != want {
		t.Fatalf("prompt = %q, want %q", got, want)
	}
}

func TestExplanationDoesNotChangeTranslationPrompts(t *testing.T) {
	prompt := BuildPromptFromSettings(PromptSettings{Explain: true}, "안녕하세요", "en")
	if prompt != BuildPromptFromSettings(PromptSettings{}, "안녕하세요", "en") {
		t.Fatalf("explain changed the translation prompt: %q", prompt)
	}
}

func TestParseExplanationSplitsBullets(t *testing.T) {
	raw := "- \"わざわざ\" → \"굳이\": 불필요한 수고를 강조합니다.  \n" +
		"* \"挟む\" → \"끼워 넣는\"\n  서버 구성 맥락을 살렸습니다.\n\n" +
		"3) \"詳しい方\" → \"잘 아시는 분\"\n" +
		"• 커뮤니티 어조<|endoftext|>"
	want := []string{
		"\"わざわざ\" → \"굳이\": 불필요한 수고를 강조합니다.",
		"\"挟む\" → \"끼워 넣는\" 서버 구성 맥락을 살렸습니다.",
		"\"詳しい方\" → \"잘 아시는 분\"",
		"커뮤니티 어조",
	}
	if got := ParseExplanation(raw); !reflect.DeepEqual(got, want) {
		t.Fatalf("notes = %q, want %q", got, want)
	}
}

func TestParseExplanationKeepsUnmarkedTextAndCapsNotes(t *testing.T) {
	if got := ParseExplanation("마커 없는 설명입니다."); !reflect.DeepEqual(got, []string{"마커 없는 설명입니다."}) {
		t.Fatalf("notes = %q", got)
	}
	if got := ParseExplanation(" \n-   \n"); len(got) != 0 {
		t.Fatalf("empty bullets kept: %q", got)
	}
	if got := ParseExplanation(strings.Repeat("- 항목\n", 10)); len(got) != explanationMaxNotes {
		t.Fatalf("notes = %d, want %d", len(got), explanationMaxNotes)
	}
}

func TestCanExplainSkipsEmptyAndLongTexts(t *testing.T) {
	if ok, _ := CanExplain("원문", " "); ok {
		t.Fatal("empty translation explained")
	}
	if ok, reason := CanExplain(strings.Repeat("가", ExplanationSourceLimit+1), "번역"); ok || reason == "" {
		t.Fatalf("long source: ok=%v reason=%q", ok, reason)
	}
	if ok, reason := CanExplain(strings.Repeat("가", ExplanationSourceLimit), "번역"); !ok || reason != "" {
		t.Fatalf("limit source: ok=%v reason=%q", ok, reason)
	}
}

func TestExplanationStreamsThroughTheChatClient(t *testing.T) {
	server := sequenceServer(sseStep(
		`{"choices":[{"delta":{"content":"- \"a\" → \"b\": 이유"}}]}`,
		`{"choices":[{"delta":{"content":"\n- 둘째"},"finish_reason":"stop"}]}`,
		"[DONE]",
	))
	defer server.Close()
	result, err := TranslateStream(ctxOf(t), mustParse(t, server.URL), "hy-mt2", DefaultGenParams(),
		BuildExplanationPrompt("a", "b", en(), ko()), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := ParseExplanation(result.Text); !reflect.DeepEqual(got, []string{"\"a\" → \"b\": 이유", "둘째"}) {
		t.Fatalf("notes = %q", got)
	}
}
