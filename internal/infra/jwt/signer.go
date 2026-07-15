package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/notion-clone-app/auth-microservice/internal/domain/session"
)

var ErrInvalidRefreshToken = errors.New("invalid refresh token")

type TokenSigner struct {
	secret         []byte
	accessDuration time.Duration
}

func NewTokenSigner(secret string, accessDuration, _ time.Duration) *TokenSigner {
	return &TokenSigner{
		secret:         []byte(secret),
		accessDuration: accessDuration,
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

func (s *TokenSigner) SignRefreshToken(sessionID, userID string, expiresAt time.Time) (string, error) {
	claims := jwt.MapClaims{
		"jti": sessionID,
		"sub": userID,
		"exp": expiresAt.Unix(),
		"iat": time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}

func (s *TokenSigner) VerifyRefreshToken(raw string) (session.RefreshTokenClaims, error) {
	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(
		raw,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, ErrInvalidRefreshToken
			}
			return s.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil || !token.Valid || claims.ID == "" || claims.Subject == "" {
		return session.RefreshTokenClaims{}, ErrInvalidRefreshToken
	}
	return session.RefreshTokenClaims{SessionID: claims.ID, UserID: claims.Subject}, nil
}
