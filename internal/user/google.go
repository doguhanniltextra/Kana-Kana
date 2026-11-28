package user

import (
	"context"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"
)

const googleIssuerURL = "https://accounts.google.com"

// GoogleVerifier validates a Google OIDC ID token and extracts identity claims.
type GoogleVerifier interface {
	VerifyIDToken(ctx context.Context, idToken string) (*GoogleClaims, error)
}

// OIDCGoogleVerifier validates Google ID tokens using go-oidc and Google's cached JWKS.
type OIDCGoogleVerifier struct {
	verifier *oidc.IDTokenVerifier
}

// NewOIDCGoogleVerifier initializes the Google OIDC provider once at startup.
func NewOIDCGoogleVerifier(ctx context.Context, clientID string) (*OIDCGoogleVerifier, error) {
	provider, err := oidc.NewProvider(ctx, googleIssuerURL)
	if err != nil {
		return nil, fmt.Errorf("init google oidc provider: %w", err)
	}

	verifier := provider.Verifier(&oidc.Config{
		ClientID: clientID,
	})
	return &OIDCGoogleVerifier{verifier: verifier}, nil
}

// VerifyIDToken verifies signature, issuer, audience, and expiration of a Google ID token.
func (v *OIDCGoogleVerifier) VerifyIDToken(ctx context.Context, rawIDToken string) (*GoogleClaims, error) {
	if rawIDToken == "" {
		return nil, ErrInvalidGoogleToken
	}

	idToken, err := v.verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return nil, ErrInvalidGoogleToken
	}

	var claims GoogleClaims
	if err := idToken.Claims(&claims); err != nil {
		return nil, ErrInvalidGoogleToken
	}

	if claims.Sub == "" {
		claims.Sub = idToken.Subject
	}
	if claims.Sub == "" || claims.Email == "" || !claims.EmailVerified {
		return nil, ErrInvalidGoogleToken
	}

	return &claims, nil
}
