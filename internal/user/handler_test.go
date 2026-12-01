package user

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestRouter(t *testing.T) (chi.Router, *Service, *mockRepo, *TokenManager) {
	t.Helper()
	verifier := &mockGoogleVerifier{
		tokens: map[string]*GoogleClaims{
			"valid-google-token": {
				Sub:           "google-sub-1",
				Email:         "doguhan@gmail.com",
				EmailVerified: true,
				Name:          "Doguhan",
				Picture:       "https://example.com/pic.png",
			},
		},
	}

	svc, repo, tm := newTestService(t, verifier)
	handler := NewHandler(svc, tm)

	r := chi.NewRouter()
	r.Route("/v1", handler.RegisterRoutes)
	return r, svc, repo, tm
}

func performRequest(r http.Handler, method, path string, body any, token string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		switch v := body.(type) {
		case string:
			buf.WriteString(v)
		default:
			_ = json.NewEncoder(&buf).Encode(v)
		}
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

func TestAuthMiddleware_MissingHeader(t *testing.T) {
	r, _, _, _ := setupTestRouter(t)

	rec := performRequest(r, http.MethodGet, "/v1"+EndpointMe, nil, "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestAuthMiddleware_InvalidFormat(t *testing.T) {
	r, _, _, _ := setupTestRouter(t)

	for _, header := range []string{"Token abc", "Bearer ", "Bearer"} {
		req := httptest.NewRequest(http.MethodGet, "/v1"+EndpointMe, nil)
		req.Header.Set("Authorization", header)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	}
}

func TestAuthMiddleware_InvalidOrExpiredToken(t *testing.T) {
	r, _, _, tm := setupTestRouter(t)

	rec := performRequest(r, http.MethodGet, "/v1"+EndpointMe, nil, "invalid.paseto.token")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	expired, err := tm.GenerateAccessToken(uuid.New(), -1*time.Second)
	require.NoError(t, err)
	rec = performRequest(r, http.MethodGet, "/v1"+EndpointMe, nil, expired)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestAuthMiddleware_ValidToken(t *testing.T) {
	r, _, repo, tm := setupTestRouter(t)
	u, err := repo.CreateUserWithOAuth(context.Background(), "u@gmail.com", "User", nil, providerGoogle, "sub-1")
	require.NoError(t, err)

	tok, err := tm.GenerateAccessToken(u.ID, 15*time.Minute)
	require.NoError(t, err)

	rec := performRequest(r, http.MethodGet, "/v1"+EndpointMe, nil, tok)
	assert.Equal(t, http.StatusOK, rec.Code)

	var got User
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	assert.Equal(t, u.ID, got.ID)
}

func TestHandleGoogleLogin_Success(t *testing.T) {
	r, _, _, _ := setupTestRouter(t)

	rec := performRequest(r, http.MethodPost, "/v1"+EndpointAuthGoogle, map[string]string{
		"id_token": "valid-google-token",
	}, "")
	require.Equal(t, http.StatusOK, rec.Code)

	var resp authResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.NotNil(t, resp.User)
	assert.Equal(t, "doguhan@gmail.com", resp.User.Email)
	assert.NotEmpty(t, resp.AccessToken)
	assert.NotEmpty(t, resp.RefreshToken)
	assert.Equal(t, int64(900), resp.ExpiresIn)
	assert.NotContains(t, rec.Body.String(), "fcm_token")
}

func TestHandleGoogleLogin_InvalidToken(t *testing.T) {
	r, _, _, _ := setupTestRouter(t)

	rec := performRequest(r, http.MethodPost, "/v1"+EndpointAuthGoogle, map[string]string{
		"id_token": "bad-token",
	}, "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Contains(t, rec.Body.String(), "error")
}

func TestHandleGoogleLogin_BadJSONAndUnknownFields(t *testing.T) {
	r, _, _, _ := setupTestRouter(t)

	rec := performRequest(r, http.MethodPost, "/v1"+EndpointAuthGoogle, "{invalid-json", "")
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	rec = performRequest(r, http.MethodPost, "/v1"+EndpointAuthGoogle, `{"id_token":"valid-google-token","extra":1}`, "")
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandleRefresh_Success(t *testing.T) {
	r, _, _, _ := setupTestRouter(t)

	loginRec := performRequest(r, http.MethodPost, "/v1"+EndpointAuthGoogle, map[string]string{
		"id_token": "valid-google-token",
	}, "")
	require.Equal(t, http.StatusOK, loginRec.Code)

	var loginResp authResponse
	require.NoError(t, json.Unmarshal(loginRec.Body.Bytes(), &loginResp))

	refreshRec := performRequest(r, http.MethodPost, "/v1"+EndpointAuthRefresh, map[string]string{
		"refresh_token": loginResp.RefreshToken,
	}, "")
	require.Equal(t, http.StatusOK, refreshRec.Code)

	var pair TokenPair
	require.NoError(t, json.Unmarshal(refreshRec.Body.Bytes(), &pair))
	assert.NotEmpty(t, pair.AccessToken)
	assert.NotEmpty(t, pair.RefreshToken)
	assert.NotEqual(t, loginResp.RefreshToken, pair.RefreshToken)
}

func TestHandleRefresh_InvalidOrExpired(t *testing.T) {
	r, _, repo, tm := setupTestRouter(t)

	rec := performRequest(r, http.MethodPost, "/v1"+EndpointAuthRefresh, map[string]string{
		"refresh_token": "unknown-token",
	}, "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	// Expired refresh token
	loginRec := performRequest(r, http.MethodPost, "/v1"+EndpointAuthGoogle, map[string]string{
		"id_token": "valid-google-token",
	}, "")
	require.Equal(t, http.StatusOK, loginRec.Code)
	var loginResp authResponse
	require.NoError(t, json.Unmarshal(loginRec.Body.Bytes(), &loginResp))

	hash := tm.HashRefreshToken(loginResp.RefreshToken)
	repo.refreshTokens[hash].ExpiresAt = time.Now().Add(-1 * time.Hour)

	rec = performRequest(r, http.MethodPost, "/v1"+EndpointAuthRefresh, map[string]string{
		"refresh_token": loginResp.RefreshToken,
	}, "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestHandleLogout_Success(t *testing.T) {
	r, _, _, _ := setupTestRouter(t)

	loginRec := performRequest(r, http.MethodPost, "/v1"+EndpointAuthGoogle, map[string]string{
		"id_token": "valid-google-token",
	}, "")
	require.Equal(t, http.StatusOK, loginRec.Code)
	var loginResp authResponse
	require.NoError(t, json.Unmarshal(loginRec.Body.Bytes(), &loginResp))

	logoutRec := performRequest(r, http.MethodDelete, "/v1"+EndpointAuthLogout, map[string]string{
		"refresh_token": loginResp.RefreshToken,
	}, "")
	assert.Equal(t, http.StatusNoContent, logoutRec.Code)

	refreshRec := performRequest(r, http.MethodPost, "/v1"+EndpointAuthRefresh, map[string]string{
		"refresh_token": loginResp.RefreshToken,
	}, "")
	assert.Equal(t, http.StatusUnauthorized, refreshRec.Code)
}

func TestHandleGetMe_Success(t *testing.T) {
	r, _, _, _ := setupTestRouter(t)

	loginRec := performRequest(r, http.MethodPost, "/v1"+EndpointAuthGoogle, map[string]string{
		"id_token": "valid-google-token",
	}, "")
	require.Equal(t, http.StatusOK, loginRec.Code)
	var loginResp authResponse
	require.NoError(t, json.Unmarshal(loginRec.Body.Bytes(), &loginResp))

	meRec := performRequest(r, http.MethodGet, "/v1"+EndpointMe, nil, loginResp.AccessToken)
	require.Equal(t, http.StatusOK, meRec.Code)

	var got User
	require.NoError(t, json.Unmarshal(meRec.Body.Bytes(), &got))
	assert.Equal(t, "doguhan@gmail.com", got.Email)
	assert.Equal(t, "Doguhan", got.DisplayName)
}

func TestHandleUpdateMe_Success(t *testing.T) {
	r, _, _, _ := setupTestRouter(t)

	loginRec := performRequest(r, http.MethodPost, "/v1"+EndpointAuthGoogle, map[string]string{
		"id_token": "valid-google-token",
	}, "")
	require.Equal(t, http.StatusOK, loginRec.Code)
	var loginResp authResponse
	require.NoError(t, json.Unmarshal(loginRec.Body.Bytes(), &loginResp))

	n4 := int16(4)
	updateRec := performRequest(r, http.MethodPut, "/v1"+EndpointMe, UpdateProfileParams{
		DisplayName:   "Kenji",
		Timezone:      "Asia/Tokyo",
		TargetJLPT:    &n4,
		DailyNewCards: 25,
		NotifyEnabled: true,
		NotifyHour:    21,
	}, loginResp.AccessToken)
	require.Equal(t, http.StatusOK, updateRec.Code)

	var updated User
	require.NoError(t, json.Unmarshal(updateRec.Body.Bytes(), &updated))
	assert.Equal(t, "Kenji", updated.DisplayName)
	assert.Equal(t, "Asia/Tokyo", updated.Timezone)
	require.NotNil(t, updated.TargetJLPT)
	assert.Equal(t, int16(4), *updated.TargetJLPT)
	assert.Equal(t, 25, updated.DailyNewCards)
	assert.True(t, updated.NotifyEnabled)
	assert.Equal(t, int16(21), updated.NotifyHour)
}

func TestHandleUpdateMe_ValidationErrors(t *testing.T) {
	r, _, _, _ := setupTestRouter(t)

	loginRec := performRequest(r, http.MethodPost, "/v1"+EndpointAuthGoogle, map[string]string{
		"id_token": "valid-google-token",
	}, "")
	require.Equal(t, http.StatusOK, loginRec.Code)
	var loginResp authResponse
	require.NoError(t, json.Unmarshal(loginRec.Body.Bytes(), &loginResp))

	rec := performRequest(r, http.MethodPut, "/v1"+EndpointMe, UpdateProfileParams{
		DisplayName:   "Kenji",
		Timezone:      "Invalid/Zone",
		DailyNewCards: 20,
		NotifyHour:    20,
	}, loginResp.AccessToken)
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	rec = performRequest(r, http.MethodPut, "/v1"+EndpointMe, UpdateProfileParams{
		DisplayName:   "Kenji",
		Timezone:      "UTC",
		DailyNewCards: 20,
		NotifyHour:    25,
	}, loginResp.AccessToken)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}


func TestHandleUpdateFCMToken(t *testing.T) {
	r, _, repo, _ := setupTestRouter(t)

	// Unauthenticated
	rec := performRequest(r, http.MethodPut, "/v1"+EndpointMeFCMToken, map[string]string{
		"fcm_token": "tok-1",
	}, "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	loginRec := performRequest(r, http.MethodPost, "/v1"+EndpointAuthGoogle, map[string]string{
		"id_token": "valid-google-token",
	}, "")
	require.Equal(t, http.StatusOK, loginRec.Code)
	var loginResp authResponse
	require.NoError(t, json.Unmarshal(loginRec.Body.Bytes(), &loginResp))

	// Empty token -> 400
	rec = performRequest(r, http.MethodPut, "/v1"+EndpointMeFCMToken, map[string]string{
		"fcm_token": "   ",
	}, loginResp.AccessToken)
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	// Valid token -> 204 and saved on user
	rec = performRequest(r, http.MethodPut, "/v1"+EndpointMeFCMToken, map[string]string{
		"fcm_token": "fcm-device-xyz",
	}, loginResp.AccessToken)
	assert.Equal(t, http.StatusNoContent, rec.Code)
	saved, err := repo.GetUserByID(context.Background(), loginResp.User.ID)
	require.NoError(t, err)
	require.NotNil(t, saved.FCMToken)
	assert.Equal(t, "fcm-device-xyz", *saved.FCMToken)
}


type mockStatsStore struct {
	summary *UserStatsSummary
}

func (m *mockStatsStore) GetStatsSummary(_ context.Context, _ uuid.UUID) (*UserStatsSummary, error) {
	if m.summary == nil {
		return &UserStatsSummary{}, nil
	}
	return m.summary, nil
}

func TestHandleGetMeStats(t *testing.T) {
	tm, err := NewTokenManager(testPasetoSecret)
	require.NoError(t, err)

	userID := uuid.New()
	token, err := tm.GenerateAccessToken(userID, time.Minute)
	require.NoError(t, err)

	now := time.Now().UTC().Truncate(time.Second)
	lh := NewLeaderboardHandler(nil, nil, tm)
	lh.stats = &mockStatsStore{
		summary: &UserStatsSummary{
			TotalXP:       420,
			CurrentStreak: 7,
			LongestStreak: 14,
			LastReviewAt:  &now,
			TotalCards:    50,
			DueCards:      12,
			LearnedCards:  30,
		},
	}

	r := chi.NewRouter()
	r.Route("/v1", lh.RegisterRoutes)

	// Unauthenticated -> 401
	rec := performRequest(r, http.MethodGet, "/v1"+EndpointMeStats, nil, "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	// Active user -> 200 OK with stats summary
	rec = performRequest(r, http.MethodGet, "/v1"+EndpointMeStats, nil, token)
	require.Equal(t, http.StatusOK, rec.Code)
	var got UserStatsSummary
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	assert.Equal(t, 420, got.TotalXP)
	assert.Equal(t, 7, got.CurrentStreak)
	assert.Equal(t, 14, got.LongestStreak)
	assert.Equal(t, 50, got.TotalCards)
	assert.Equal(t, 12, got.DueCards)
	assert.Equal(t, 30, got.LearnedCards)

	// New user (zero stats) -> 200 OK with zeroes
	lh.stats = &mockStatsStore{}
	rec = performRequest(r, http.MethodGet, "/v1"+EndpointMeStats, nil, token)
	require.Equal(t, http.StatusOK, rec.Code)
	var empty UserStatsSummary
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &empty))
	assert.Equal(t, 0, empty.TotalXP)
	assert.Equal(t, 0, empty.TotalCards)
}
