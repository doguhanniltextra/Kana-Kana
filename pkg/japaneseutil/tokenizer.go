package japaneseutil

import (
	"fmt"
	"sync"

	"github.com/ikawaha/kagome-dict/ipa"
	"github.com/ikawaha/kagome/v2/tokenizer"
)

var (
	tokOnce sync.Once
	tokInst *tokenizer.Tokenizer
	tokErr  error
)

func getTokenizer() (*tokenizer.Tokenizer, error) {
	tokOnce.Do(func() {
		tokInst, tokErr = tokenizer.New(ipa.Dict(), tokenizer.OmitBosEos())
	})
	return tokInst, tokErr
}

// Tokenize splits Japanese text into morphological tokens using kagome's IPA dictionary.
func Tokenize(text string) ([]Token, error) {
	t, err := getTokenizer()
	if err != nil {
		return nil, fmt.Errorf("init kagome tokenizer: %w", err)
	}

	rawTokens := t.Tokenize(text)
	result := make([]Token, 0, len(rawTokens))

	for _, rt := range rawTokens {
		if rt.Class == tokenizer.DUMMY {
			continue
		}

		baseForm, ok := rt.BaseForm()
		if !ok || baseForm == "*" || baseForm == "" {
			baseForm = rt.Surface
		}

		reading, ok := rt.Reading()
		if !ok || reading == "*" {
			reading = rt.Surface
		}
		reading = KatakanaToHiragana(reading)

		pos := ""
		if parts := rt.POS(); len(parts) > 0 {
			pos = parts[0]
		}

		result = append(result, Token{
			Surface:  rt.Surface,
			Reading:  reading,
			BaseForm: baseForm,
			POS:      pos,
			JLPT:     LookupJLPT(baseForm),
		})
	}

	return result, nil
}
