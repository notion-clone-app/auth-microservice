package grpctransport

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"strings"

	domain "github.com/notion-clone-app/auth-microservice/internal/domain/user"
	"github.com/notion-clone-app/auth-microservice/internal/use-case/authentication"
	"github.com/notion-clone-app/auth-microservice/internal/use-case/login"
	"github.com/notion-clone-app/auth-microservice/internal/use-case/registration"
	ssov1 "github.com/notion-clone-app/protos/gen/go/proto/sso"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	refreshTokenMetadataKey    = "x-refresh-token"
	userIDMetadataKey          = "x-user-id"
	sessionIDMetadataKey       = "x-session-id"
	accessExpiresAtMetadataKey = "x-access-expires-at"
)

// TODO: registration use case to abstract model
type serverAPI struct {
	ssov1.UnimplementedAuthServer
	log                   *slog.Logger
	registrationUseCase   *registration.RegistrationUseCase
	loginUseCase          *login.UseCase
	authenticationUseCase *authentication.UseCase
}

func Register(gRPC *grpc.Server, log *slog.Logger, registrationUseCase *registration.RegistrationUseCase, loginUseCase *login.UseCase, authenticationUseCase *authentication.UseCase) {
	ssov1.RegisterAuthServer(gRPC, &serverAPI{
		log:                   log,
		registrationUseCase:   registrationUseCase,
		loginUseCase:          loginUseCase,
		authenticationUseCase: authenticationUseCase,
	})
}

func (s *serverAPI) Login(ctx context.Context, req *ssov1.LoginRequest) (*ssov1.LoginResponse, error) {
	if strings.TrimSpace(req.GetEmail()) == "" {
		return nil, invalidArgument("invalid login request", fieldViolation{"email", "REQUIRED", "email is required"})
	}

	if req.GetPassword() == "" {
		return nil, invalidArgument("invalid login request", fieldViolation{"password", "REQUIRED", "password is required"})
	}
	if req.GetAppId() <= 0 {
		return nil, invalidArgument("invalid login request", fieldViolation{"app_id", "OUT_OF_RANGE", "app_id must be positive"})
	}

	result, err := s.loginUseCase.Login(ctx, login.Input{
		Email: req.GetEmail(), Password: req.GetPassword(), AppID: strconv.FormatInt(int64(req.GetAppId()), 10),
	})
	if err != nil {
		if errors.Is(err, login.ErrInvalidCredentials) {
			return nil, errorWithReason(codes.Unauthenticated, "invalid email or password", "INVALID_CREDENTIALS")
		}
		s.log.ErrorContext(ctx, "login failed", slog.Any("error", err))
		return nil, status.Error(codes.Internal, "failed to login")
	}

	return &ssov1.LoginResponse{
		AccessToken: result.AccessToken, RefreshToken: result.RefreshToken,
		AccessExpiresAt: result.AccessExpiresAt.Unix(), RefreshExpiresAt: result.RefreshExpiresAt.Unix(),
	}, nil
}

func (s *serverAPI) Refresh(ctx context.Context, _ *ssov1.RefreshRequest) (*ssov1.RefreshResponse, error) {
	refreshToken, err := metadataValue(ctx, refreshTokenMetadataKey)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "refresh token is required")
	}

	result, err := s.authenticationUseCase.Refresh(ctx, refreshToken)
	if err != nil {
		if errors.Is(err, authentication.ErrUnauthenticated) {
			return nil, status.Error(codes.Unauthenticated, "invalid refresh token")
		}
		s.log.ErrorContext(ctx, "refresh failed", slog.Any("error", err))
		return nil, status.Error(codes.Internal, "failed to refresh session")
	}

	return &ssov1.RefreshResponse{
		AccessToken:      result.AccessToken,
		RefreshToken:     result.RefreshToken,
		AccessExpiresAt:  result.AccessExpiresAt.Unix(),
		RefreshExpiresAt: result.RefreshExpiresAt.Unix(),
	}, nil
}

func (s *serverAPI) Me(ctx context.Context, _ *ssov1.MeRequest) (*ssov1.MeResponse, error) {
	userID, err := metadataValue(ctx, userIDMetadataKey)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "authenticated user is required")
	}
	expiresRaw, err := metadataValue(ctx, accessExpiresAtMetadataKey)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "access expiration is required")
	}
	expiresAt, err := strconv.ParseInt(expiresRaw, 10, 64)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid access expiration")
	}

	user, err := s.authenticationUseCase.Me(ctx, userID)
	if err != nil {
		s.log.ErrorContext(ctx, "get current user failed", slog.Any("error", err))
		return nil, status.Error(codes.Internal, "failed to get current user")
	}
	return &ssov1.MeResponse{
		User: &ssov1.User{
			Id: user.ID(), Email: user.Email().String(),
			FirstName: user.Firstname(), LastName: user.Lastname(),
		},
		AccessExpiresAt: expiresAt,
	}, nil
}

func (s *serverAPI) Logout(ctx context.Context, _ *ssov1.LogoutRequest) (*ssov1.LogoutResponse, error) {
	sessionID, err := metadataValue(ctx, sessionIDMetadataKey)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "authenticated session is required")
	}
	if err := s.authenticationUseCase.Logout(ctx, sessionID); err != nil {
		s.log.ErrorContext(ctx, "logout failed", slog.Any("error", err))
		return nil, status.Error(codes.Internal, "failed to logout")
	}
	return &ssov1.LogoutResponse{}, nil
}

func metadataValue(ctx context.Context, key string) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", authentication.ErrUnauthenticated
	}
	values := md.Get(key)
	if len(values) != 1 || strings.TrimSpace(values[0]) == "" {
		return "", authentication.ErrUnauthenticated
	}
	return strings.TrimSpace(values[0]), nil
}

func (s *serverAPI) Register(ctx context.Context, req *ssov1.RegisterRequest) (*ssov1.RegisterResponse, error) {
	if err := validateRegisterRequest(req); err != nil {
		return nil, err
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
			return nil, errorWithReason(codes.AlreadyExists, "user already exists", "USER_ALREADY_EXISTS")
		case errors.Is(err, domain.ErrInvalidEmail):
			return nil, invalidArgument("invalid registration data", fieldViolation{"email", "INVALID_FORMAT", "email must be a valid email address"})
		case errors.Is(err, domain.ErrInvalidPassword):
			return nil, invalidArgument("invalid registration data", fieldViolation{"password", "INVALID_LENGTH", "password must contain between 15 and 128 characters"})
		}
		s.log.ErrorContext(ctx, "registration failed", slog.Any("error", err))
		return nil, status.Error(codes.Internal, "failed to register user")
	}

	return &ssov1.RegisterResponse{
		AccessToken:      result.AccessToken,
		RefreshToken:     result.RefreshToken,
		AccessExpiresAt:  result.AccessExpiresAt.Unix(),
		RefreshExpiresAt: result.RefreshExpiresAt.Unix(),
	}, nil
}

func validateRegisterRequest(req *ssov1.RegisterRequest) error {
	violations := make([]fieldViolation, 0, 3)
	if strings.TrimSpace(req.GetEmail()) == "" {
		violations = append(violations, fieldViolation{"email", "REQUIRED", "email is required"})
	}
	if req.GetPassword() == "" {
		violations = append(violations, fieldViolation{"password", "REQUIRED", "password is required"})
	}
	if req.GetAppId() <= 0 {
		violations = append(violations, fieldViolation{"app_id", "OUT_OF_RANGE", "app_id must be positive"})
	}
	if len(violations) > 0 {
		return invalidArgument("invalid registration request", violations...)
	}
	return nil
}
