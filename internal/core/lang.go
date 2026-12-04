package core

// Language holds the stable code and localized full names for a language.
type Language struct {
	Code   string // stable identifier used in settings and the UI
	NameEn string // full English name (English prompt template)
	NameZh string // full Chinese name (Chinese prompt template)
	NameKo string // name shown in the Korean UI
}

// IsChinese reports whether the language is written in Chinese script, which
// decides whether the Chinese prompt template is preferred when translating
// into it.
func (l Language) IsChinese() bool {
	return l.Code == "zh" || l.Code == "zh-Hant" || l.Code == "yue"
}

// Languages lists the 102 languages in Tencent's Hy-MT3 model card.
// The original Hy-MT2 entries keep their order, codes and names.
// https://huggingface.co/tencent/Hy-MT3-1.8B-GGUF#supported-languages
var Languages = []Language{
	{"ko", "Korean", "韩语", "한국어"},
	{"en", "English", "英语", "영어"},
	{"ja", "Japanese", "日语", "일본어"},
	{"zh", "Chinese", "中文", "중국어(간체)"},
	{"zh-Hant", "Traditional Chinese", "繁体中文", "중국어(번체)"},
	{"yue", "Cantonese", "粤语", "광둥어"},
	{"de", "German", "德语", "독일어"},
	{"fr", "French", "法语", "프랑스어"},
	{"es", "Spanish", "西班牙语", "스페인어"},
	{"pt", "Portuguese", "葡萄牙语", "포르투갈어"},
	{"it", "Italian", "意大利语", "이탈리아어"},
	{"ru", "Russian", "俄语", "러시아어"},
	{"uk", "Ukrainian", "乌克兰语", "우크라이나어"},
	{"pl", "Polish", "波兰语", "폴란드어"},
	{"cs", "Czech", "捷克语", "체코어"},
	{"nl", "Dutch", "荷兰语", "네덜란드어"},
	{"tr", "Turkish", "土耳其语", "터키어"},
	{"ar", "Arabic", "阿拉伯语", "아랍어"},
	{"he", "Hebrew", "希伯来语", "히브리어"},
	{"fa", "Persian", "波斯语", "페르시아어"},
	{"hi", "Hindi", "印地语", "힌디어"},
	{"bn", "Bengali", "孟加拉语", "벵골어"},
	{"ta", "Tamil", "泰米尔语", "타밀어"},
	{"te", "Telugu", "泰卢固语", "텔루구어"},
	{"mr", "Marathi", "马拉地语", "마라티어"},
	{"gu", "Gujarati", "古吉拉特语", "구자라트어"},
	{"ur", "Urdu", "乌尔都语", "우르두어"},
	{"th", "Thai", "泰语", "태국어"},
	{"vi", "Vietnamese", "越南语", "베트남어"},
	{"id", "Indonesian", "印尼语", "인도네시아어"},
	{"ms", "Malay", "马来语", "말레이어"},
	{"tl", "Filipino", "菲律宾语", "필리핀어"},
	{"km", "Khmer", "高棉语", "크메르어"},
	{"my", "Burmese", "缅甸语", "미얀마어"},
	{"bo", "Tibetan", "藏语", "티베트어"},
	{"kk", "Kazakh", "哈萨克语", "카자흐어"},
	{"mn", "Mongolian", "蒙古语", "몽골어"},
	{"ug", "Uyghur", "维吾尔语", "위구르어"},
	{"el", "Greek", "希腊语", "그리스어"},
	{"ro", "Romanian", "罗马尼亚语", "루마니아어"},
	{"hu", "Hungarian", "匈牙利语", "헝가리어"},
	{"bg", "Bulgarian", "保加利亚语", "불가리아어"},
	{"sr", "Serbian", "塞尔维亚语", "세르비아어"},
	{"hr", "Croatian", "克罗地亚语", "크로아티아어"},
	{"sk", "Slovak", "斯洛伐克语", "슬로바키아어"},
	{"sl", "Slovenian", "斯洛文尼亚语", "슬로베니아어"},
	{"sq", "Albanian", "阿尔巴尼亚语", "알바니아어"},
	{"mk", "Macedonian", "马其顿语", "마케도니아어"},
	{"be", "Belarusian", "白俄罗斯语", "벨라루스어"},
	{"lt", "Lithuanian", "立陶宛语", "리투아니아어"},
	{"lv", "Latvian", "拉脱维亚语", "라트비아어"},
	{"et", "Estonian", "爱沙尼亚语", "에스토니아어"},
	{"fi", "Finnish", "芬兰语", "핀란드어"},
	{"sv", "Swedish", "瑞典语", "스웨덴어"},
	{"da", "Danish", "丹麦语", "덴마크어"},
	{"nb", "Norwegian", "挪威语", "노르웨이어"},
	{"nn", "Norwegian Nynorsk", "新挪威语", "노르웨이어(뉘노르스크)"},
	{"is", "Icelandic", "冰岛语", "아이슬란드어"},
	{"ga", "Irish", "爱尔兰语", "아일랜드어"},
	{"gd", "Scottish Gaelic", "苏格兰盖尔语", "스코틀랜드 게일어"},
	{"cy", "Welsh", "威尔士语", "웨일스어"},
	{"ca", "Catalan", "加泰罗尼亚语", "카탈루냐어"},
	{"gl", "Galician", "加利西亚语", "갈리시아어"},
	{"eu", "Basque", "巴斯克语", "바스크어"},
	{"af", "Afrikaans", "南非荷兰语", "아프리칸스어"},
	{"lb", "Luxembourgish", "卢森堡语", "룩셈부르크어"},
	{"mt", "Maltese", "马耳他语", "몰타어"},
	{"eo", "Esperanto", "世界语", "에스페란토"},
	{"yi", "Yiddish", "意第绪语", "이디시어"},
	{"hy", "Armenian", "亚美尼亚语", "아르메니아어"},
	{"ka", "Georgian", "格鲁吉亚语", "조지아어"},
	{"az", "Azerbaijani", "阿塞拜疆语", "아제르바이잔어"},
	{"uz", "Uzbek", "乌兹别克语", "우즈베크어"},
	{"ky", "Kyrgyz", "吉尔吉斯语", "키르기스어"},
	{"tk", "Turkmen", "土库曼语", "투르크멘어"},
	{"tg", "Tajik", "塔吉克语", "타지크어"},
	{"tt", "Tatar", "鞑靼语", "타타르어"},
	{"ba", "Bashkir", "巴什基尔语", "바시키르어"},
	{"ku", "Kurdish", "库尔德语", "쿠르드어"},
	{"ckb", "Central Kurdish", "中库尔德语", "중앙 쿠르드어"},
	{"ps", "Pashto", "普什图语", "파슈토어"},
	{"ne", "Nepali", "尼泊尔语", "네팔어"},
	{"si", "Sinhala", "僧伽罗语", "싱할라어"},
	{"pa", "Punjabi", "旁遮普语", "펀자브어"},
	{"sd", "Sindhi", "信德语", "신드어"},
	{"as", "Assamese", "阿萨姆语", "아삼어"},
	{"or", "Odia", "奥里亚语", "오디아어"},
	{"kn", "Kannada", "卡纳达语", "칸나다어"},
	{"ml", "Malayalam", "马拉雅拉姆语", "말라얄람어"},
	{"sa", "Sanskrit", "梵语", "산스크리트어"},
	{"lo", "Lao", "老挝语", "라오어"},
	{"jv", "Javanese", "爪哇语", "자바어"},
	{"su", "Sundanese", "巽他语", "순다어"},
	{"ceb", "Cebuano", "宿务语", "세부아노어"},
	{"war", "Waray", "瓦瑞语", "와라이어"},
	{"sw", "Swahili", "斯瓦希里语", "스와힐리어"},
	{"am", "Amharic", "阿姆哈拉语", "암하라어"},
	{"so", "Somali", "索马里语", "소말리어"},
	{"mg", "Malagasy", "马达加斯加语", "말라가시어"},
	{"ht", "Haitian Creole", "海地克里奥尔语", "아이티 크리올어"},
	{"kk-Cyrl", "Cyrillic Kazakh", "西里尔哈萨克语", "카자흐어(키릴 문자)"},
	{"mn-Cyrl", "Cyrillic Mongolian", "西里尔蒙古语", "몽골어(키릴 문자)"},
}

