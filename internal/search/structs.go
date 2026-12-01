package search

import "github.com/google/uuid"

// DictDocument is the Meilisearch document schema for dictionary entries.
type DictDocument struct {
	ID          uuid.UUID `json:"id"`
	Surface     string    `json:"surface"`
	ReadingKana string    `json:"reading_kana"`
	ReadingRoma string    `json:"reading_roma"`
	POS         []string  `json:"pos,omitempty"`
	Meanings    []string  `json:"meanings"`
	JLPTLevel   *int16    `json:"jlpt_level,omitempty"`
	IsCommon    bool      `json:"is_common"`
}

// SearchFilters constrains dictionary search results.
type SearchFilters struct {
	JLPTLevel *int
	IsCommon  *bool
}

// SearchResult wraps dictionary search hits returned to HTTP clients.
type SearchResult struct {
	Hits      []DictDocument `json:"hits"`
	Query     string         `json:"query"`
	TotalHits int64          `json:"total_hits"`
	Limit     int            `json:"limit"`
}

// AnalyzeRequest is the payload for POST /v1/analyze.
type AnalyzeRequest struct {
	Text string `json:"text"`
}

// AnalyzedToken represents a single morphological token enriched with dictionary and user knowledge data.
type AnalyzedToken struct {
	Surface     string     `json:"surface"`
	Reading     string     `json:"reading"`
	Romaji      string     `json:"romaji"`
	BaseForm    string     `json:"base_form"`
	POS         string     `json:"pos"`
	JLPT        *int       `json:"jlpt,omitempty"`
	DictEntryID *uuid.UUID `json:"dict_entry_id,omitempty"`
	Known       bool       `json:"known"`
	Furigana    string     `json:"furigana"`
}

// AnalysisResult is returned by POST /v1/analyze.
type AnalysisResult struct {
	Tokens        []AnalyzedToken `json:"tokens"`
	UnknownCount  int             `json:"unknown_count"`
	JLPTBreakdown map[string]int  `json:"jlpt_breakdown"`
}

// DictEntryRef holds minimal dictionary metadata needed during text analysis.
type DictEntryRef struct {
	ID        uuid.UUID
	JLPTLevel *int
}

// KanjiDetail represents a KANJIDIC2 character record returned by GET /v1/kanji/{character}.
type KanjiDetail struct {
	ID          uuid.UUID `json:"id"`
	Character   string    `json:"character"`
	Meanings    []string  `json:"meanings"`
	OnReadings  []string  `json:"on_readings"`
	KunReadings []string  `json:"kun_readings"`
	JLPTLevel   *int16    `json:"jlpt_level,omitempty"`
	StrokeCount *int16    `json:"stroke_count,omitempty"`
	Grade       *int16    `json:"grade,omitempty"`
}
