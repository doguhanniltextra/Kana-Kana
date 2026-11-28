package japaneseutil

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTokenize_Verb(t *testing.T) {
	tokens, err := Tokenize("食べる")
	require.NoError(t, err)
	require.Len(t, tokens, 1)

	assert.Equal(t, "食べる", tokens[0].Surface)
	assert.Equal(t, "食べる", tokens[0].BaseForm)
	assert.Equal(t, "たべる", tokens[0].Reading)
	assert.Equal(t, "動詞", tokens[0].POS)
	require.NotNil(t, tokens[0].JLPT)
	assert.Equal(t, 5, *tokens[0].JLPT)
}

func TestTokenize_Sentence(t *testing.T) {
	tokens, err := Tokenize("今日は")
	require.NoError(t, err)
	require.Len(t, tokens, 2)

	assert.Equal(t, "今日", tokens[0].Surface)
	assert.Equal(t, "きょう", tokens[0].Reading)
	assert.Equal(t, "は", tokens[1].Surface)
}

func TestDetectScript(t *testing.T) {
	assert.Equal(t, ScriptHiragana, DetectScript("たべる"))
	assert.Equal(t, ScriptKatakana, DetectScript("タベル"))
	assert.Equal(t, ScriptKanji, DetectScript("食"))
	assert.Equal(t, ScriptLatin, DetectScript("taberu"))
	assert.Equal(t, ScriptMixed, DetectScript("食べる"))
}

func TestAddFurigana(t *testing.T) {
	assert.Equal(t, "食べる[たべる]", AddFurigana("食べる", "たべる"))
	assert.Equal(t, "たべる", AddFurigana("たべる", "たべる"))
}
