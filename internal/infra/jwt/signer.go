package jwt

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenSigner struct {
	secret         []byte
	accessDuration time.Duration
}

func NewTokenSigner(secret string, accessDuration time.Duration) *TokenSigner {
	return &TokenSigner{
		secret:         []byte(secret),
		accessDuration: accessDuration,
	}
}

func (s *TokenSigner) SignAccessToken(userID string) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID,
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
		"iat": time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}
