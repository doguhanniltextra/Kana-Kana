package srs

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/doguhan/phone-app/internal/user"
	"github.com/doguhan/phone-app/pkg/fsrs"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupSRSTestRouter(t *testing.T) (chi.Router, *user.TokenManager, *mockSRSRepo) {
	t.Helper()
	repo := newMockSRSRepo()
	queue := newMockDueQueue()
	svc := NewService(repo, queue, fsrs.NewScheduler(0.9))

	tm, err := user.NewTokenManager("test-secret-key-for-srs-handlers!")
	require.NoError(t, err)

	h := NewHandler(svc, tm)
	r := chi.NewRouter()
	r.Route("/v1", h.RegisterRoutes)
	return r, tm, repo
}

func performSRSRequest(r http.Handler, method, path string, body any, token string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestSRSHandlers_CRUDAndStudyFlow(t *testing.T) {
	r, tm, _ := setupSRSTestRouter(t)
	userID := uuid.New()
	otherID := uuid.New()

	token, err := tm.GenerateAccessToken(userID, 900*1e9)
	require.NoError(t, err)
	otherToken, err := tm.GenerateAccessToken(otherID, 900*1e9)
	require.NoError(t, err)

	// Unauthenticated request rejected.
	rec := performSRSRequest(r, http.MethodGet, "/v1"+EndpointDecks, nil, "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	rec = performSRSRequest(r, http.MethodGet, "/v1"+EndpointDecks, nil, "not-a-valid-token")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	// Create deck (validation error + success).
	rec = performSRSRequest(r, http.MethodPost, "/v1"+EndpointDecks, CreateDeckRequest{Name: ""}, token)
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	rec = performSRSRequest(r, http.MethodPost, "/v1"+EndpointDecks, CreateDeckRequest{Name: "JLPT N5"}, token)
	require.Equal(t, http.StatusCreated, rec.Code)
	var deck Deck
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &deck))

	// Update deck (forbidden vs success).
	rec = performSRSRequest(r, http.MethodPut, "/v1/decks/"+deck.ID.String(), UpdateDeckRequest{Name: "Nope"}, otherToken)
	assert.Equal(t, http.StatusForbidden, rec.Code)

	rec = performSRSRequest(r, http.MethodPut, "/v1/decks/"+deck.ID.String(), UpdateDeckRequest{Name: "JLPT N5 Updated", IsPublic: true}, token)
	require.Equal(t, http.StatusOK, rec.Code)

	// Add card.
	rec = performSRSRequest(r, http.MethodPost, "/v1/decks/"+deck.ID.String()+"/cards", CreateCardRequest{
		Front: "本",
		Back:  "book",
	}, token)
	require.Equal(t, http.StatusCreated, rec.Code)
	var card Card
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &card))

	// Update card.
	rec = performSRSRequest(r, http.MethodPut, "/v1/decks/"+deck.ID.String()+"/cards/"+card.ID.String(), UpdateCardRequest{
		Front: "本",
		Back:  "book, volume",
	}, token)
	require.Equal(t, http.StatusOK, rec.Code)

	// Due cards (invalid limit + valid).
	rec = performSRSRequest(r, http.MethodGet, "/v1"+EndpointStudyDue+"?limit=0", nil, token)
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	rec = performSRSRequest(r, http.MethodGet, "/v1"+EndpointStudyDue, nil, token)
	require.Equal(t, http.StatusOK, rec.Code)
	var due []CardWithState
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &due))
	require.Len(t, due, 1)

	// Review (missing card_id, invalid rating, valid review).
	rec = performSRSRequest(r, http.MethodPost, "/v1"+EndpointStudyReview, map[string]any{"rating": 3}, token)
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	rec = performSRSRequest(r, http.MethodPost, "/v1"+EndpointStudyReview, SubmitReviewRequest{CardID: card.ID, Rating: 9}, token)
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	rec = performSRSRequest(r, http.MethodPost, "/v1"+EndpointStudyReview, SubmitReviewRequest{
		CardID:     card.ID,
		Rating:     3,
		DurationMs: 1800,
	}, token)
	require.Equal(t, http.StatusOK, rec.Code)

	// Delete card + Delete deck.
	rec = performSRSRequest(r, http.MethodDelete, "/v1/decks/"+deck.ID.String()+"/cards/"+card.ID.String(), nil, token)
	assert.Equal(t, http.StatusNoContent, rec.Code)

	rec = performSRSRequest(r, http.MethodDelete, "/v1/decks/"+deck.ID.String(), nil, token)
	assert.Equal(t, http.StatusNoContent, rec.Code)
}

