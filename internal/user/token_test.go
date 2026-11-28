package user

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testPasetoSecret = "0123456789abcdef0123456789abcdef"

func TestNewTokenManager_SecretValidation(t *testing.T) {
	_, err := NewTokenManager("short-secret")
	require.Error(t, err)

	tm, err := NewTokenManager(testPasetoSecret)
	require.NoError(t, err)
	require.NotNil(t, tm)
}

func TestAccessToken_GenerateAndValidate(t *testing.T) {
	tm, err := NewTokenManager(testPasetoSecret)
	require.NoError(t, err)

	userID := uuid.New()
	token, err := tm.GenerateAccessToken(userID, 15*time.Minute)
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	gotID, err := tm.ValidateAccessToken(token)
	require.NoError(t, err)
	assert.Equal(t, userID, gotID)

	// Different secret key must fail verification.
	otherTM, err := NewTokenManager("abcdef0123456789abcdef0123456789")
	require.NoError(t, err)
	_, err = otherTM.ValidateAccessToken(token)
	assert.ErrorIs(t, err, ErrInvalidToken)

	// Expired token must fail verification.
	expiredToken, err := tm.GenerateAccessToken(userID, -1*time.Second)
	require.NoError(t, err)
	_, err = tm.ValidateAccessToken(expiredToken)
	assert.ErrorIs(t, err, ErrInvalidToken)

	// Malformed token must fail verification.
	_, err = tm.ValidateAccessToken("not-a-paseto-token")
	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestRefreshToken_GenerationAndHash(t *testing.T) {
	tm, err := NewTokenManager(testPasetoSecret)
	require.NoError(t, err)

	raw1, hash1, err := tm.GenerateRefreshToken()
	require.NoError(t, err)
	assert.NotEmpty(t, raw1)
	assert.Len(t, hash1, 64)
	assert.Equal(t, hash1, tm.HashRefreshToken(raw1))

	raw2, hash2, err := tm.GenerateRefreshToken()
	require.NoError(t, err)
	assert.NotEqual(t, raw1, raw2)
	assert.NotEqual(t, hash1, hash2)
}
