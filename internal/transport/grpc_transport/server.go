package grpctransport

import (
	"context"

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
}

func Register(gRPC *grpc.Server, registrationUseCase *registration.RegistrationUseCase) {
	ssov1.RegisterAuthServer(gRPC, &serverAPI{registrationUseCase: registrationUseCase})
}

func (s *serverAPI) Login(ctx context.Context, req *ssov1.LoginRequest) (*ssov1.LoginResponse, error) {
	if req.GetEmail() == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}

	if req.GetPassword() == "" {
		return nil, status.Error(codes.InvalidArgument, "password is required")
	}

	return &ssov1.LoginResponse{
		AccessToken:  "token_" + req.GetEmail() + " " + req.GetPassword(),
		RefreshToken: "refresh_token_" + req.GetEmail() + " " + req.GetPassword(),
	}, nil
}

func (s *serverAPI) Register(ctx context.Context, req *ssov1.RegisterRequest) (*ssov1.RegisterResponse, error) {
	if req.GetEmail() == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}
	if req.GetPassword() == "" {
		return nil, status.Error(codes.InvalidArgument, "password is required")
	}

	if req.GetAppId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "app id is required")
	}

	input := registration.RegisterInput{
		Email:     req.GetEmail(),
		Password:  req.GetPassword(),
		AppID:     string(req.GetAppId()),
		Firstname: req.GetFirstName(),
		Lastname:  req.GetLastName(),
	}

	result, err := s.registrationUseCase.Register(ctx, input)

	if err != nil {
		return nil, status.Error(codes.Internal, "failed to register user")
	}

	return &ssov1.RegisterResponse{
		AccessToken:      result.AccessToken,
		RefreshToken:     result.RefreshToken,
		AccessExpiresAt:  result.AccessExpiresAt.Unix(),
		RefreshExpiresAt: result.RefreshExpiresAt.Unix(),
	}, nil
}
