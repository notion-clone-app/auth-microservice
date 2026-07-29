package grpcapp

import (
	"fmt"
	"log/slog"
	"net"

	grpctransport "github.com/notion-clone-app/auth-microservice/internal/transport/grpc_transport"
	"github.com/notion-clone-app/auth-microservice/internal/use-case/authentication"
	"github.com/notion-clone-app/auth-microservice/internal/use-case/login"
	"github.com/notion-clone-app/auth-microservice/internal/use-case/registration"
	"google.golang.org/grpc"
)

type App struct {
	log                 *slog.Logger
	port                int
	gRPCServer          *grpc.Server
	registrationUseCase *registration.RegistrationUseCase
	loginUseCase        *login.UseCase
}

func New(log *slog.Logger, port int, registrationUseCase *registration.RegistrationUseCase, loginUseCase *login.UseCase, authenticationUseCase *authentication.UseCase) *App {
	gRPCServer := grpc.NewServer()
	grpctransport.Register(gRPCServer, log, registrationUseCase, loginUseCase, authenticationUseCase)

	return &App{
		log:                 log,
		port:                port,
		gRPCServer:          gRPCServer,
		registrationUseCase: registrationUseCase,
		loginUseCase:        loginUseCase,
	}
}

func (a *App) MustRun() {
	if err := a.Run(); err != nil {
		panic(err)
	}
}

func (a *App) Run() error {
	const op = "grpcapp.Run"

	log := a.log.With(slog.String("op", op))

	log.Info("starting gRPC Server")
	l, err := net.Listen("tcp", fmt.Sprintf(":%d", a.port))

	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	log.Info("gRPC server is running", slog.String("addr", l.Addr().String()))

	if err := a.gRPCServer.Serve(l); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (a *App) Stop() {
	const op = "grpcapp.Stop"

	log := a.log.With(slog.String("op", op))

	log.Info("stopping gRPC server")
	a.gRPCServer.GracefulStop()

	log.Info("gRPC server stopped")
}
