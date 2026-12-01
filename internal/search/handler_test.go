package search

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/doguhan/phone-app/internal/user"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockSearcher struct {
	searchFn              func(ctx context.Context, query string, filters SearchFilters, limit int) (*SearchResult, error)
	getByIDFn             func(ctx context.Context, entryID uuid.UUID) (*DictDocument, error)
	getKanjiByCharacterFn func(ctx context.Context, char string) (*KanjiDetail, error)
}

func (m *mockSearcher) Search(ctx context.Context, query string, filters SearchFilters, limit int) (*SearchResult, error) {
	return m.searchFn(ctx, query, filters, limit)
}

func (m *mockSearcher) GetByID(ctx context.Context, entryID uuid.UUID) (*DictDocument, error) {
	return m.getByIDFn(ctx, entryID)
}

func (m *mockSearcher) GetKanjiByCharacter(ctx context.Context, char string) (*KanjiDetail, error) {
	return m.getKanjiByCharacterFn(ctx, char)
}

type mockAnalyzer struct {
	analyzeFn func(ctx context.Context, userID uuid.UUID, text string) (*AnalysisResult, error)
}

func (m *mockAnalyzer) Analyze(ctx context.Context, userID uuid.UUID, text string) (*AnalysisResult, error) {
	return m.analyzeFn(ctx, userID, text)
}

func setupSearchTestRouter(s Searcher, a Analyzer) (chi.Router, *user.TokenManager) {
	tm, err := user.NewTokenManager("test-secret-key-for-search-handler")
	if err != nil {
		panic(err)
	}
	h := NewHandler(s, a, tm)
	r := chi.NewRouter()
	r.Route("/v1", func(v1 chi.Router) {
		h.RegisterRoutes(v1)
	})
	return r, tm
}

func TestHandler_Search(t *testing.T) {
	docID := uuid.New()
	n5 := int16(5)
	s := &mockSearcher{
		searchFn: func(ctx context.Context, query string, filters SearchFilters, limit int) (*SearchResult, error) {
			if query == "" {
				return nil, ErrInvalidQuery
			}
			assert.Equal(t, "taberu", query)
			require.NotNil(t, filters.JLPTLevel)
			assert.Equal(t, 5, *filters.JLPTLevel)
			assert.Equal(t, 10, limit)
			return &SearchResult{
				Query:     query,
				Limit:     limit,
				TotalHits: 1,
				Hits: []DictDocument{{
					ID:          docID,
					Surface:     "食べる",
					ReadingKana: "たべる",
					ReadingRoma: "taberu",
					Meanings:    []string{"to eat"},
					JLPTLevel:   &n5,
					IsCommon:    true,
				}},
			}, nil
		},
	}

	router, _ := setupSearchTestRouter(s, &mockAnalyzer{})

	t.Run("success", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/v1/dictionary/search?q=taberu&jlpt=5&limit=10", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		var res SearchResult
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
		require.Len(t, res.Hits, 1)
		assert.Equal(t, "食べる", res.Hits[0].Surface)
	})

	t.Run("invalid jlpt", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/v1/dictionary/search?q=taberu&jlpt=9", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("empty query", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/v1/dictionary/search", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestHandler_GetEntry(t *testing.T) {
	entryID := uuid.New()
	s := &mockSearcher{
		getByIDFn: func(ctx context.Context, id uuid.UUID) (*DictDocument, error) {
			if id != entryID {
				return nil, ErrEntryNotFound
			}
			return &DictDocument{ID: entryID, Surface: "学校", ReadingKana: "がっこう", ReadingRoma: "gakkou", Meanings: []string{"school"}}, nil
		},
	}

	router, _ := setupSearchTestRouter(s, &mockAnalyzer{})

	t.Run("found", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/v1/dictionary/"+entryID.String(), nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("not found", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/v1/dictionary/"+uuid.New().String(), nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("invalid uuid", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/v1/dictionary/not-a-uuid", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestHandler_Analyze(t *testing.T) {
	userID := uuid.New()
	a := &mockAnalyzer{
		analyzeFn: func(ctx context.Context, uid uuid.UUID, text string) (*AnalysisResult, error) {
			assert.Equal(t, userID, uid)
			if text == "" {
				return nil, ErrEmptyText
			}
			return &AnalysisResult{
				Tokens: []AnalyzedToken{{
					Surface:  "今日",
					Reading:  "きょう",
					Romaji:   "kyou",
					BaseForm: "今日",
					POS:      "名詞",
					Known:    true,
					Furigana: "今日[きょう]",
				}},
				UnknownCount:  0,
				JLPTBreakdown: map[string]int{"N5": 1},
			}, nil
		},
	}

	router, tm := setupSearchTestRouter(&mockSearcher{}, a)
	token, err := tm.GenerateAccessToken(userID, time.Minute)
	require.NoError(t, err)

	t.Run("unauthorized without token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/v1/analyze", bytes.NewBufferString(`{"text":"今日"}`))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("empty text returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/v1/analyze", bytes.NewBufferString(`{"text":""}`))
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/v1/analyze", bytes.NewBufferString(`{"text":"今日"}`))
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		var res AnalysisResult
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
		require.Len(t, res.Tokens, 1)
		assert.Equal(t, "今日[きょう]", res.Tokens[0].Furigana)
		assert.True(t, res.Tokens[0].Known)
	})
}


func TestHandler_GetKanji(t *testing.T) {
	kanjiID := uuid.New()
	n5 := int16(5)
	strokes := int16(9)
	grade := int16(2)

	s := &mockSearcher{
		getKanjiByCharacterFn: func(_ context.Context, char string) (*KanjiDetail, error) {
			if char != "食" {
				return nil, ErrEntryNotFound
			}
			return &KanjiDetail{
				ID:          kanjiID,
				Character:   "食",
				Meanings:    []string{"eat", "food"},
				OnReadings:  []string{"ショク", "ジキ"},
				KunReadings: []string{"く.う", "た.べる"},
				JLPTLevel:   &n5,
				StrokeCount: &strokes,
				Grade:       &grade,
			}, nil
		},
	}

	router, _ := setupSearchTestRouter(s, &mockAnalyzer{})

	t.Run("found", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/v1/kanji/%E9%A3%9F", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		var detail KanjiDetail
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &detail))
		assert.Equal(t, kanjiID, detail.ID)
		assert.Equal(t, "食", detail.Character)
		assert.Equal(t, []string{"eat", "food"}, detail.Meanings)
		assert.Equal(t, []string{"ショク", "ジキ"}, detail.OnReadings)
	})

	t.Run("multi-character rejected with 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/v1/kanji/%E9%A3%9F%E3%81%B9%E3%82%8B", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("not found returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/v1/kanji/%E9%BE%8D", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}
