package japaneseutil

import (
	"strings"
	"unicode"
)

// DetectScript classifies the dominant writing system of text.
func DetectScript(text string) Script {
	var hasHira, hasKata, hasKanji, hasLatin bool

	for _, r := range text {
		switch {
		case unicode.In(r, unicode.Hiragana):
			hasHira = true
		case unicode.In(r, unicode.Katakana):
			hasKata = true
		case unicode.In(r, unicode.Han):
			hasKanji = true
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'):
			hasLatin = true
		}
	}

	count := 0
	for _, b := range []bool{hasHira, hasKata, hasKanji, hasLatin} {
		if b {
			count++
		}
	}

	if count > 1 {
		return ScriptMixed
	}
	switch {
	case hasHira:
		return ScriptHiragana
	case hasKata:
		return ScriptKatakana
	case hasKanji:
		return ScriptKanji
	case hasLatin:
		return ScriptLatin
	default:
		return ScriptMixed
	}
}

// KatakanaToHiragana converts Katakana runes in s to their Hiragana equivalents.
func KatakanaToHiragana(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r >= 0x30A1 && r <= 0x30F6 {
			b.WriteRune(r - 0x60)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}
