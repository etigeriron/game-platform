package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/lagneid/game-platform/internal/config"
)

// TokenRepo 는 Redis 기반 토큰 저장소 구현체이다.
type TokenRepo struct {
	client          *redis.Client
	refreshTokenTTL time.Duration
}

// NewTokenRepo 는 TokenRepo를 생성한다.
func NewTokenRepo(client *redis.Client, cfg *config.JWTConfig) *TokenRepo {
	return &TokenRepo{
		client:          client,
		refreshTokenTTL: cfg.RefreshTokenTTL,
	}
}

func refreshTokenKey(userID uuid.UUID, tokenID string) string {
	return fmt.Sprintf("refresh_token:%s:%s", userID.String(), tokenID)
}

func userRefreshTokensPattern(userID uuid.UUID) string {
	return fmt.Sprintf("refresh_token:%s:*", userID.String())
}

// StoreRefreshToken 은 refresh token을 Redis에 저장한다.
func (r *TokenRepo) StoreRefreshToken(ctx context.Context, userID uuid.UUID, tokenID string) error {
	key := refreshTokenKey(userID, tokenID)
	return r.client.Set(ctx, key, "1", r.refreshTokenTTL).Err()
}

// ValidateRefreshToken 은 refresh token이 유효한지 확인한다.
func (r *TokenRepo) ValidateRefreshToken(ctx context.Context, userID uuid.UUID, tokenID string) (bool, error) {
	key := refreshTokenKey(userID, tokenID)
	result, err := r.client.Exists(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("refresh token 확인 실패: %w", err)
	}
	return result > 0, nil
}

// DeleteRefreshToken 은 refresh token을 삭제한다.
func (r *TokenRepo) DeleteRefreshToken(ctx context.Context, userID uuid.UUID, tokenID string) error {
	key := refreshTokenKey(userID, tokenID)
	return r.client.Del(ctx, key).Err()
}

// DeleteAllRefreshTokens 은 유저의 모든 refresh token을 삭제한다.
func (r *TokenRepo) DeleteAllRefreshTokens(ctx context.Context, userID uuid.UUID) error {
	pattern := userRefreshTokensPattern(userID)

	var cursor uint64
	for {
		keys, nextCursor, err := r.client.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return fmt.Errorf("refresh token 스캔 실패: %w", err)
		}

		if len(keys) > 0 {
			if err := r.client.Del(ctx, keys...).Err(); err != nil {
				return fmt.Errorf("refresh token 삭제 실패: %w", err)
			}
		}

		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}

	return nil
}