func TestSRSHandlers_ResetCardProgress(t *testing.T) {
	r, tm, _ := setupSRSTestRouter(t)
	ownerID := uuid.New()
	otherID := uuid.New()

	token, err := tm.GenerateAccessToken(ownerID, 900*1e9)
	require.NoError(t, err)
	otherToken, err := tm.GenerateAccessToken(otherID, 900*1e9)
	require.NoError(t, err)

	rec := performSRSRequest(r, http.MethodPost, "/v1"+EndpointDecks, CreateDeckRequest{Name: "Reset Deck"}, token)
	require.Equal(t, http.StatusCreated, rec.Code)
	var deck Deck
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &deck))

	rec = performSRSRequest(r, http.MethodPost, "/v1/decks/"+deck.ID.String()+"/cards", CreateCardRequest{
		Front: "山",
		Back:  "mountain",
	}, token)
	require.Equal(t, http.StatusCreated, rec.Code)
	var card Card
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &card))

	rec = performSRSRequest(r, http.MethodPost, "/v1"+EndpointStudyReview, SubmitReviewRequest{
		CardID: card.ID,
		Rating: 4,
	}, token)
	require.Equal(t, http.StatusOK, rec.Code)

	// Unauthorized -> 401
	rec = performSRSRequest(r, http.MethodPost, "/v1/decks/"+deck.ID.String()+"/cards/"+card.ID.String()+"/reset", nil, "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	// Forbidden -> 403
	rec = performSRSRequest(r, http.MethodPost, "/v1/decks/"+deck.ID.String()+"/cards/"+card.ID.String()+"/reset", nil, otherToken)
	assert.Equal(t, http.StatusForbidden, rec.Code)

	// Missing card -> 404
	rec = performSRSRequest(r, http.MethodPost, "/v1/decks/"+deck.ID.String()+"/cards/"+uuid.New().String()+"/reset", nil, token)
	assert.Equal(t, http.StatusNotFound, rec.Code)

	// Success -> 200 OK with reset state
	rec = performSRSRequest(r, http.MethodPost, "/v1/decks/"+deck.ID.String()+"/cards/"+card.ID.String()+"/reset", nil, token)
	require.Equal(t, http.StatusOK, rec.Code)
	var state CardState
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &state))
	assert.Equal(t, int16(0), state.State)
	assert.Equal(t, 0, state.Reps)
}

func TestSRSHandlers_ValidationEmptyDueAndInternalErrorRedaction(t *testing.T) {
	r, tm, repo := setupSRSTestRouter(t)
	userID := uuid.New()
	token, err := tm.GenerateAccessToken(userID, 900*1e9)
	require.NoError(t, err)

	rec := performSRSRequest(r, http.MethodPost, "/v1"+EndpointDecks, []byte("not-json"), token)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	rec = performSRSRequest(r, http.MethodPost, "/v1/decks/not-a-uuid/cards", CreateCardRequest{Front: "a", Back: "b"}, token)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	rec = performSRSRequest(r, http.MethodGet, "/v1"+EndpointStudyDue, nil, token)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, "[]", rec.Body.String())

	secretErr := errors.New("postgres password leaked")
	repo.dueErr = secretErr
	rec = performSRSRequest(r, http.MethodGet, "/v1"+EndpointStudyDue, nil, token)
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.NotContains(t, rec.Body.String(), secretErr.Error())
	assert.Contains(t, rec.Body.String(), "internal server error")
}
