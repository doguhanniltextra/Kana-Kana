package japaneseutil

import "strings"

var kanaDigraphs = map[string]string{
	"きゃ": "kya", "きゅ": "kyu", "きょ": "kyo",
	"しゃ": "sha", "しゅ": "shu", "しょ": "sho",
	"ちゃ": "cha", "ちゅ": "chu", "ちょ": "cho",
	"にゃ": "nya", "にゅ": "nyu", "にょ": "nyo",
	"ひゃ": "hya", "ひゅ": "hyu", "ひょ": "hyo",
	"みゃ": "mya", "みゅ": "myu", "みょ": "myo",
	"りゃ": "rya", "りゅ": "ryu", "りょ": "ryo",
	"ぎゃ": "gya", "ぎゅ": "gyu", "ぎょ": "gyo",
	"じゃ": "ja", "じゅ": "ju", "じょ": "jo",
	"びゃ": "bya", "びゅ": "byu", "びょ": "byo",
	"ぴゃ": "pya", "ぴゅ": "pyu", "ぴょ": "pyo",
	"ふぁ": "fa", "ふぃ": "fi", "ふぇ": "fe", "ふぉ": "fo",
}

var kanaMonographs = map[rune]string{
	'あ': "a", 'い': "i", 'う': "u", 'え': "e", 'お': "o",
	'か': "ka", 'き': "ki", 'く': "ku", 'け': "ke", 'こ': "ko",
	'さ': "sa", 'し': "shi", 'す': "su", 'せ': "se", 'そ': "so",
	'た': "ta", 'ち': "chi", 'つ': "tsu", 'て': "te", 'と': "to",
	'な': "na", 'に': "ni", 'ぬ': "nu", 'ね': "ne", 'の': "no",
	'は': "ha", 'ひ': "hi", 'ふ': "fu", 'へ': "he", 'ほ': "ho",
	'ま': "ma", 'み': "mi", 'む': "mu", 'め': "me", 'も': "mo",
	'や': "ya", 'ゆ': "yu", 'よ': "yo",
	'ら': "ra", 'り': "ri", 'る': "ru", 'れ': "re", 'ろ': "ro",
	'わ': "wa", 'を': "wo", 'ん': "n",
	'が': "ga", 'ぎ': "gi", 'ぐ': "gu", 'げ': "ge", 'ご': "go",
	'ざ': "za", 'じ': "ji", 'ず': "zu", 'ぜ': "ze", 'ぞ': "zo",
	'だ': "da", 'ぢ': "ji", 'づ': "zu", 'で': "de", 'ど': "do",
	'ば': "ba", 'び': "bi", 'ぶ': "bu", 'べ': "be", 'ぼ': "bo",
	'ぱ': "pa", 'ぴ': "pi", 'ぷ': "pu", 'ぺ': "pe", 'ぽ': "po",
	'ぁ': "a", 'ぃ': "i", 'ぅ': "u", 'ぇ': "e", 'ぉ': "o",
	'ゃ': "ya", 'ゅ': "yu", 'ょ': "yo",
}

