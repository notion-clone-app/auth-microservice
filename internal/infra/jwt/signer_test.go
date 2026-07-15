package jwt

import (
	"errors"
	"testing"
	"time"
)

func TestRefreshTokenRoundTrip(t *testing.T) {
	signer := NewTokenSigner("01234567890123456789012345678901", 15*time.Minute, 24*time.Hour)
	raw, err := signer.SignRefreshToken("session-1", "user-1", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	claims, err := signer.VerifyRefreshToken(raw)
	if err != nil {
		t.Fatal(err)
	}
	if claims.SessionID != "session-1" || claims.UserID != "user-1" {
		t.Fatalf("claims = %#v", claims)
	}
}

func TestRefreshTokenRejectsExpiredToken(t *testing.T) {
	signer := NewTokenSigner("01234567890123456789012345678901", 15*time.Minute, 24*time.Hour)
	raw, err := signer.SignRefreshToken("session-1", "user-1", time.Now().Add(-time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	_, err = signer.VerifyRefreshToken(raw)
	if !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("VerifyRefreshToken() error = %v", err)
	}
}
