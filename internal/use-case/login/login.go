package login

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/notion-clone-app/auth-microservice/internal/domain/session"
	domain "github.com/notion-clone-app/auth-microservice/internal/domain/user"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type Input struct {
	Email    string
	Password string
	AppID    string
}

type Result struct {
	AccessToken      string
	RefreshToken     string
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
}

type userRepository interface {
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
}

type sessionRepository interface {
	Save(ctx context.Context, s *session.Session) error
}

type passwordVerifier interface {
	Compare(plainText, encodedHash string) (bool, error)
}

type tokenSigner interface {
	SignAccessToken(sessionID, userID string) (string, error)
	SignRefreshToken(sessionID, userID string, expiresAt time.Time) (string, error)
}

type uuidGenerator interface {
	Generate() string
}

type UseCase struct {
	users      userRepository
	sessions   sessionRepository
	passwords  passwordVerifier
	tokens     tokenSigner
	uuid       uuidGenerator
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func New(users userRepository, sessions sessionRepository, passwords passwordVerifier, tokens tokenSigner, uuid uuidGenerator, accessTTL, refreshTTL time.Duration) *UseCase {
	return &UseCase{
		users: users, sessions: sessions, passwords: passwords, tokens: tokens, uuid: uuid,
		accessTTL: accessTTL, refreshTTL: refreshTTL,
	}
}

func (uc *UseCase) Login(ctx context.Context, input Input) (Result, error) {
	email, err := domain.NewEmail(input.Email)
	if err != nil {
		return Result{}, ErrInvalidCredentials
	}

	user, err := uc.users.GetByEmail(ctx, email.String())
	if err != nil {
		return Result{}, ErrInvalidCredentials
	}

	matches, err := uc.passwords.Compare(input.Password, user.PasswordHash())
	if err != nil {
		return Result{}, fmt.Errorf("verify password: %w", err)
	}
	if !matches {
		return Result{}, ErrInvalidCredentials
	}

	s, err := session.NewSession(uc.uuid.Generate(), user.ID(), input.AppID, uc.refreshTTL)
	if err != nil {
		return Result{}, fmt.Errorf("create session: %w", err)
	}

	accessToken, err := uc.tokens.SignAccessToken(s.ID(), user.ID())
	if err != nil {
		return Result{}, fmt.Errorf("sign access token: %w", err)
	}
	refreshToken, err := uc.tokens.SignRefreshToken(s.ID(), user.ID(), s.ExpiresAt())
	if err != nil {
		return Result{}, fmt.Errorf("sign refresh token: %w", err)
	}
	if err := uc.sessions.Save(ctx, s); err != nil {
		return Result{}, fmt.Errorf("save session: %w", err)
	}

	now := time.Now()
	return Result{
		AccessToken: accessToken, RefreshToken: refreshToken,
		AccessExpiresAt: now.Add(uc.accessTTL), RefreshExpiresAt: s.ExpiresAt(),
	}, nil
}
