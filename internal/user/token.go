package user

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"

	"aidanwoods.dev/go-paseto"
	"github.com/google/uuid"
)

const refreshTokenBytes = 32

// TokenManager handles PASETO v4.local access tokens and opaque refresh tokens.
type TokenManager struct {
	key paseto.V4SymmetricKey
}

// NewTokenManager derives a 32-byte PASETO v4 symmetric key from secretKey.
func NewTokenManager(secretKey string) (*TokenManager, error) {
	if len(secretKey) < 32 {
		return nil, fmt.Errorf("paseto secret key must be at least 32 bytes")
	}

	// Derive a fixed 32-byte key so secrets longer than 32 bytes preserve full entropy.
	sum := sha256.Sum256([]byte(secretKey))
	key, err := paseto.V4SymmetricKeyFromBytes(sum[:])
	if err != nil {
		return nil, fmt.Errorf("create paseto key: %w", err)
	}

	return &TokenManager{key: key}, nil
}

// GenerateAccessToken creates an encrypted PASETO v4.local token containing user_id.
func (tm *TokenManager) GenerateAccessToken(userID uuid.UUID, ttl time.Duration) (string, error) {
	now := time.Now()
	token := paseto.NewToken()
	token.SetIssuedAt(now)
	token.SetNotBefore(now)
	token.SetExpiration(now.Add(ttl))
	token.SetString("user_id", userID.String())

	return token.V4Encrypt(tm.key, nil), nil
}

// ValidateAccessToken decrypts and validates a PASETO v4.local token and returns the user ID.
func (tm *TokenManager) ValidateAccessToken(tokenStr string) (uuid.UUID, error) {
	parser := paseto.NewParser()
	parser.AddRule(paseto.NotExpired())
	parser.AddRule(paseto.ValidAt(time.Now()))

	parsed, err := parser.ParseV4Local(tm.key, tokenStr, nil)
	if err != nil {
		return uuid.Nil, ErrInvalidToken
	}

	userIDStr, err := parsed.GetString("user_id")
	if err != nil {
		return uuid.Nil, ErrInvalidToken
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return uuid.Nil, ErrInvalidToken
	}
	return userID, nil
}

// GenerateRefreshToken generates a cryptographically random token and its SHA-256 hex digest.
func (tm *TokenManager) GenerateRefreshToken() (raw string, hash string, err error) {
	buf := make([]byte, refreshTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("generate random bytes: %w", err)
	}

	raw = base64.RawURLEncoding.EncodeToString(buf)
	hash = tm.HashRefreshToken(raw)
	return raw, hash, nil
}

// HashRefreshToken returns the SHA-256 hex digest of a raw refresh token.
func (tm *TokenManager) HashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
