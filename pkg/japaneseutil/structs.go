package japaneseutil

// Script represents the writing script detected in a Japanese or Latin string.
type Script string

const (
	ScriptHiragana Script = "Hiragana"
	ScriptKatakana Script = "Katakana"
	ScriptKanji    Script = "Kanji"
	ScriptLatin    Script = "Latin"
	ScriptMixed    Script = "Mixed"
)

// Token represents a single morphological unit produced by kagome.
type Token struct {
	Surface  string `json:"surface"`
	Reading  string `json:"reading"`
	BaseForm string `json:"base_form"`
	POS      string `json:"pos"`
	JLPT     *int   `json:"jlpt,omitempty"`
}
