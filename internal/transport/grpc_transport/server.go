package grpctransport

import (
	"context"
	"errors"
	"strconv"
	"strings"

	domain "github.com/notion-clone-app/auth-microservice/internal/domain/user"
	"github.com/notion-clone-app/auth-microservice/internal/use-case/login"
	"github.com/notion-clone-app/auth-microservice/internal/use-case/registration"
	ssov1 "github.com/notion-clone-app/protos/gen/go/proto/sso"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TODO: registration use case to abstract model
type serverAPI struct {
	ssov1.UnimplementedAuthServer
	registrationUseCase *registration.RegistrationUseCase
	loginUseCase        *login.UseCase
}

func Register(gRPC *grpc.Server, registrationUseCase *registration.RegistrationUseCase, loginUseCase *login.UseCase) {
	ssov1.RegisterAuthServer(gRPC, &serverAPI{registrationUseCase: registrationUseCase, loginUseCase: loginUseCase})
}

func (s *serverAPI) Login(ctx context.Context, req *ssov1.LoginRequest) (*ssov1.LoginResponse, error) {
	if strings.TrimSpace(req.GetEmail()) == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}

	if req.GetPassword() == "" {
		return nil, status.Error(codes.InvalidArgument, "password is required")
	}
	if req.GetAppId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "app id must be positive")
	}

	result, err := s.loginUseCase.Login(ctx, login.Input{
		Email: req.GetEmail(), Password: req.GetPassword(), AppID: strconv.FormatInt(int64(req.GetAppId()), 10),
	})
	if err != nil {
		if errors.Is(err, login.ErrInvalidCredentials) {
			return nil, status.Error(codes.Unauthenticated, "invalid email or password")
		}
		return nil, status.Error(codes.Internal, "failed to login")
	}

	return &ssov1.LoginResponse{
		AccessToken: result.AccessToken, RefreshToken: result.RefreshToken,
		AccessExpiresAt: result.AccessExpiresAt.Unix(), RefreshExpiresAt: result.RefreshExpiresAt.Unix(),
	}, nil
}

func (s *serverAPI) Register(ctx context.Context, req *ssov1.RegisterRequest) (*ssov1.RegisterResponse, error) {
	if req.GetEmail() == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}
	if req.GetPassword() == "" {
		return nil, status.Error(codes.InvalidArgument, "password is required")
	}

	if req.GetAppId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "app id is required")
	}

	input := registration.RegisterInput{
		Email:     req.GetEmail(),
		Password:  req.GetPassword(),
		AppID:     strconv.FormatInt(int64(req.GetAppId()), 10),
		Firstname: req.GetFirstName(),
		Lastname:  req.GetLastName(),
	}

	result, err := s.registrationUseCase.Register(ctx, input)

	if err != nil {
		switch {
		case errors.Is(err, registration.ErrUserAlreadyExists):
			return nil, status.Error(codes.AlreadyExists, "user already exists")
		case errors.Is(err, domain.ErrInvalidEmail), errors.Is(err, domain.ErrInvalidPassword):
			return nil, status.Error(codes.InvalidArgument, "invalid registration data")
		}
		return nil, status.Error(codes.Internal, "failed to register user")
	}

	return &ssov1.RegisterResponse{
		AccessToken:      result.AccessToken,
		RefreshToken:     result.RefreshToken,
		AccessExpiresAt:  result.AccessExpiresAt.Unix(),
		RefreshExpiresAt: result.RefreshExpiresAt.Unix(),
	}, nil
}
