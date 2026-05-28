package entity

import (
	"time"

	"github.com/google/uuid"
)

// AuthProvider 는 인증 프로바이더 종류이다.
type AuthProvider string

const (
	AuthProviderGoogle AuthProvider = "google"
	AuthProviderApple  AuthProvider = "apple"
	AuthProviderGuest  AuthProvider = "guest"
)

// UserStatus 는 유저 상태이다.
type UserStatus string

const (
	UserStatusActive    UserStatus = "active"
	UserStatusBanned    UserStatus = "banned"
	UserStatusWithdrawn UserStatus = "withdrawn"
)

// User 는 유저 도메인 엔티티이다.
type User struct {
	ID          uuid.UUID  `json:"id"`
	Status      UserStatus `json:"status"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// UserAuth 는 소셜 인증 정보 도메인 엔티티이다.
type UserAuth struct {
	ID         uuid.UUID    `json:"id"`
	UserID     uuid.UUID    `json:"user_id"`
	Provider   AuthProvider `json:"provider"`
	ProviderID string       `json:"provider_id"`
	Email      *string      `json:"email,omitempty"`
	CreatedAt  time.Time    `json:"created_at"`
	UpdatedAt  time.Time    `json:"updated_at"`
}

// TokenPair 는 액세스 토큰 + 리프레시 토큰 쌍이다.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// SocialLoginRequest 는 소셜 로그인 요청이다.
type SocialLoginRequest struct {
	Provider AuthProvider `json:"provider" binding:"required"`
	Token    string       `json:"token" binding:"required"`
}

// GuestLoginRequest 는 게스트 로그인 요청이다.
type GuestLoginRequest struct {
	DeviceID string `json:"device_id" binding:"required"`
}

// RefreshTokenRequest 는 토큰 갱신 요청이다.
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// SocialProfile 은 소셜 프로바이더에서 가져온 프로필 정보이다.
type SocialProfile struct {
	ProviderID string       `json:"provider_id"`
	Email      *string      `json:"email,omitempty"`
	Provider   AuthProvider `json:"provider"`
}
