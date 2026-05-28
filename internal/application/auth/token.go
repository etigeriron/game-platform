package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/lagneid/game-platform/internal/config"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// TokenClaims 는 JWT 토큰의 클레임이다.
type TokenClaims struct {
	jwt.RegisteredClaims
	UserID  string `json:"user_id"`
	TokenID string `json:"token_id"`
}

// TokenService 는 JWT 토큰 생성 및 검증 서비스이다.
type TokenService struct {
	secret          []byte
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
}

// NewTokenService 는 TokenService를 생성한다.
func NewTokenService(cfg *config.JWTConfig) *TokenService {
	return &TokenService{
		secret:          []byte(cfg.Secret),
		accessTokenTTL:  cfg.AccessTokenTTL,
		refreshTokenTTL: cfg.RefreshTokenTTL,
	}
}

// GenerateTokenPair 는 AccessToken + RefreshToken 쌍을 생성한다.
func (s *TokenService) GenerateTokenPair(userID uuid.UUID) (*entity.TokenPair, string, error) {
	tokenID := uuid.New().String()
	now := time.Now()

	// Access Token 생성
	accessClaims := TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "game-platform",
		},
		UserID:  userID.String(),
		TokenID: tokenID,
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenStr, err := accessToken.SignedString(s.secret)
	if err != nil {
		return nil, "", fmt.Errorf("access token 생성 실패: %w", err)
	}

	// Refresh Token 생성
	refreshClaims := TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(s.refreshTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "game-platform",
		},
		UserID:  userID.String(),
		TokenID: tokenID,
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenStr, err := refreshToken.SignedString(s.secret)
	if err != nil {
		return nil, "", fmt.Errorf("refresh token 생성 실패: %w", err)
	}

	return &entity.TokenPair{
		AccessToken:  accessTokenStr,
		RefreshToken: refreshTokenStr,
		ExpiresIn:    int64(s.accessTokenTTL.Seconds()),
	}, tokenID, nil
}

// ValidateToken 은 JWT 토큰을 검증하고 클레임을 반환한다.
func (s *TokenService) ValidateToken(tokenStr string) (*TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &TokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("예상하지 못한 서명 방식: %v", token.Header["alg"])
		}
		return s.secret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*TokenClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("유효하지 않은 토큰")
	}

	return claims, nil
}
