package service

import (
	"context"

	"github.com/rs/zerolog"

	authapp "github.com/lagneid/game-platform/internal/application/auth"
	"github.com/lagneid/game-platform/internal/delivery/grpc/interceptor"
	"github.com/lagneid/game-platform/internal/delivery/grpc/mapper"
	"github.com/lagneid/game-platform/internal/domain/entity"
	authv1 "github.com/lagneid/game-platform/gen/go/auth/v1"
)

type AuthServiceServer struct {
	authv1.UnimplementedAuthServiceServer
	authService *authapp.Service
	logger      zerolog.Logger
}

func NewAuthServiceServer(authService *authapp.Service, logger zerolog.Logger) *AuthServiceServer {
	return &AuthServiceServer{authService: authService, logger: logger}
}

func (s *AuthServiceServer) SocialLogin(ctx context.Context, req *authv1.SocialLoginRequest) (*authv1.TokenPairResponse, error) {
	tokenPair, err := s.authService.SocialLogin(ctx, &entity.SocialLoginRequest{
		Provider: entity.AuthProvider(req.Provider),
		Token:    req.Token,
	})
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.TokenPairToProto(tokenPair), nil
}

func (s *AuthServiceServer) GuestLogin(ctx context.Context, req *authv1.GuestLoginRequest) (*authv1.TokenPairResponse, error) {
	tokenPair, err := s.authService.GuestLogin(ctx, &entity.GuestLoginRequest{
		DeviceID: req.DeviceId,
	})
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.TokenPairToProto(tokenPair), nil
}

func (s *AuthServiceServer) RefreshToken(ctx context.Context, req *authv1.RefreshTokenRequest) (*authv1.TokenPairResponse, error) {
	tokenPair, err := s.authService.RefreshToken(ctx, &entity.RefreshTokenRequest{
		RefreshToken: req.RefreshToken,
	})
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.TokenPairToProto(tokenPair), nil
}

func (s *AuthServiceServer) Logout(ctx context.Context, req *authv1.LogoutRequest) (*authv1.LogoutResponse, error) {
	userID := interceptor.GetUserID(ctx)
	tokenID := interceptor.GetTokenID(ctx)
	if err := s.authService.Logout(ctx, userID, tokenID); err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &authv1.LogoutResponse{}, nil
}