// HyMT2LanguageCount is the number of languages supported by Hy-MT2 models;
// they occupy the leading prefix of Languages.
const HyMT2LanguageCount = 38

// indexTranslateUnsupported lists codes from Languages that are absent from
// Index-Translate's official 150-language inventory (Appendix C of arXiv:2609.40181).
var indexTranslateUnsupported = map[string]bool{
	"zh-Hant": true, // Traditional Chinese (only zh/zho_Hans and Cantonese yue_Hant are listed)
	"sa":      true, // Sanskrit
	"war":     true, // Waray
}

var indexTranslateLanguages = func() []Language {
	out := make([]Language, 0, len(Languages)-len(indexTranslateUnsupported))
	for _, lang := range Languages {
		if !indexTranslateUnsupported[lang.Code] {
			out = append(out, lang)
		}
	}
	return out
}()

// LanguagesForModel returns the slice of languages supported by the given model
// family. Unknown/custom GGUFs keep the full application language list.
func LanguagesForModel(kind ModelKind) []Language {
	switch kind {
	case ModelKindHyMT2:
		return Languages[:HyMT2LanguageCount]
	case ModelKindIndexTranslate:
		return indexTranslateLanguages
	default:
		return Languages
	}
}

// ModelSupportsLanguage reports whether the given model family supports code.
func ModelSupportsLanguage(kind ModelKind, code string) bool {
	for _, lang := range LanguagesForModel(kind) {
		if lang.Code == code {
			return true
		}
	}
	return false
}

