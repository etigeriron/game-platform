// internal/infrastructure/cache/redis.go
package cache

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"

	"github.com/lagneid/game-platform/internal/config"
)

// NewRedisClient 는 Redis 클라이언트를 생성하고 연결을 확인한다.
func NewRedisClient(cfg *config.RedisConfig, logger zerolog.Logger) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr(),
		Password: cfg.Password,
		DB:       cfg.DB,
		PoolSize: cfg.PoolSize,
	})

	// 연결 확인
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("Redis 연결 실패: %w", err)
	}

	logger.Info().
		Str("addr", cfg.Addr()).
		Int("db", cfg.DB).
		Msg("Redis 연결 성공")

	return client, nil
}

// Close 는 Redis 클라이언트를 닫는다.
func Close(client *redis.Client, logger zerolog.Logger) {
	if err := client.Close(); err != nil {
		logger.Error().Err(err).Msg("Redis 클라이언트 닫기 실패")
	}
}
