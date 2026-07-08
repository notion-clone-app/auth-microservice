package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/jmoiron/sqlx"
	grpcapp "github.com/notion-clone-app/auth-microservice/internal/app/grpc"
	"github.com/notion-clone-app/auth-microservice/internal/infra/database"
	"github.com/notion-clone-app/auth-microservice/internal/infra/jwt"
	"github.com/notion-clone-app/auth-microservice/internal/infra/repository"
	"github.com/notion-clone-app/auth-microservice/internal/infra/uuid"
	"github.com/notion-clone-app/auth-microservice/internal/use-case/registration"
)

type App struct {
	GRPCSrv *grpcapp.App
	DB      *sqlx.DB
}

func New(log *slog.Logger, grpcPort int, dbDsn string, tokenTtl time.Duration, signingSecret string) *App {
	db, err := database.NewDatabase(context.Background(), dbDsn, log)
	if err != nil {
		panic("failed to init database: " + err.Error())
	}

	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	tokenProvider := jwt.NewTokenSigner(signingSecret, tokenTtl)
	uuidGen := uuid.NewUUIDGenerator()
	registrationUseCase := registration.NewRegistrationUseCase(userRepo, tokenProvider, sessionRepo, uuidGen, tokenTtl)

	grpcApp := grpcapp.New(log, grpcPort, registrationUseCase)

	return &App{
		GRPCSrv: grpcApp,
		DB:      db,
	}
}
