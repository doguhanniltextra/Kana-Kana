package japaneseutil

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToRomaji(t *testing.T) {
	tests := []struct {
		kana string
		want string
	}{
		{"たべる", "taberu"},
		{"がっこう", "gakkou"},
		{"きょう", "kyou"},
		{"しゃしん", "shashin"},
		{"タベル", "taberu"},
	}

	for _, tc := range tests {
		t.Run(tc.kana, func(t *testing.T) {
			assert.Equal(t, tc.want, ToRomaji(tc.kana))
		})
	}
}

func TestToKana(t *testing.T) {
	tests := []struct {
		romaji string
		want   string
	}{
		{"taberu", "たべる"},
		{"gakkou", "がっこう"},
		{"kyou", "きょう"},
		{"shashin", "しゃしん"},
	}

	for _, tc := range tests {
		t.Run(tc.romaji, func(t *testing.T) {
			assert.Equal(t, tc.want, ToKana(tc.romaji))
		})
	}
}
