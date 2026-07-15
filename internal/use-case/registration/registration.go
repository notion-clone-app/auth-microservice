package registration

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/notion-clone-app/auth-microservice/internal/domain/session"
	domain "github.com/notion-clone-app/auth-microservice/internal/domain/user"
)

type RegisterInput struct {
	AppID     string
	Email     string
	Password  string
	Firstname string
	Lastname  string
}

type RegisterResult struct {
	AccessToken      string
	RefreshToken     string
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
}

var ErrUserAlreadyExists = errors.New("user already exists")

type registrationRepository interface {
	EmailExists(ctx context.Context, email string) (bool, error)
	Save(ctx context.Context, u *domain.User, s *session.Session) error
}

type tokenSigner interface {
	SignAccessToken(sessionID, userID string) (accessToken string, err error)
	SignRefreshToken(sessionID, userID string, expiresAt time.Time) (accessToken string, err error)
}

type passwordHasher interface {
	Hash(plainText string) (string, error)
}

type uuidGenerator interface {
	Generate() string
}

type RegistrationUseCase struct {
	repository     registrationRepository
	uuidGen        uuidGenerator
	tokenSigner    tokenSigner
	passwordHasher passwordHasher
	accessTTL      time.Duration
	refreshTTL     time.Duration
}

func NewRegistrationUseCase(repo registrationRepository, ts tokenSigner, ug uuidGenerator, ph passwordHasher, accessTTL, refreshTTL time.Duration) *RegistrationUseCase {
	return &RegistrationUseCase{
		repository:     repo,
		uuidGen:        ug,
		tokenSigner:    ts,
		passwordHasher: ph,
		accessTTL:      accessTTL,
		refreshTTL:     refreshTTL,
	}
}

func (uc *RegistrationUseCase) validateUserExists(ctx context.Context, email string) error {
	exists, err := uc.repository.EmailExists(ctx, email)
	if err != nil {
		return err
	}
	if exists {
		return ErrUserAlreadyExists
	}
	return nil
}

func (uc *RegistrationUseCase) Register(ctx context.Context, input RegisterInput) (RegisterResult, error) {
	if err := uc.validateUserExists(ctx, input.Email); err != nil {
		return RegisterResult{}, err
	}
	if err := domain.ValidatePassword(input.Password); err != nil {
		return RegisterResult{}, err
	}

	passwordHash, err := uc.passwordHasher.Hash(input.Password)
	if err != nil {
		return RegisterResult{}, fmt.Errorf("hash password: %w", err)
	}

	newUserUuid := uc.uuidGen.Generate()
	newUser, err := domain.NewUser(newUserUuid, input.Email, input.Firstname, input.Lastname, passwordHash)

	if err != nil {
		return RegisterResult{}, fmt.Errorf("invalid user data: %w", err)
	}

	sessionUuid := uc.uuidGen.Generate()

	newSession, err := session.NewSession(sessionUuid, newUser.ID(), input.AppID, uc.refreshTTL)
	if err != nil {
		return RegisterResult{}, fmt.Errorf("invalid session data: %w", err)

	}

	accessToken, err := uc.tokenSigner.SignAccessToken(newSession.ID(), newUser.ID())

	if err != nil {
		return RegisterResult{}, fmt.Errorf("failed to sign access token: %w", err)
	}

	refreshToken, err := uc.tokenSigner.SignRefreshToken(newSession.ID(), newUser.ID(), newSession.ExpiresAt())

	if err != nil {
		return RegisterResult{}, fmt.Errorf("failed to sign refresh token: %w", err)
	}

	if err := uc.repository.Save(ctx, newUser, newSession); err != nil {
		return RegisterResult{}, fmt.Errorf("save registration: %w", err)
	}

	now := time.Now()
	return RegisterResult{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		AccessExpiresAt:  now.Add(uc.accessTTL),
		RefreshExpiresAt: newSession.ExpiresAt(),
	}, nil
}
