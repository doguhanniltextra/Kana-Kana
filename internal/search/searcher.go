package search

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/doguhan/phone-app/pkg/japaneseutil"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/meilisearch/meilisearch-go"
)

const (
	defaultSearchLimit = 20
	maxSearchLimit     = 100
)

// Searcher defines dictionary search and lookup operations.
type Searcher interface {
	Search(ctx context.Context, query string, filters SearchFilters, limit int) (*SearchResult, error)
	GetByID(ctx context.Context, entryID uuid.UUID) (*DictDocument, error)
	GetKanjiByCharacter(ctx context.Context, char string) (*KanjiDetail, error)
}

// MeiliSearcher implements Searcher using Meilisearch for search and PostgreSQL for ID lookup.
type MeiliSearcher struct {
	client *Client
	pool   *pgxpool.Pool
}

// NewMeiliSearcher creates a new MeiliSearcher.
func NewMeiliSearcher(client *Client, pool *pgxpool.Pool) *MeiliSearcher {
	return &MeiliSearcher{
		client: client,
		pool:   pool,
	}
}

// Search queries the dictionary index, normalizing Latin romaji queries when appropriate.
func (s *MeiliSearcher) Search(ctx context.Context, query string, filters SearchFilters, limit int) (*SearchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, ErrInvalidQuery
	}

	if limit <= 0 {
		limit = defaultSearchLimit
	} else if limit > maxSearchLimit {
		limit = maxSearchLimit
	}

	effectiveQuery := query
	if japaneseutil.DetectScript(query) == japaneseutil.ScriptLatin {
		// Include kana form alongside original query so both romaji and English glosses match.
		if kana := japaneseutil.ToKana(query); kana != "" && kana != query {
			effectiveQuery = query + " " + kana
		}
	}

	req := &meilisearch.SearchRequest{
		Limit:  int64(limit),
		Filter: buildFilterExpr(filters),
	}

	resp, err := s.client.DictionaryIndex().Search(ctx, effectiveQuery, req)
	if err != nil {
		return nil, fmt.Errorf("meilisearch query: %w", err)
	}

	var hits []DictDocument
	if err := resp.Hits.DecodeInto(&hits); err != nil {
		return nil, fmt.Errorf("decode search hits: %w", err)
	}
	if hits == nil {
		hits = []DictDocument{}
	}

	return &SearchResult{
		Hits:      hits,
		Query:     query,
		TotalHits: resp.EstimatedTotalHits,
		Limit:     limit,
	}, nil
}

// GetByID fetches a single dictionary entry by UUID from PostgreSQL.
func (s *MeiliSearcher) GetByID(ctx context.Context, entryID uuid.UUID) (*DictDocument, error) {
	const query = `
		SELECT id, surface, reading_kana, reading_roma, pos, meanings, jlpt_level, is_common
		FROM dict_entries
		WHERE id = $1
	`
	var doc DictDocument
	err := s.pool.QueryRow(ctx, query, entryID).Scan(
		&doc.ID,
		&doc.Surface,
		&doc.ReadingKana,
		&doc.ReadingRoma,
		&doc.POS,
		&doc.Meanings,
		&doc.JLPTLevel,
		&doc.IsCommon,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrEntryNotFound
		}
		return nil, err
	}
	return &doc, nil
}

// GetKanjiByCharacter fetches a single KANJIDIC2 entry by its UTF-8 character.
func (s *MeiliSearcher) GetKanjiByCharacter(ctx context.Context, char string) (*KanjiDetail, error) {
	char = strings.TrimSpace(char)
	if utf8.RuneCountInString(char) != 1 {
		return nil, ErrInvalidQuery
	}

	const query = `
		SELECT id, character, meanings, on_readings, kun_readings, jlpt_level, stroke_count, grade
		FROM kanji
		WHERE character = $1
	`
	var detail KanjiDetail
	err := s.pool.QueryRow(ctx, query, char).Scan(
		&detail.ID,
		&detail.Character,
		&detail.Meanings,
		&detail.OnReadings,
		&detail.KunReadings,
		&detail.JLPTLevel,
		&detail.StrokeCount,
		&detail.Grade,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrEntryNotFound
		}
		return nil, err
	}
	if detail.Meanings == nil {
		detail.Meanings = []string{}
	}
	if detail.OnReadings == nil {
		detail.OnReadings = []string{}
	}
	if detail.KunReadings == nil {
		detail.KunReadings = []string{}
	}
	return &detail, nil
}

func buildFilterExpr(f SearchFilters) string {
	var parts []string
	if f.JLPTLevel != nil {
		parts = append(parts, fmt.Sprintf("jlpt_level = %d", *f.JLPTLevel))
	}
	if f.IsCommon != nil {
		parts = append(parts, fmt.Sprintf("is_common = %t", *f.IsCommon))
	}
	return strings.Join(parts, " AND ")
}
