package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/jmoiron/sqlx"
	grpcapp "github.com/notion-clone-app/auth-microservice/internal/app/grpc"
	"github.com/notion-clone-app/auth-microservice/internal/infra/database"
	"github.com/notion-clone-app/auth-microservice/internal/infra/jwt"
	"github.com/notion-clone-app/auth-microservice/internal/infra/password"
	"github.com/notion-clone-app/auth-microservice/internal/infra/repository"
	"github.com/notion-clone-app/auth-microservice/internal/infra/uuid"
	"github.com/notion-clone-app/auth-microservice/internal/use-case/authentication"
	"github.com/notion-clone-app/auth-microservice/internal/use-case/login"
	"github.com/notion-clone-app/auth-microservice/internal/use-case/registration"
)

type App struct {
	GRPCSrv *grpcapp.App
	DB      *sqlx.DB
}

func New(log *slog.Logger, grpcPort int, dbDsn string, accessTTL, refreshTTL time.Duration, signingSecret string) *App {
	db, err := database.NewDatabase(context.Background(), dbDsn, log)
	if err != nil {
		panic("failed to init database: " + err.Error())
	}

	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	registrationRepo := repository.NewRegistrationRepository(db)
	tokenProvider := jwt.NewTokenSigner(signingSecret, accessTTL, refreshTTL)
	passwordHasher := password.NewArgon2id()
	uuidGen := uuid.NewUUIDGenerator()
	registrationUseCase := registration.NewRegistrationUseCase(registrationRepo, tokenProvider, uuidGen, passwordHasher, accessTTL, refreshTTL)
	loginUseCase := login.New(userRepo, sessionRepo, passwordHasher, tokenProvider, uuidGen, accessTTL, refreshTTL)
	authenticationUseCase := authentication.New(sessionRepo, userRepo, tokenProvider, uuidGen, accessTTL)

	grpcApp := grpcapp.New(log, grpcPort, registrationUseCase, loginUseCase, authenticationUseCase)

	return &App{
		GRPCSrv: grpcApp,
		DB:      db,
	}
}
