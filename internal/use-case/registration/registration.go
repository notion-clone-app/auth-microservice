package registration

import (
	"context"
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

type userRepository interface {
	Save(ctx context.Context, u *domain.User) error
}

type tokenSigner interface {
	SignAccessToken(userID string) (accessToken string, err error)
	SignRefreshToken(sessionID, userID string) (accessToken string, err error)
}

type sessionRepository interface {
	Save(ctx context.Context, s *session.Session) error
}

type uuidGenerator interface {
	Generate() string
}

type RegistrationUseCase struct {
	userRepo          userRepository
	sessionRepository sessionRepository
	uuidGen           uuidGenerator
	tokenSigner       tokenSigner
	tokenTTL          time.Duration
}

func NewRegistrationUseCase(ur userRepository, ts tokenSigner, sr sessionRepository, ug uuidGenerator, tokenTTL time.Duration) *RegistrationUseCase {
	return &RegistrationUseCase{
		userRepo:          ur,
		sessionRepository: sr,
		uuidGen:           ug,
		tokenSigner:       ts,
		tokenTTL:          tokenTTL,
	}
}

func (uc *RegistrationUseCase) Register(ctx context.Context, input RegisterInput) (RegisterResult, error) {
	newUserUuid := uc.uuidGen.Generate()
	newUser, err := domain.NewUser(newUserUuid, input.Email, input.Firstname, input.Lastname, input.Password)

	if err != nil {
		return RegisterResult{}, fmt.Errorf("invalid user data: %w", err)
	}

	if err := uc.userRepo.Save(ctx, newUser); err != nil {
		return RegisterResult{}, fmt.Errorf("failed to save user: %w", err)
	}

	sessionUuid := uc.uuidGen.Generate()

	newSession := session.NewSession(sessionUuid, newUser.ID(), input.AppID, uc.tokenTTL)

	accessToken, err := uc.tokenSigner.SignAccessToken(newUser.ID())

	if err != nil {
		return RegisterResult{}, fmt.Errorf("failed to sign access token: %w", err)
	}

	refreshToken, err := uc.tokenSigner.SignRefreshToken(newSession.ID(), newUser.ID())

	if err != nil {
		return RegisterResult{}, fmt.Errorf("failed to sign refresh token: %w", err)
	}

	return RegisterResult{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		AccessExpiresAt:  time.Now().Add(time.Minute * 15),
		RefreshExpiresAt: time.Now().Add(time.Hour * 24 * 7),
	}, nil
}
