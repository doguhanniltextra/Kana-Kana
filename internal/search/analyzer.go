package search

import (
	"context"
	"fmt"
	"strings"

	"github.com/doguhan/phone-app/pkg/japaneseutil"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Analyzer performs morphological analysis and user-knowledge enrichment on Japanese text.
type Analyzer interface {
	Analyze(ctx context.Context, userID uuid.UUID, text string) (*AnalysisResult, error)
}

// LookupRepository provides batch dictionary and user-knowledge lookups for text analysis.
type LookupRepository interface {
	FindDictEntriesBySurfaces(ctx context.Context, surfaces []string) (map[string]DictEntryRef, error)
	FindKnownTerms(ctx context.Context, userID uuid.UUID, terms []string) (map[string]bool, error)
}

// PostgresLookupRepository implements LookupRepository using pgxpool.
type PostgresLookupRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresLookupRepository creates a new PostgresLookupRepository.
func NewPostgresLookupRepository(pool *pgxpool.Pool) *PostgresLookupRepository {
	return &PostgresLookupRepository{pool: pool}
}

// FindDictEntriesBySurfaces returns a map of surface -> DictEntryRef for all matching dictionary entries.
func (r *PostgresLookupRepository) FindDictEntriesBySurfaces(ctx context.Context, surfaces []string) (map[string]DictEntryRef, error) {
	result := make(map[string]DictEntryRef)
	if len(surfaces) == 0 {
		return result, nil
	}

	const query = `
		SELECT DISTINCT ON (surface) surface, id, jlpt_level
		FROM dict_entries
		WHERE surface = ANY($1)
		ORDER BY surface, is_common DESC, jlpt_level DESC NULLS LAST
	`
	rows, err := r.pool.Query(ctx, query, surfaces)
	if err != nil {
		return nil, fmt.Errorf("query dict entries by surfaces: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var surface string
		var id uuid.UUID
		var jlptSmall *int16
		if err := rows.Scan(&surface, &id, &jlptSmall); err != nil {
			return nil, fmt.Errorf("scan dict entry ref: %w", err)
		}
		var jlpt *int
		if jlptSmall != nil {
			v := int(*jlptSmall)
			jlpt = &v
		}
		result[surface] = DictEntryRef{ID: id, JLPTLevel: jlpt}
	}

	return result, rows.Err()
}

// FindKnownTerms checks which base forms exist in the user's non-new (or active) card_states.
func (r *PostgresLookupRepository) FindKnownTerms(ctx context.Context, userID uuid.UUID, terms []string) (map[string]bool, error) {
	result := make(map[string]bool)
	if len(terms) == 0 || userID == uuid.Nil {
		return result, nil
	}

	const query = `
		SELECT DISTINCT c.front
		FROM card_states cs
		JOIN cards c ON c.id = cs.card_id
		WHERE cs.user_id = $1
		  AND cs.state > 0
		  AND c.front = ANY($2)
	`
	rows, err := r.pool.Query(ctx, query, userID, terms)
	if err != nil {
		return nil, fmt.Errorf("query known terms: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var front string
		if err := rows.Scan(&front); err != nil {
			return nil, fmt.Errorf("scan known term: %w", err)
		}
		result[front] = true
	}

	return result, rows.Err()
}

// TextAnalyzer implements Analyzer using kagome and LookupRepository.
type TextAnalyzer struct {
	repo LookupRepository
}

// NewTextAnalyzer creates a new TextAnalyzer.
func NewTextAnalyzer(repo LookupRepository) *TextAnalyzer {
	return &TextAnalyzer{repo: repo}
}

// Analyze tokenizes text, enriches tokens with dictionary IDs, furigana, JLPT levels, and user knowledge.
func (a *TextAnalyzer) Analyze(ctx context.Context, userID uuid.UUID, text string) (*AnalysisResult, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, ErrEmptyText
	}

	rawTokens, err := japaneseutil.Tokenize(text)
	if err != nil {
		return nil, fmt.Errorf("tokenize text: %w", err)
	}

	uniqueTerms := collectUniqueBaseForms(rawTokens)

	dictMap, err := a.repo.FindDictEntriesBySurfaces(ctx, uniqueTerms)
	if err != nil {
		return nil, err
	}

	knownMap, err := a.repo.FindKnownTerms(ctx, userID, uniqueTerms)
	if err != nil {
		return nil, err
	}

	tokens := make([]AnalyzedToken, 0, len(rawTokens))
	breakdown := make(map[string]int)
	unknownCount := 0

	for _, rt := range rawTokens {
		var entryID *uuid.UUID
		jlpt := rt.JLPT

		if ref, ok := dictMap[rt.BaseForm]; ok {
			id := ref.ID
			entryID = &id
			if jlpt == nil && ref.JLPTLevel != nil {
				lvl := *ref.JLPTLevel
				jlpt = &lvl
			}
		}

		known := knownMap[rt.BaseForm] || knownMap[rt.Surface]
		if !known && isContentPOS(rt.POS) {
			unknownCount++
		}

		incrementJLPTBreakdown(breakdown, jlpt)

		tokens = append(tokens, AnalyzedToken{
			Surface:     rt.Surface,
			Reading:     rt.Reading,
			Romaji:      japaneseutil.ToRomaji(rt.Reading),
			BaseForm:    rt.BaseForm,
			POS:         rt.POS,
			JLPT:        jlpt,
			DictEntryID: entryID,
			Known:       known,
			Furigana:    japaneseutil.AddFurigana(rt.Surface, rt.Reading),
		})
	}

	return &AnalysisResult{
		Tokens:        tokens,
		UnknownCount:  unknownCount,
		JLPTBreakdown: breakdown,
	}, nil
}

func collectUniqueBaseForms(tokens []japaneseutil.Token) []string {
	seen := make(map[string]struct{}, len(tokens))
	terms := make([]string, 0, len(tokens))
	for _, t := range tokens {
		for _, candidate := range []string{t.BaseForm, t.Surface} {
			if candidate == "" {
				continue
			}
			if _, ok := seen[candidate]; !ok {
				seen[candidate] = struct{}{}
				terms = append(terms, candidate)
			}
		}
	}
	return terms
}

func isContentPOS(pos string) bool {
	switch pos {
	case "名詞", "動詞", "形容詞", "副詞":
		return true
	default:
		return false
	}
}

func incrementJLPTBreakdown(breakdown map[string]int, jlpt *int) {
	if jlpt == nil || *jlpt < 1 || *jlpt > 5 {
		breakdown["unknown"]++
		return
	}
	breakdown[fmt.Sprintf("N%d", *jlpt)]++
}
