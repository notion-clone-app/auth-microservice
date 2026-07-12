package jwt

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenSigner struct {
	secret          []byte
	accessDuration  time.Duration
	refreshDuration time.Duration
}

func NewTokenSigner(secret string, accessDuration, refreshDuration time.Duration) *TokenSigner {
	return &TokenSigner{
		secret:          []byte(secret),
		accessDuration:  accessDuration,
		refreshDuration: refreshDuration,
	}
}

func (s *TokenSigner) SignAccessToken(sessionID, userID string) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID,
		"sid": sessionID,
		"exp": time.Now().Add(s.accessDuration).Unix(),
		"iat": time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}

func (s *TokenSigner) SignRefreshToken(sessionID string, userID string) (string, error) {
	claims := jwt.MapClaims{
		"jti": sessionID,
		"sub": userID,
		"exp": time.Now().Add(s.refreshDuration).Unix(),
		"iat": time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}
