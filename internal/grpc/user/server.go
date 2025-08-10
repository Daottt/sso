package user

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"sso/internal/service"
	ssov1 "sso/protos/gen"
)

type server struct {
	service service.UserService
	ssov1.UnimplementedUserServer
}

func Register(gRPC *grpc.Server, service service.UserService) {
	ssov1.RegisterUserServer(gRPC, &server{service: service})
}

func (s *server) Get(ctx context.Context, req *ssov1.IDRequst) (*ssov1.UserResponse, error) {
	data, err := s.service.GetByID(ctx, req.Id)
	if err != nil {
		return nil, status.Error(codes.Internal, "user not found")
	}
	response := ssov1.UserResponse{Id: data.ID, Name: data.Name, Description: data.Description}
	return &response, nil
}

func (s *server) Update(ctx context.Context, req *ssov1.UpdateRequest) (*ssov1.UpdateResponse, error) {
	if req.AccessToken == "" {
		return nil, status.Error(codes.InvalidArgument, "access token required")
	}
	if req.Name == "" || req.Description == "" {
		return nil, status.Error(codes.InvalidArgument, "name and description required")
	}

	err := s.service.Update(ctx, req.AccessToken, req.Id, req.Name, req.Description)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to update")
	}

	return nil, nil
}

func (s *server) Delete(ctx context.Context, req *ssov1.DeleteRequest) (*ssov1.DeleteResponse, error) {
	if req.AccessToken == "" {
		return nil, status.Error(codes.InvalidArgument, "access token required")
	}
	err := s.service.Delete(ctx, req.AccessToken, req.Id)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to delete")
	}
	return nil, nil
}
