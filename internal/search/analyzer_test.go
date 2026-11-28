package search

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockLookupRepo struct {
	entries map[string]DictEntryRef
	known   map[string]bool
}

func (m *mockLookupRepo) FindDictEntriesBySurfaces(_ context.Context, _ []string) (map[string]DictEntryRef, error) {
	return m.entries, nil
}

func (m *mockLookupRepo) FindKnownTerms(_ context.Context, _ uuid.UUID, _ []string) (map[string]bool, error) {
	return m.known, nil
}

func TestTextAnalyzer_Analyze_Sentence(t *testing.T) {
	kyouID := uuid.New()
	gakkouID := uuid.New()
	n5 := 5

	repo := &mockLookupRepo{
		entries: map[string]DictEntryRef{
			"今日": {ID: kyouID, JLPTLevel: &n5},
			"学校": {ID: gakkouID, JLPTLevel: &n5},
		},
		known: map[string]bool{
			"今日": true,
		},
	}

	analyzer := NewTextAnalyzer(repo)
	res, err := analyzer.Analyze(context.Background(), uuid.New(), "今日は学校に行きました。")
	require.NoError(t, err)
	require.NotEmpty(t, res.Tokens)

	// Verify first token ("今日") is marked known with furigana & dict entry ID.
	assert.Equal(t, "今日", res.Tokens[0].Surface)
	assert.Equal(t, "きょう", res.Tokens[0].Reading)
	assert.Equal(t, "kyou", res.Tokens[0].Romaji)
	assert.Equal(t, "今日[きょう]", res.Tokens[0].Furigana)
	assert.True(t, res.Tokens[0].Known)
	require.NotNil(t, res.Tokens[0].DictEntryID)
	assert.Equal(t, kyouID, *res.Tokens[0].DictEntryID)

	// "学校" and "行く" are unknown content words.
	assert.GreaterOrEqual(t, res.UnknownCount, 2)
	assert.GreaterOrEqual(t, res.JLPTBreakdown["N5"], 3)
}

func TestTextAnalyzer_Analyze_EmptyText(t *testing.T) {
	analyzer := NewTextAnalyzer(&mockLookupRepo{})
	_, err := analyzer.Analyze(context.Background(), uuid.New(), "   ")
	assert.ErrorIs(t, err, ErrEmptyText)
}
