package authentication

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/notion-clone-app/auth-microservice/internal/domain/session"
	domain "github.com/notion-clone-app/auth-microservice/internal/domain/user"
)

var ErrUnauthenticated = errors.New("unauthenticated")

type RefreshResult struct {
	AccessToken      string
	RefreshToken     string
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
}

type sessionRepository interface {
	Rotate(ctx context.Context, currentID, userID, nextID string) (*session.Session, error)
	Delete(ctx context.Context, sessionID string) error
}

type userRepository interface {
	GetByID(ctx context.Context, id string) (*domain.User, error)
}

type tokenProvider interface {
	VerifyRefreshToken(raw string) (session.RefreshTokenClaims, error)
	SignAccessToken(sessionID, userID string) (string, error)
	SignRefreshToken(sessionID, userID string, expiresAt time.Time) (string, error)
}

type uuidGenerator interface {
	Generate() string
}

type UseCase struct {
	sessions  sessionRepository
	users     userRepository
	tokens    tokenProvider
	uuid      uuidGenerator
	accessTTL time.Duration
}

func New(
	sessions sessionRepository,
	users userRepository,
	tokens tokenProvider,
	uuid uuidGenerator,
	accessTTL time.Duration,
) *UseCase {
	return &UseCase{sessions: sessions, users: users, tokens: tokens, uuid: uuid, accessTTL: accessTTL}
}

func (uc *UseCase) Refresh(ctx context.Context, rawRefreshToken string) (RefreshResult, error) {
	claims, err := uc.tokens.VerifyRefreshToken(rawRefreshToken)
	if err != nil {
		return RefreshResult{}, ErrUnauthenticated
	}

	nextSessionID := uc.uuid.Generate()
	rotated, err := uc.sessions.Rotate(ctx, claims.SessionID, claims.UserID, nextSessionID)
	if err != nil {
		if errors.Is(err, session.ErrSessionNotFound) {
			return RefreshResult{}, ErrUnauthenticated
		}
		return RefreshResult{}, fmt.Errorf("rotate session: %w", err)
	}
	accessToken, err := uc.tokens.SignAccessToken(rotated.ID(), rotated.UserID())
	if err != nil {
		return RefreshResult{}, fmt.Errorf("sign access token: %w", err)
	}
	refreshToken, err := uc.tokens.SignRefreshToken(rotated.ID(), rotated.UserID(), rotated.ExpiresAt())
	if err != nil {
		return RefreshResult{}, fmt.Errorf("sign refresh token: %w", err)
	}

	return RefreshResult{
		AccessToken: accessToken, RefreshToken: refreshToken,
		AccessExpiresAt: time.Now().Add(uc.accessTTL), RefreshExpiresAt: rotated.ExpiresAt(),
	}, nil
}

func (uc *UseCase) Me(ctx context.Context, userID string) (*domain.User, error) {
	user, err := uc.users.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get current user: %w", err)
	}
	return user, nil
}

func (uc *UseCase) Logout(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return ErrUnauthenticated
	}
	if err := uc.sessions.Delete(ctx, sessionID); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}
