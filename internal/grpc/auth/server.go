package auth

import (
	"context"
	"errors"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"sso/internal/service"
	ssov1 "sso/protos/gen"
)

type server struct {
	service service.AuthService
	ssov1.UnimplementedAuthServer
}

func Register(gRPC *grpc.Server, service service.AuthService) {
	ssov1.RegisterAuthServer(gRPC, &server{service: service})
}

func (s *server) Login(ctx context.Context, req *ssov1.LoginRequest) (*ssov1.LoginRespons, error) {
	if req.Login == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "login and password required")
	}
	data, err := s.service.Login(ctx, req.Login, req.Password)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to login")
	}
	response := &ssov1.LoginRespons{
		SessionId:             data.SessionID,
		AccessToken:           data.AccessToken,
		RefreshToken:          data.RefreshToken,
		AccessTokenExpiresAt:  data.AccessTokenExpiresAt.String(),
		RefreshTokenExpiresAt: data.RefreshTokenExpiresAt.String(),
		Login:                 data.Login}
	return response, nil
}

func (s *server) Register(ctx context.Context, req *ssov1.RegisterRequest) (*ssov1.RegisterRespons, error) {
	if req.Login == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "login and password required")
	}
	data, err := s.service.Register(ctx, req.Login, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrLoginTaken) {
			return nil, status.Error(codes.InvalidArgument, "login taken")
		}
		return nil, status.Error(codes.Internal, "failed to register")
	}
	return &ssov1.RegisterRespons{UserId: data}, nil
}

func (s *server) Logout(ctx context.Context, req *ssov1.TokenRequest) (*ssov1.LogoutRespons, error) {
	if req.AccessToken == "" {
		return nil, status.Error(codes.InvalidArgument, "access token required")
	}
	err := s.service.Logout(ctx, req.AccessToken)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to logout")
	}

	return nil, nil
}

func (s *server) RenewAccessToken(ctx context.Context, req *ssov1.RenewRequest) (*ssov1.RenewResponse, error) {
	if req.RenewToken == "" {
		return nil, status.Error(codes.InvalidArgument, "renew token required")
	}
	data, err := s.service.Renew(ctx, req.RenewToken)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to renew")
	}
	response := ssov1.RenewResponse{AccessToken: data.AccessToken, AccessTokenExpiresAt: data.AccessTokenExpiresAt.String()}
	return &response, nil
}

func (s *server) RevokeSession(ctx context.Context, req *ssov1.TokenRequest) (*ssov1.RevokeResponse, error) {
	if req.AccessToken == "" {
		return nil, status.Error(codes.InvalidArgument, "access token required")
	}

	err := s.service.Revoke(ctx, req.AccessToken)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to revoke")
	}
	return nil, nil
}

func (s *server) GetAuthorization(ctx context.Context, req *ssov1.TokenRequest) (*ssov1.AuthorizationResponse, error) {
	if req.AccessToken == "" {
		return nil, status.Error(codes.InvalidArgument, "access token required")
	}
	data, err := s.service.Authorize(ctx, req.AccessToken)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to authoriz")
	}
	response := ssov1.AuthorizationResponse{
		Id:      data.ID,
		Login:   data.Login,
		IsAdmin: data.IsAdmin,
	}
	return &response, nil
}