var romajiToHiragana = map[string]string{
	// 3-4 char digraphs
	"kya": "きゃ", "kyu": "きゅ", "kyo": "きょ",
	"sha": "しゃ", "shi": "し", "shu": "しゅ", "sho": "しょ",
	"cha": "ちゃ", "chi": "ち", "chu": "ちゅ", "cho": "ちょ",
	"nya": "にゃ", "nyu": "にゅ", "nyo": "にょ",
	"hya": "ひゃ", "hyu": "ひゅ", "hyo": "ひょ",
	"mya": "みゃ", "myu": "みゅ", "myo": "みょ",
	"rya": "りゃ", "ryu": "りゅ", "ryo": "りょ",
	"gya": "ぎゃ", "gyu": "ぎゅ", "gyo": "ぎょ",
	"jya": "じゃ", "jyu": "じゅ", "jyo": "じょ",
	"bya": "びゃ", "byu": "びゅ", "byo": "びょ",
	"pya": "ぴゃ", "pyu": "ぴゅ", "pyo": "ぴょ",
	"tsu": "つ",
	// 2 char
	"ka": "か", "ki": "き", "ku": "く", "ke": "け", "ko": "こ",
	"sa": "さ", "si": "し", "su": "す", "se": "せ", "so": "そ",
	"ta": "た", "ti": "ち", "tu": "つ", "te": "て", "to": "と",
	"na": "な", "ni": "に", "nu": "ぬ", "ne": "ね", "no": "の",
	"ha": "は", "hi": "ひ", "fu": "ふ", "hu": "ふ", "he": "へ", "ho": "ほ",
	"ma": "ま", "mi": "み", "mu": "む", "me": "め", "mo": "も",
	"ya": "や", "yu": "ゆ", "yo": "よ",
	"ra": "ら", "ri": "り", "ru": "る", "re": "れ", "ro": "ろ",
	"wa": "わ", "wo": "を", "nn": "ん",
	"ga": "が", "gi": "ぎ", "gu": "ぐ", "ge": "げ", "go": "ご",
	"za": "ざ", "ji": "じ", "zi": "じ", "zu": "ず", "ze": "ぜ", "zo": "ぞ",
	"da": "だ", "di": "ぢ", "du": "づ", "de": "で", "do": "ど",
	"ba": "ば", "bi": "び", "bu": "ぶ", "be": "べ", "bo": "ぼ",
	"pa": "ぱ", "pi": "ぴ", "pu": "ぷ", "pe": "ぺ", "po": "ぽ",
	"ja": "じゃ", "ju": "じゅ", "jo": "じょ",
	// 1 char vowels
	"a": "あ", "i": "い", "u": "う", "e": "え", "o": "お",
}

// ToRomaji converts Hiragana or Katakana text into Hepburn romaji.
func ToRomaji(kana string) string {
	hira := []rune(KatakanaToHiragana(kana))
	var b strings.Builder
	b.Grow(len(hira) * 2)

	for i := 0; i < len(hira); i++ {
		r := hira[i]

		// Handle sokuon (small tsu) by doubling the next consonant.
		if r == 'っ' {
			if i+1 < len(hira) {
				next := moraRomaji(hira, i+1)
				if len(next) > 0 {
					if strings.HasPrefix(next, "ch") {
						b.WriteByte('t')
					} else {
						b.WriteByte(next[0])
					}
				}
			}
			continue
		}

		// Handle digraphs (e.g., きゃ, しゃ).
		if i+1 < len(hira) {
			pair := string(hira[i : i+2])
			if roma, ok := kanaDigraphs[pair]; ok {
				b.WriteString(roma)
				i++
				continue
			}
		}

		if roma, ok := kanaMonographs[r]; ok {
			b.WriteString(roma)
		} else {
			b.WriteRune(r)
		}
	}

	return b.String()
}

func moraRomaji(hira []rune, idx int) string {
	if idx+1 < len(hira) {
		if roma, ok := kanaDigraphs[string(hira[idx:idx+2])]; ok {
			return roma
		}
	}
	if roma, ok := kanaMonographs[hira[idx]]; ok {
		return roma
	}
	return ""
}

// ToKana converts Hepburn/Kunrei romaji into Hiragana for search normalization.
func ToKana(romaji string) string {
	s := strings.ToLower(strings.TrimSpace(romaji))
	var b strings.Builder
	b.Grow(len(s))

	for i := 0; i < len(s); {
		// Handle double consonants (e.g., kk -> っk, tt -> っt).
		if i+1 < len(s) && s[i] == s[i+1] && isConsonant(s[i]) && s[i] != 'n' {
			b.WriteRune('っ')
			i++
			continue
		}
		if strings.HasPrefix(s[i:], "tch") {
			b.WriteRune('っ')
			i++
			continue
		}

		matched := false
		for l := 3; l >= 1; l-- {
			if i+l > len(s) {
				continue
			}
			if kana, ok := romajiToHiragana[s[i:i+l]]; ok {
				b.WriteString(kana)
				i += l
				matched = true
				break
			}
		}
		if matched {
			continue
		}

		if s[i] == 'n' {
			b.WriteRune('ん')
			i++
			continue
		}

		b.WriteByte(s[i])
		i++
	}

	return b.String()
}

func isConsonant(c byte) bool {
	return c >= 'a' && c <= 'z' && c != 'a' && c != 'i' && c != 'u' && c != 'e' && c != 'o'
}
