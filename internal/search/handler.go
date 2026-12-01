package search

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/doguhan/phone-app/internal/user"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// Handler exposes HTTP endpoints for dictionary search and Japanese text analysis.
type Handler struct {
	searcher     Searcher
	analyzer     Analyzer
	tokenManager *user.TokenManager
}

// NewHandler creates a new search HTTP Handler.
func NewHandler(searcher Searcher, analyzer Analyzer, tokenManager *user.TokenManager) *Handler {
	return &Handler{
		searcher:     searcher,
		analyzer:     analyzer,
		tokenManager: tokenManager,
	}
}

// RegisterRoutes mounts dictionary search and protected text analysis endpoints.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get(EndpointDictionarySearch, h.search)
	r.Get(EndpointDictionaryEntry, h.getEntry)
	r.Get(EndpointKanjiDetail, h.getKanji)

	r.Group(func(protected chi.Router) {
		protected.Use(user.AuthMiddleware(h.tokenManager))
		protected.Post(EndpointAnalyze, h.analyze)
	})
}

func (h *Handler) search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")

	var filters SearchFilters
	if rawJLPT := r.URL.Query().Get("jlpt"); rawJLPT != "" {
		lvl, err := strconv.Atoi(rawJLPT)
		if err != nil || lvl < 1 || lvl > 5 {
			writeError(w, http.StatusBadRequest, "jlpt must be between 1 and 5")
			return
		}
		filters.JLPTLevel = &lvl
	}
	if rawCommon := r.URL.Query().Get("common"); rawCommon != "" {
		b, err := strconv.ParseBool(rawCommon)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid common parameter")
			return
		}
		filters.IsCommon = &b
	}

	limit := defaultSearchLimit
	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil || parsed <= 0 {
			writeError(w, http.StatusBadRequest, "invalid limit parameter")
			return
		}
		limit = parsed
	}

	res, err := h.searcher.Search(r.Context(), q, filters, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) getEntry(w http.ResponseWriter, r *http.Request) {
	entryID, err := uuid.Parse(chi.URLParam(r, "entryID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid entry id")
		return
	}

	entry, err := h.searcher.GetByID(r.Context(), entryID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, entry)
}

func (h *Handler) getKanji(w http.ResponseWriter, r *http.Request) {
	rawChar := chi.URLParam(r, "character")
	if unescaped, err := url.PathUnescape(rawChar); err == nil {
		rawChar = unescaped
	}
	char := strings.TrimSpace(rawChar)
	if utf8.RuneCountInString(char) != 1 {
		writeError(w, http.StatusBadRequest, "character must be a single kanji character")
		return
	}

	detail, err := h.searcher.GetKanjiByCharacter(r.Context(), char)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, detail)
}

func (h *Handler) analyze(w http.ResponseWriter, r *http.Request) {
	userID, ok := user.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req AnalyzeRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	res, err := h.analyzer.Analyze(r.Context(), userID, req.Text)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrEntryNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrInvalidQuery), errors.Is(err, ErrEmptyText):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
