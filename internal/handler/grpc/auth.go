package grpc

import (
	"context"

	pb "github.com/CrazyCodeOrg/ms-account/gen/auth"
	"github.com/CrazyCodeOrg/ms-account/internal/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthHandler struct {
	pb.UnimplementedAuthServer
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func (h *AuthHandler) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	accessToken, refreshToken, userId, err := h.authService.Register(ctx, req.GetUsername(), req.GetEmail(), req.GetPassword())
	if err != nil {
		if err.Error() == "Invalid Credentials" {
			return nil, status.Errorf(codes.Unauthenticated, "invalid credentials")
		}
		return nil, status.Errorf(codes.Internal, "failed to login user: %v", err)
	}
	return &pb.RegisterResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		UserId:       userId,
	}, nil
}

func (h *AuthHandler) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	cred := req.GetEmail()
	if cred == "" {
		cred = req.GetUsername()
	}
	accessToken, refreshToken, userId, err := h.authService.Login(ctx, cred, req.GetPassword())
	if err != nil {
		if err.Error() == "Invalid Credentials" {
			return nil, status.Errorf(codes.Unauthenticated, "invalid credentials")
		}
		return nil, status.Errorf(codes.Internal, "failed to login user: %v", err)
	}

	return &pb.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		UserId:       userId,
	}, nil
}

func (h *AuthHandler) RefreshToken(ctx context.Context, req *pb.RefreshRequest) (*pb.RefreshResponse, error) {
	accessToken, refreshToken, _, err := h.authService.RefreshToken(ctx, req.GetRefreshToken())
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "invalid or expired refresh token: %v", err)
	}
	return &pb.RefreshResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		//TODO добавить в сигнатуру ответа userID
	}, nil
}
