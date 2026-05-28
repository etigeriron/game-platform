package service

import (
	"context"

	"github.com/lagneid/game-platform/internal/domain/entity"
)

// AuthService 는 인증 비즈니스 로직 인터페이스이다.
type AuthService interface {
	// SocialLogin 은 소셜 로그인을 수행한다.
	SocialLogin(ctx context.Context, req *entity.SocialLoginRequest) (*entity.TokenPair, error)

	// GuestLogin 은 게스트 로그인을 수행한다.
	GuestLogin(ctx context.Context, req *entity.GuestLoginRequest) (*entity.TokenPair, error)

	// RefreshToken 은 토큰을 갱신한다.
	RefreshToken(ctx context.Context, req *entity.RefreshTokenRequest) (*entity.TokenPair, error)

	// Logout 은 로그아웃을 수행한다 (refresh token 무효화).
	Logout(ctx context.Context, userID string, tokenID string) error
}

// SocialAuthProvider 는 소셜 인증 프로바이더 인터페이스이다.
type SocialAuthProvider interface {
	// VerifyToken 은 소셜 프로바이더 토큰을 검증하고 프로필을 반환한다.
	VerifyToken(ctx context.Context, token string) (*entity.SocialProfile, error)
}
