package user

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	providerGoogle = "google"

	defaultAccessTTL  = 15 * time.Minute
	defaultRefreshTTL = 30 * 24 * time.Hour
)

// Service implements authentication, session management, and profile operations.
type Service struct {
	repo           Repository
	tokenManager   *TokenManager
	googleVerifier GoogleVerifier
	accessTTL      time.Duration
	refreshTTL     time.Duration
}

// NewService creates a new user Service.
func NewService(repo Repository, tokenManager *TokenManager, googleVerifier GoogleVerifier) *Service {
	return &Service{
		repo:           repo,
		tokenManager:   tokenManager,
		googleVerifier: googleVerifier,
		accessTTL:      defaultAccessTTL,
		refreshTTL:     defaultRefreshTTL,
	}
}

// LoginWithGoogle verifies a Google ID token, finds or creates the user, and issues a token pair.
func (s *Service) LoginWithGoogle(ctx context.Context, idToken string) (*User, *TokenPair, error) {
	if s.googleVerifier == nil {
		return nil, nil, ErrInvalidGoogleToken
	}

	claims, err := s.googleVerifier.VerifyIDToken(ctx, idToken)
	if err != nil {
		return nil, nil, err
	}

	email := strings.ToLower(strings.TrimSpace(claims.Email))
	user, err := s.repo.FindUserByOAuth(ctx, providerGoogle, claims.Sub)
	if err != nil {
		if !errors.Is(err, ErrUserNotFound) {
			return nil, nil, fmt.Errorf("find user by oauth: %w", err)
		}

		user, err = s.findOrCreateGoogleUser(ctx, email, claims)
		if err != nil {
			return nil, nil, err
		}
	}

	pair, err := s.issueTokenPair(ctx, user.ID)
	if err != nil {
		return nil, nil, err
	}

	return user, pair, nil
}

func (s *Service) findOrCreateGoogleUser(ctx context.Context, email string, claims *GoogleClaims) (*User, error) {
	existing, err := s.repo.FindUserByEmail(ctx, email)
	if err == nil {
		if linkErr := s.repo.LinkOAuthAccount(ctx, existing.ID, providerGoogle, claims.Sub); linkErr != nil {
			return nil, fmt.Errorf("link oauth account: %w", linkErr)
		}
		return existing, nil
	}
	if !errors.Is(err, ErrUserNotFound) {
		return nil, fmt.Errorf("find user by email: %w", err)
	}

	displayName := strings.TrimSpace(claims.Name)
	if displayName == "" {
		if before, _, ok := strings.Cut(email, "@"); ok && before != "" {
			displayName = before
		} else {
			displayName = "Learner"
		}
	}

	var avatarURL *string
	if pic := strings.TrimSpace(claims.Picture); pic != "" {
		avatarURL = &pic
	}

	created, err := s.repo.CreateUserWithOAuth(ctx, email, displayName, avatarURL, providerGoogle, claims.Sub)
	if err != nil {
		return nil, fmt.Errorf("create user with oauth: %w", err)
	}
	return created, nil
}

// DevLogin is a development-only helper to obtain tokens without a real Google ID token.
func (s *Service) DevLogin(ctx context.Context, email string) (*User, *TokenPair, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))
	if _, err := mail.ParseAddress(normalized); err != nil {
		return nil, nil, ErrInvalidEmail
	}

	user, err := s.repo.FindUserByEmail(ctx, normalized)
	if err != nil {
		if !errors.Is(err, ErrUserNotFound) {
			return nil, nil, fmt.Errorf("find user by email: %w", err)
		}

		name, _, _ := strings.Cut(normalized, "@")
		if name == "" {
			name = "Dev User"
		}
		user, err = s.repo.CreateUserWithOAuth(ctx, normalized, name, nil, "dev", normalized)
		if err != nil {
			return nil, nil, fmt.Errorf("create dev user: %w", err)
		}
	}

	pair, err := s.issueTokenPair(ctx, user.ID)
	if err != nil {
		return nil, nil, err
	}
	return user, pair, nil
}

// RefreshToken validates a refresh token, rotates it, and returns a new TokenPair.
func (s *Service) RefreshToken(ctx context.Context, rawRefreshToken string) (*TokenPair, error) {
	if strings.TrimSpace(rawRefreshToken) == "" {
		return nil, ErrInvalidToken
	}

	hash := s.tokenManager.HashRefreshToken(rawRefreshToken)
	stored, err := s.repo.GetRefreshTokenByHash(ctx, hash)
	if err != nil {
		return nil, err
	}

	if err := s.repo.DeleteRefreshTokenByHash(ctx, hash); err != nil {
		return nil, fmt.Errorf("delete rotated refresh token: %w", err)
	}

	if time.Now().After(stored.ExpiresAt) {
		return nil, ErrTokenExpired
	}

	return s.issueTokenPair(ctx, stored.UserID)
}

// Logout invalidates the given refresh token.
func (s *Service) Logout(ctx context.Context, rawRefreshToken string) error {
	if strings.TrimSpace(rawRefreshToken) == "" {
		return ErrInvalidToken
	}
	hash := s.tokenManager.HashRefreshToken(rawRefreshToken)
	return s.repo.DeleteRefreshTokenByHash(ctx, hash)
}

// GetProfile returns the user profile for the given user ID.
func (s *Service) GetProfile(ctx context.Context, userID uuid.UUID) (*User, error) {
	return s.repo.GetUserByID(ctx, userID)
}

// UpdateProfile validates and updates mutable user preferences.
func (s *Service) UpdateProfile(ctx context.Context, userID uuid.UUID, params UpdateProfileParams) (*User, error) {
	params.DisplayName = strings.TrimSpace(params.DisplayName)
	if params.DisplayName == "" {
		return nil, ErrInvalidDisplayName
	}

	if _, err := time.LoadLocation(params.Timezone); err != nil || strings.TrimSpace(params.Timezone) == "" {
		return nil, ErrInvalidTimezone
	}

	if params.NotifyHour < 0 || params.NotifyHour > 23 {
		return nil, ErrInvalidNotifyHour
	}

	if params.TargetJLPT != nil && (*params.TargetJLPT < 1 || *params.TargetJLPT > 5) {
		return nil, ErrInvalidTargetJLPT
	}

	if params.DailyNewCards < 1 || params.DailyNewCards > 200 {
		return nil, ErrInvalidDailyCards
	}

	return s.repo.UpdatePreferences(ctx, userID, params)
}

func (s *Service) issueTokenPair(ctx context.Context, userID uuid.UUID) (*TokenPair, error) {
	accessToken, err := s.tokenManager.GenerateAccessToken(userID, s.accessTTL)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	rawRefresh, refreshHash, err := s.tokenManager.GenerateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	expiresAt := time.Now().Add(s.refreshTTL)
	if err := s.repo.SaveRefreshToken(ctx, userID, refreshHash, expiresAt); err != nil {
		return nil, fmt.Errorf("save refresh token: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		ExpiresIn:    int64(s.accessTTL.Seconds()),
	}, nil
}