// ClampLanguagesForModel replaces unsupported source/target codes with the
// defaults so switching to a narrower model never leaves an invalid selection.
func ClampLanguagesForModel(kind ModelKind, sourceCode, targetCode string) (src, tgt string, changed bool) {
	src, tgt = sourceCode, targetCode
	if !ModelSupportsLanguage(kind, src) {
		src = DefaultSource().Code
	}
	if !ModelSupportsLanguage(kind, tgt) || tgt == src {
		tgt = DefaultTarget().Code
		if tgt == src {
			tgt = DefaultSource().Code
		}
	}
	return src, tgt, src != sourceCode || tgt != targetCode
}

// ByCode looks a language up by its stable code.
func ByCode(code string) (Language, bool) {
	for _, lang := range Languages {
		if lang.Code == code {
			return lang, true
		}
	}
	return Language{}, false
}

// DefaultSource is the source language on a fresh install.
func DefaultSource() Language { l, _ := ByCode("ko"); return l }

// DefaultTarget is the target language on a fresh install.
func DefaultTarget() Language { l, _ := ByCode("en"); return l }

// Detect does a best-effort detection of the language of a text sample.
//
// Intentionally conservative: it only recognizes scripts that can be told
// apart cheaply by Unicode ranges — plus the member languages of the shared
// Cyrillic and Arabic scripts via their signature letters — and returns
// false for everything else, where the UI keeps the current selection.
// Latin-script languages deliberately stay undetected: their letters are
// shared across many languages and word-list heuristics would be unreliable.
func Detect(text string) (Language, bool) {
	var (
		hangul, kana, han, cyrillic, arabic, hebrew  int
		devanagari, bengali, tamil, telugu, gujarati int
		thai, myanmar, khmer, tibetan, latin         int
	)
	for _, ch := range text {
		switch {
		case (ch >= 0xAC00 && ch <= 0xD7A3) || (ch >= 0x1100 && ch <= 0x11FF) || (ch >= 0x3130 && ch <= 0x318F):
			hangul++
		case ch >= 0x3040 && ch <= 0x30FF:
			kana++
		case ch >= 0x4E00 && ch <= 0x9FFF:
			han++
		case (ch >= 0x0400 && ch <= 0x04FF) || (ch >= 0x0500 && ch <= 0x052F):
			cyrillic++
		case (ch >= 0x0600 && ch <= 0x06FF) || (ch >= 0x0750 && ch <= 0x077F):
			arabic++
		case ch >= 0x0590 && ch <= 0x05FF:
			hebrew++
		case ch >= 0x0900 && ch <= 0x097F:
			devanagari++
		case ch >= 0x0980 && ch <= 0x09FF:
			bengali++
		case ch >= 0x0A80 && ch <= 0x0AFF:
			gujarati++
		case ch >= 0x0B80 && ch <= 0x0BFF:
			tamil++
		case ch >= 0x0C00 && ch <= 0x0C7F:
			telugu++
		case ch >= 0x0E00 && ch <= 0x0E7F:
			thai++
		case ch >= 0x1000 && ch <= 0x109F:
			myanmar++
		case ch >= 0x1780 && ch <= 0x17FF:
			khmer++
		case ch >= 0x0F00 && ch <= 0x0FFF:
			tibetan++
		case (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z'):
			latin++
		}
	}
	// Japanese text always carries kana next to kanji; Korean text is dominated
	// by hangul syllables; Chinese text is han only.
	if kana > 0 {
		return ByCode("ja")
	}
	if hangul > 0 && hangul >= han {
		return ByCode("ko")
	}
	if han > 0 && han > hangul {
		return ByCode("zh")
	}
	// The remaining letters never resolve exclusively on their own: each
	// branch must at least match the latin count so one quoted word in
	// mostly-Latin text does not win the whole sample.
	if cyrillic > 0 && cyrillic >= latin {
		return resolveCyrillic(text)
	}
	if arabic > 0 && arabic >= latin {
		return resolveArabic(text)
	}
	if hebrew > 0 && hebrew >= latin {
		return ByCode("he")
	}
	if thai > 0 && thai >= latin {
		return ByCode("th")
	}
	// Devanagari covers both Hindi and Marathi; they share the script, so
	// the more common Hindi stands in.
	if devanagari > 0 && devanagari >= latin {
		return ByCode("hi")
	}
	if bengali > 0 && bengali >= latin {
		return ByCode("bn")
	}
	if tamil > 0 && tamil >= latin {
		return ByCode("ta")
	}
	if telugu > 0 && telugu >= latin {
		return ByCode("te")
	}
	if gujarati > 0 && gujarati >= latin {
		return ByCode("gu")
	}
	if myanmar > 0 && myanmar >= latin {
		return ByCode("my")
	}
	if khmer > 0 && khmer >= latin {
		return ByCode("km")
	}
	if tibetan > 0 && tibetan >= latin {
		return ByCode("bo")
	}
	return Language{}, false
}

// resolveCyrillic tells the Cyrillic-script members apart via their
// signature letters, falling back to Russian. Kazakh catches its letters
// before plain і, which is shared with Ukrainian.
func resolveCyrillic(text string) (Language, bool) {
	var ukrainian, kazakh, mongolian, ukrainianI bool
	for _, ch := range text {
		switch ch {
		case 0x0457, 0x0454, 0x0491: // ї є ґ — Ukrainian-only
			ukrainian = true
		case 0x04D9, 0x0493, 0x049B, 0x04B1, 0x04BB, 0x04A3: // ә ғ қ ұ һ ң — Kazakh
			kazakh = true
		case 0x04E9, 0x04AF: // ө ү — Mongolian Cyrillic
			mongolian = true
		case 0x0456: // і — Kazakh too, but only without the letters above
			ukrainianI = true
		}
	}
	switch {
	case ukrainian:
		return ByCode("uk")
	case kazakh:
		return ByCode("kk")
	case mongolian:
		return ByCode("mn")
	case ukrainianI:
		return ByCode("uk")
	}
	return ByCode("ru")
}

// resolveArabic tells the Arabic-script members apart via their signature
// letters, falling back to Arabic. The Uyghur and Urdu letters are checked
// before the Persian ones because the Persian signatures appear in those
// alphabets as well.
func resolveArabic(text string) (Language, bool) {
	var uyghur, urdu, persian bool
	for _, ch := range text {
		switch ch {
		case 0x06CB, 0x06D0, 0x06D5: // ۋ ې ە — Uyghur-only
			uyghur = true
		case 0x0679, 0x0688, 0x0691, 0x06BA, 0x06C1, 0x06D2: // ٹ ڈ ڑ ں ہ ے — Urdu-only
			urdu = true
		case 0x06AF, 0x0686, 0x067E, 0x0698: // گ چ پ ژ — Persian signature
			persian = true
		}
	}
	switch {
	case uyghur:
		return ByCode("ug")
	case urdu:
		return ByCode("ur")
	case persian:
		return ByCode("fa")
	}
	return ByCode("ar")
}
