package session

import (
	"errors"
	"time"
)

var (
	ErrInvalidSessionInput = errors.New("invalid session input")
	ErrSessionExpired      = errors.New("session has expired")
	ErrSessionNotFound     = errors.New("session not found")
)

type Session struct {
	id           string // Session ID (uuid)
	userID       string // Related user
	appID        string // Client app id
	refreshToken string
	createdAt    time.Time
	expiresAt    time.Time
}

type RefreshTokenClaims struct {
	SessionID string
	UserID    string
}

func RestoreSession(id, userID, appID string, createdAt, expiresAt time.Time) (*Session, error) {
	if id == "" || userID == "" || appID == "" || createdAt.IsZero() || expiresAt.IsZero() {
		return nil, ErrInvalidSessionInput
	}
	return &Session{id: id, userID: userID, appID: appID, createdAt: createdAt, expiresAt: expiresAt}, nil
}

func NewSession(id, userID, appID string, duration time.Duration) (*Session, error) {
	if id == "" || userID == "" || appID == "" || duration <= 0 {
		return nil, ErrInvalidSessionInput
	}

	now := time.Now()
	return &Session{
		id:        id,
		userID:    userID,
		appID:     appID,
		createdAt: now,
		expiresAt: now.Add(duration),
	}, nil
}

func (s *Session) IsValid() bool {
	return time.Now().Before(s.expiresAt)
}

func (s *Session) ID() string           { return s.id }
func (s *Session) ExpiresAt() time.Time { return s.expiresAt }
func (s *Session) UserID() string       { return s.userID }
func (s *Session) AppID() string        { return s.appID }
func (s *Session) CreatedAt() time.Time { return s.createdAt }
