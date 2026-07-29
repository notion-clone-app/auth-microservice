package authentication

import (
	"context"
	"testing"
	"time"

	"github.com/notion-clone-app/auth-microservice/internal/domain/session"
	domain "github.com/notion-clone-app/auth-microservice/internal/domain/user"
)

type sessionRepositoryStub struct {
	rotated *session.Session
	fromID  string
	userID  string
	toID    string
	deleted string
}

func (s *sessionRepositoryStub) Rotate(_ context.Context, currentID, userID, nextID string) (*session.Session, error) {
	s.fromID, s.userID, s.toID = currentID, userID, nextID
	return s.rotated, nil
}

func (s *sessionRepositoryStub) Delete(_ context.Context, sessionID string) error {
	s.deleted = sessionID
	return nil
}

type userRepositoryStub struct{ user *domain.User }

func (u userRepositoryStub) GetByID(context.Context, string) (*domain.User, error) {
	return u.user, nil
}

type tokenProviderStub struct{}

func (tokenProviderStub) VerifyRefreshToken(string) (session.RefreshTokenClaims, error) {
	return session.RefreshTokenClaims{SessionID: "old-session", UserID: "user-1"}, nil
}
func (tokenProviderStub) SignAccessToken(sessionID, _ string) (string, error) {
	return "access:" + sessionID, nil
}
func (tokenProviderStub) SignRefreshToken(sessionID, _ string, _ time.Time) (string, error) {
	return "refresh:" + sessionID, nil
}

type uuidStub struct{}

func (uuidStub) Generate() string { return "next-session" }

func TestRefreshRotatesServerSession(t *testing.T) {
	rotated, err := session.RestoreSession(
		"next-session", "user-1", "1", time.Now().Add(-time.Hour), time.Now().Add(time.Hour),
	)
	if err != nil {
		t.Fatal(err)
	}
	sessions := &sessionRepositoryStub{rotated: rotated}
	useCase := New(sessions, userRepositoryStub{}, tokenProviderStub{}, uuidStub{}, 15*time.Minute)

	result, err := useCase.Refresh(context.Background(), "refresh-token")
	if err != nil {
		t.Fatal(err)
	}
	if sessions.fromID != "old-session" || sessions.toID != "next-session" {
		t.Fatalf("rotation = %q -> %q", sessions.fromID, sessions.toID)
	}
	if sessions.userID != "user-1" {
		t.Fatalf("rotation user = %q", sessions.userID)
	}
	if result.AccessToken != "access:next-session" || result.RefreshToken != "refresh:next-session" {
		t.Fatalf("unexpected tokens: %#v", result)
	}
}

func TestLogoutRevokesServerSession(t *testing.T) {
	sessions := &sessionRepositoryStub{}
	useCase := New(sessions, userRepositoryStub{}, tokenProviderStub{}, uuidStub{}, 15*time.Minute)
	if err := useCase.Logout(context.Background(), "session-1"); err != nil {
		t.Fatal(err)
	}
	if sessions.deleted != "session-1" {
		t.Fatalf("deleted session = %q", sessions.deleted)
	}
}
