package user

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockRepo struct {
	usersByID     map[uuid.UUID]*User
	usersByEmail  map[string]*User
	oauthIndex    map[string]uuid.UUID // "provider:sub" -> userID
	refreshTokens map[string]*RefreshToken
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		usersByID:     make(map[uuid.UUID]*User),
		usersByEmail:  make(map[string]*User),
		oauthIndex:    make(map[string]uuid.UUID),
		refreshTokens: make(map[string]*RefreshToken),
	}
}

func oauthKey(provider, sub string) string {
	return fmt.Sprintf("%s:%s", provider, sub)
}

func (m *mockRepo) FindUserByOAuth(_ context.Context, provider, providerUserID string) (*User, error) {
	uid, ok := m.oauthIndex[oauthKey(provider, providerUserID)]
	if !ok {
		return nil, ErrUserNotFound
	}
	u, ok := m.usersByID[uid]
	if !ok {
		return nil, ErrUserNotFound
	}
	return u, nil
}

func (m *mockRepo) FindUserByEmail(_ context.Context, email string) (*User, error) {
	u, ok := m.usersByEmail[email]
	if !ok {
		return nil, ErrUserNotFound
	}
	return u, nil
}

func (m *mockRepo) CreateUserWithOAuth(_ context.Context, email, displayName string, avatarURL *string, provider, providerUserID string) (*User, error) {
	now := time.Now()
	u := &User{
		ID:            uuid.New(),
		Email:         email,
		DisplayName:   displayName,
		AvatarURL:     avatarURL,
		Timezone:      "UTC",
		DailyNewCards: 20,
		NotifyEnabled: false,
		NotifyHour:    20,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	m.usersByID[u.ID] = u
	m.usersByEmail[email] = u
	m.oauthIndex[oauthKey(provider, providerUserID)] = u.ID
	return u, nil
}

func (m *mockRepo) LinkOAuthAccount(_ context.Context, userID uuid.UUID, provider, providerUserID string) error {
	m.oauthIndex[oauthKey(provider, providerUserID)] = userID
	return nil
}

func (m *mockRepo) GetUserByID(_ context.Context, id uuid.UUID) (*User, error) {
	u, ok := m.usersByID[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	return u, nil
}

func (m *mockRepo) UpdatePreferences(_ context.Context, id uuid.UUID, params UpdateProfileParams) (*User, error) {
	u, ok := m.usersByID[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	u.DisplayName = params.DisplayName
	u.Timezone = params.Timezone
	u.TargetJLPT = params.TargetJLPT
	u.DailyNewCards = params.DailyNewCards
	u.NotifyEnabled = params.NotifyEnabled
	u.NotifyHour = params.NotifyHour
	u.UpdatedAt = time.Now()
	return u, nil
}

func (m *mockRepo) UpdateFCMToken(_ context.Context, id uuid.UUID, fcmToken string) error {
	u, ok := m.usersByID[id]
	if !ok {
		return ErrUserNotFound
	}
	tok := fcmToken
	u.FCMToken = &tok
	u.UpdatedAt = time.Now()
	return nil
}

func (m *mockRepo) SaveRefreshToken(_ context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) error {
	m.refreshTokens[tokenHash] = &RefreshToken{
		ID:        uuid.New(),
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now(),
	}
	return nil
}

func (m *mockRepo) GetRefreshTokenByHash(_ context.Context, tokenHash string) (*RefreshToken, error) {
	rt, ok := m.refreshTokens[tokenHash]
	if !ok {
		return nil, ErrInvalidToken
	}
	return rt, nil
}

func (m *mockRepo) DeleteRefreshTokenByHash(_ context.Context, tokenHash string) error {
	delete(m.refreshTokens, tokenHash)
	return nil
}

type mockGoogleVerifier struct {
	tokens map[string]*GoogleClaims
}

func (m *mockGoogleVerifier) VerifyIDToken(_ context.Context, idToken string) (*GoogleClaims, error) {
	claims, ok := m.tokens[idToken]
	if !ok {
		return nil, ErrInvalidGoogleToken
	}
	return claims, nil
}

func newTestService(t *testing.T, verifier GoogleVerifier) (*Service, *mockRepo, *TokenManager) {
	t.Helper()
	repo := newMockRepo()
	tm, err := NewTokenManager(testPasetoSecret)
	require.NoError(t, err)
	return NewService(repo, tm, verifier), repo, tm
}

func TestLoginWithGoogle_NewUser(t *testing.T) {
	verifier := &mockGoogleVerifier{
		tokens: map[string]*GoogleClaims{
			"valid-token": {
				Sub:           "google-sub-123",
				Email:         " Test@Gmail.com ",
				EmailVerified: true,
				Name:          "Doguhan",
				Picture:       "https://example.com/avatar.png",
			},
		},
	}
	svc, repo, tm := newTestService(t, verifier)

	u, pair, err := svc.LoginWithGoogle(context.Background(), "valid-token")
	require.NoError(t, err)
	assert.Equal(t, "test@gmail.com", u.Email)
	assert.Equal(t, "Doguhan", u.DisplayName)
	require.NotNil(t, u.AvatarURL)
	assert.Equal(t, "https://example.com/avatar.png", *u.AvatarURL)

	assert.NotEmpty(t, pair.AccessToken)
	assert.NotEmpty(t, pair.RefreshToken)
	assert.Equal(t, int64(900), pair.ExpiresIn)

	gotID, err := tm.ValidateAccessToken(pair.AccessToken)
	require.NoError(t, err)
	assert.Equal(t, u.ID, gotID)
	assert.Len(t, repo.usersByID, 1)
}

func TestLoginWithGoogle_EmptyDisplayNameFallback(t *testing.T) {
	verifier := &mockGoogleVerifier{
		tokens: map[string]*GoogleClaims{
			"no-name": {
				Sub:           "google-sub-456",
				Email:         "tanaka@gmail.com",
				EmailVerified: true,
				Name:          "   ",
			},
		},
	}
	svc, _, _ := newTestService(t, verifier)

	u, _, err := svc.LoginWithGoogle(context.Background(), "no-name")
	require.NoError(t, err)
	assert.Equal(t, "tanaka", u.DisplayName)
	assert.Nil(t, u.AvatarURL)
}

func TestLoginWithGoogle_ReturningUserByOAuth(t *testing.T) {
	verifier := &mockGoogleVerifier{
		tokens: map[string]*GoogleClaims{
			"tok": {
				Sub:           "google-sub-123",
				Email:         "doguhan@gmail.com",
				EmailVerified: true,
				Name:          "Doguhan",
			},
		},
	}
	svc, repo, _ := newTestService(t, verifier)

	u1, _, err := svc.LoginWithGoogle(context.Background(), "tok")
	require.NoError(t, err)

	u2, _, err := svc.LoginWithGoogle(context.Background(), "tok")
	require.NoError(t, err)

	assert.Equal(t, u1.ID, u2.ID)
	assert.Len(t, repo.usersByID, 1)
}

func TestLoginWithGoogle_LinkExistingEmailUser(t *testing.T) {
	verifier := &mockGoogleVerifier{
		tokens: map[string]*GoogleClaims{
			"google-tok": {
				Sub:           "new-google-sub",
				Email:         "existing@gmail.com",
				EmailVerified: true,
				Name:          "Existing User",
			},
		},
	}
	svc, repo, _ := newTestService(t, verifier)

	existing, err := repo.CreateUserWithOAuth(context.Background(), "existing@gmail.com", "Existing User", nil, "apple", "apple-sub-1")
	require.NoError(t, err)

	u, _, err := svc.LoginWithGoogle(context.Background(), "google-tok")
	require.NoError(t, err)
	assert.Equal(t, existing.ID, u.ID)
	assert.Len(t, repo.usersByID, 1)
	assert.Equal(t, existing.ID, repo.oauthIndex[oauthKey(providerGoogle, "new-google-sub")])
}

func TestLoginWithGoogle_InvalidToken(t *testing.T) {
	verifier := &mockGoogleVerifier{tokens: map[string]*GoogleClaims{}}
	svc, repo, _ := newTestService(t, verifier)

	_, _, err := svc.LoginWithGoogle(context.Background(), "bad-token")
	assert.ErrorIs(t, err, ErrInvalidGoogleToken)
	assert.Empty(t, repo.usersByID)
}

func TestRefreshToken_RotationSuccess(t *testing.T) {
	verifier := &mockGoogleVerifier{
		tokens: map[string]*GoogleClaims{
			"tok": {Sub: "sub-1", Email: "u@gmail.com", EmailVerified: true, Name: "User"},
		},
	}
	svc, _, _ := newTestService(t, verifier)

	_, pair1, err := svc.LoginWithGoogle(context.Background(), "tok")
	require.NoError(t, err)

	pair2, err := svc.RefreshToken(context.Background(), pair1.RefreshToken)
	require.NoError(t, err)
	assert.NotEqual(t, pair1.RefreshToken, pair2.RefreshToken)

	// Reusing rotated refresh token must fail.
	_, err = svc.RefreshToken(context.Background(), pair1.RefreshToken)
	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestRefreshToken_Expired(t *testing.T) {
	verifier := &mockGoogleVerifier{
		tokens: map[string]*GoogleClaims{
			"tok": {Sub: "sub-1", Email: "u@gmail.com", EmailVerified: true, Name: "User"},
		},
	}
	svc, repo, tm := newTestService(t, verifier)

	_, pair, err := svc.LoginWithGoogle(context.Background(), "tok")
	require.NoError(t, err)

	hash := tm.HashRefreshToken(pair.RefreshToken)
	repo.refreshTokens[hash].ExpiresAt = time.Now().Add(-1 * time.Hour)

	_, err = svc.RefreshToken(context.Background(), pair.RefreshToken)
	assert.ErrorIs(t, err, ErrTokenExpired)
	assert.Empty(t, repo.refreshTokens)
}

func TestRefreshToken_Empty(t *testing.T) {
	svc, _, _ := newTestService(t, nil)

	_, err := svc.RefreshToken(context.Background(), "   ")
	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestLogout(t *testing.T) {
	verifier := &mockGoogleVerifier{
		tokens: map[string]*GoogleClaims{
			"tok": {Sub: "sub-1", Email: "u@gmail.com", EmailVerified: true, Name: "User"},
		},
	}
	svc, _, _ := newTestService(t, verifier)

	_, pair, err := svc.LoginWithGoogle(context.Background(), "tok")
	require.NoError(t, err)

	require.NoError(t, svc.Logout(context.Background(), pair.RefreshToken))

	_, err = svc.RefreshToken(context.Background(), pair.RefreshToken)
	assert.ErrorIs(t, err, ErrInvalidToken)

	assert.ErrorIs(t, svc.Logout(context.Background(), ""), ErrInvalidToken)
}

func TestUpdateProfile_Validations(t *testing.T) {
	svc, repo, _ := newTestService(t, nil)
	u, err := repo.CreateUserWithOAuth(context.Background(), "u@gmail.com", "User", nil, providerGoogle, "sub-1")
	require.NoError(t, err)

	n4 := int16(4)
	updated, err := svc.UpdateProfile(context.Background(), u.ID, UpdateProfileParams{
		DisplayName:   "Kenji",
		Timezone:      "Asia/Tokyo",
		TargetJLPT:    &n4,
		DailyNewCards: 30,
		NotifyEnabled: true,
		NotifyHour:    21,
	})
	require.NoError(t, err)
	assert.Equal(t, "Kenji", updated.DisplayName)
	assert.Equal(t, "Asia/Tokyo", updated.Timezone)
	require.NotNil(t, updated.TargetJLPT)
	assert.Equal(t, int16(4), *updated.TargetJLPT)
	assert.Equal(t, 30, updated.DailyNewCards)
	assert.True(t, updated.NotifyEnabled)
	assert.Equal(t, int16(21), updated.NotifyHour)

	invalidN6 := int16(6)
	invalidN0 := int16(0)

	cases := []struct {
		name   string
		params UpdateProfileParams
		want   error
	}{
		{
			name:   "empty display name",
			params: UpdateProfileParams{DisplayName: "  ", Timezone: "UTC", DailyNewCards: 20, NotifyHour: 20},
			want:   ErrInvalidDisplayName,
		},
		{
			name:   "invalid timezone",
			params: UpdateProfileParams{DisplayName: "Kenji", Timezone: "Mars/Olympus", DailyNewCards: 20, NotifyHour: 20},
			want:   ErrInvalidTimezone,
		},
		{
			name:   "empty timezone",
			params: UpdateProfileParams{DisplayName: "Kenji", Timezone: "", DailyNewCards: 20, NotifyHour: 20},
			want:   ErrInvalidTimezone,
		},
		{
			name:   "notify hour negative",
			params: UpdateProfileParams{DisplayName: "Kenji", Timezone: "UTC", DailyNewCards: 20, NotifyHour: -1},
			want:   ErrInvalidNotifyHour,
		},
		{
			name:   "notify hour too high",
			params: UpdateProfileParams{DisplayName: "Kenji", Timezone: "UTC", DailyNewCards: 20, NotifyHour: 24},
			want:   ErrInvalidNotifyHour,
		},
		{
			name:   "target jlpt too low",
			params: UpdateProfileParams{DisplayName: "Kenji", Timezone: "UTC", TargetJLPT: &invalidN0, DailyNewCards: 20, NotifyHour: 20},
			want:   ErrInvalidTargetJLPT,
		},
		{
			name:   "target jlpt too high",
			params: UpdateProfileParams{DisplayName: "Kenji", Timezone: "UTC", TargetJLPT: &invalidN6, DailyNewCards: 20, NotifyHour: 20},
			want:   ErrInvalidTargetJLPT,
		},
		{
			name:   "daily cards too low",
			params: UpdateProfileParams{DisplayName: "Kenji", Timezone: "UTC", DailyNewCards: 0, NotifyHour: 20},
			want:   ErrInvalidDailyCards,
		},
		{
			name:   "daily cards too high",
			params: UpdateProfileParams{DisplayName: "Kenji", Timezone: "UTC", DailyNewCards: 201, NotifyHour: 20},
			want:   ErrInvalidDailyCards,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.UpdateProfile(context.Background(), u.ID, tc.params)
			assert.ErrorIs(t, err, tc.want)
		})
	}
}


func TestUpdateFCMToken(t *testing.T) {
	svc, repo, _ := newTestService(t, nil)
	u, err := repo.CreateUserWithOAuth(context.Background(), "fcm@gmail.com", "FCM User", nil, providerGoogle, "sub-fcm")
	require.NoError(t, err)

	require.NoError(t, svc.UpdateFCMToken(context.Background(), u.ID, "  device-token-123  "))
	require.NotNil(t, u.FCMToken)
	assert.Equal(t, "device-token-123", *u.FCMToken)

	assert.ErrorIs(t, svc.UpdateFCMToken(context.Background(), u.ID, "   "), ErrInvalidFCMToken)
	assert.ErrorIs(t, svc.UpdateFCMToken(context.Background(), uuid.New(), "tok"), ErrUserNotFound)
}
