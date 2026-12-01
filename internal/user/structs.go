package user

import (
	"time"

	"github.com/google/uuid"
)

// User represents an application user profile.
type User struct {
	ID            uuid.UUID `json:"id"`
	Email         string    `json:"email"`
	DisplayName   string    `json:"display_name"`
	AvatarURL     *string   `json:"avatar_url,omitempty"`
	Timezone      string    `json:"timezone"`
	TargetJLPT    *int16    `json:"target_jlpt,omitempty"`
	DailyNewCards int       `json:"daily_new_cards"`
	NotifyEnabled bool      `json:"notify_enabled"`
	NotifyHour    int16     `json:"notify_hour"`
	FCMToken      *string   `json:"-"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// OAuthAccount links an external identity provider (e.g., Google, Apple) to a User.
type OAuthAccount struct {
	ID             uuid.UUID
	UserID         uuid.UUID
	Provider       string
	ProviderUserID string
	CreatedAt      time.Time
}

// RefreshToken stores a hashed refresh token for session renewal.
type RefreshToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	CreatedAt time.Time
}

// TokenPair is returned to clients upon authentication or token refresh.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// GoogleClaims holds verified identity claims extracted from a Google ID token.
type GoogleClaims struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

// UpdateProfileParams holds mutable user profile and learning preference fields.
type UpdateProfileParams struct {
	DisplayName   string `json:"display_name"`
	Timezone      string `json:"timezone"`
	TargetJLPT    *int16 `json:"target_jlpt"`
	DailyNewCards int    `json:"daily_new_cards"`
	NotifyEnabled bool   `json:"notify_enabled"`
	NotifyHour    int16  `json:"notify_hour"`
}

type googleLoginRequest struct {
	IDToken string `json:"id_token"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type updateFCMTokenRequest struct {
	FCMToken string `json:"fcm_token"`
}

// UserStatsSummary aggregates XP, streak, and card progress counts for GET /v1/me/stats.
type UserStatsSummary struct {
	TotalXP       int        `json:"total_xp"`
	CurrentStreak int        `json:"current_streak"`
	LongestStreak int        `json:"longest_streak"`
	LastReviewAt  *time.Time `json:"last_review_at,omitempty"`
	TotalCards    int        `json:"total_cards"`
	DueCards      int        `json:"due_cards"`
	LearnedCards  int        `json:"learned_cards"`
}

type authResponse struct {
	User         *User  `json:"user"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}
