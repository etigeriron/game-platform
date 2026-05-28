package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// AuthRepository 는 인증 관련 데이터 접근 인터페이스이다.
type AuthRepository interface {
	// FindUserAuthByProvider 는 provider + provider_id로 UserAuth를 조회한다.
	FindUserAuthByProvider(ctx context.Context, provider entity.AuthProvider, providerID string) (*entity.UserAuth, error)

	// CreateUserWithAuth 는 새 유저와 인증 정보를 함께 생성한다.
	CreateUserWithAuth(ctx context.Context, provider entity.AuthProvider, providerID string, email *string) (*entity.User, error)

	// FindUserByID 는 유저 ID로 유저를 조회한다.
	FindUserByID(ctx context.Context, userID uuid.UUID) (*entity.User, error)

	// UpdateLastLogin 은 마지막 로그인 시간을 업데이트한다.
	UpdateLastLogin(ctx context.Context, userID uuid.UUID) error
}

// TokenRepository 는 토큰 저장소 인터페이스이다 (Redis).
type TokenRepository interface {
	// StoreRefreshToken 은 refresh token을 저장한다.
	StoreRefreshToken(ctx context.Context, userID uuid.UUID, tokenID string) error

	// ValidateRefreshToken 은 refresh token이 유효한지 확인한다.
	ValidateRefreshToken(ctx context.Context, userID uuid.UUID, tokenID string) (bool, error)

	// DeleteRefreshToken 은 refresh token을 삭제한다 (로그아웃).
	DeleteRefreshToken(ctx context.Context, userID uuid.UUID, tokenID string) error

	// DeleteAllRefreshTokens 은 유저의 모든 refresh token을 삭제한다.
	DeleteAllRefreshTokens(ctx context.Context, userID uuid.UUID) error
}
