package session

import (
	"errors"
	"time"
)

var (
	ErrInvalidSessionInput = errors.New("invalid session input")
	ErrSessionExpired      = errors.New("session has expired")
)

type Session struct {
	id           string // Session ID (uuid)
	userID       string // Related user
	appID        string // Client app id
	refreshToken string
	createdAt    time.Time
	expiresAt    time.Time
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
