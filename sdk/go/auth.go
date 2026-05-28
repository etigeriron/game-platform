package gameplatformsdk

import (
	"context"
	"fmt"

	"google.golang.org/grpc"

	authv1 "github.com/lagneid/game-platform/sdk/go/proto/auth/v1"
)

// AuthService wraps gRPC auth operations.
type AuthService struct {
	client   *GamePlatformClient
	grpcStub authv1.AuthServiceClient
}

func newAuthService(c *GamePlatformClient, conn *grpc.ClientConn) *AuthService {
	return &AuthService{
		client:   c,
		grpcStub: authv1.NewAuthServiceClient(conn),
	}
}

// TokenResult contains login result tokens.
type TokenResult struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
}

// SocialLogin authenticates with a social provider.
func (s *AuthService) SocialLogin(ctx context.Context, provider, token string) (*TokenResult, error) {
	s.client.log(fmt.Sprintf("SocialLogin provider=%s", provider))
	resp, err := withRetry(ctx, s.client.retryOpts, func() (*authv1.TokenPairResponse, error) {
		return s.grpcStub.SocialLogin(ctx, &authv1.SocialLoginRequest{
			Provider: provider,
			Token:    token,
		})
	})
	if err != nil {
		return nil, err
	}
	s.client.setTokens(resp.AccessToken, resp.RefreshToken, resp.ExpiresIn)
	return &TokenResult{resp.AccessToken, resp.RefreshToken, resp.ExpiresIn}, nil
}

// GuestLogin authenticates as a guest.
func (s *AuthService) GuestLogin(ctx context.Context, deviceID string) (*TokenResult, error) {
	s.client.log(fmt.Sprintf("GuestLogin deviceId=%s", deviceID))
	resp, err := withRetry(ctx, s.client.retryOpts, func() (*authv1.TokenPairResponse, error) {
		return s.grpcStub.GuestLogin(ctx, &authv1.GuestLoginRequest{
			DeviceId: deviceID,
		})
	})
	if err != nil {
		return nil, err
	}
	s.client.setTokens(resp.AccessToken, resp.RefreshToken, resp.ExpiresIn)
	return &TokenResult{resp.AccessToken, resp.RefreshToken, resp.ExpiresIn}, nil
}

// RefreshToken refreshes the access token.
func (s *AuthService) RefreshToken(ctx context.Context) error {
	s.client.log("RefreshToken")
	if s.client.refreshToken == "" {
		return &GamePlatformError{ErrorCode: "NO_REFRESH_TOKEN", Message: "No refresh token available"}
	}
	resp, err := s.grpcStub.RefreshToken(ctx, &authv1.RefreshTokenRequest{
		RefreshToken: s.client.refreshToken,
	})
	if err != nil {
		return fromGRPCError(err)
	}
	s.client.setTokens(resp.AccessToken, resp.RefreshToken, resp.ExpiresIn)
	return nil
}

// Logout invalidates current tokens.
func (s *AuthService) Logout(ctx context.Context) error {
	s.client.log("Logout")
	_, err := s.grpcStub.Logout(ctx, &authv1.LogoutRequest{})
	if err != nil {
		return fromGRPCError(err)
	}
	s.client.clearTokens()
	return nil
}
