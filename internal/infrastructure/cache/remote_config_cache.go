package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/lagneid/game-platform/internal/domain/entity"
)

const remoteConfigCacheTTL = 5 * time.Minute

// RemoteConfigCache 는 Redis 기반 원격 설정 캐시이다.
type RemoteConfigCache struct {
	client *redis.Client
}

// NewRemoteConfigCache 는 RemoteConfigCache를 생성한다.
func NewRemoteConfigCache(client *redis.Client) *RemoteConfigCache {
	return &RemoteConfigCache{client: client}
}

func remoteConfigCacheKey(gameID uuid.UUID) string {
	return fmt.Sprintf("remoteconfig:%s", gameID.String())
}

// Get 은 캐시에서 활성 설정 목록을 가져온다.
func (c *RemoteConfigCache) Get(ctx context.Context, gameID uuid.UUID) ([]*entity.RemoteConfig, error) {
	key := remoteConfigCacheKey(gameID)
	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}

	var configs []*entity.RemoteConfig
	if err := json.Unmarshal(data, &configs); err != nil {
		return nil, err
	}
	return configs, nil
}

// Set 은 활성 설정 목록을 캐시에 저장한다.
func (c *RemoteConfigCache) Set(ctx context.Context, gameID uuid.UUID, configs []*entity.RemoteConfig) error {
	key := remoteConfigCacheKey(gameID)
	data, err := json.Marshal(configs)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, data, remoteConfigCacheTTL).Err()
}

// Invalidate 는 게임의 원격 설정 캐시를 무효화한다.
func (c *RemoteConfigCache) Invalidate(ctx context.Context, gameID uuid.UUID) error {
	key := remoteConfigCacheKey(gameID)
	return c.client.Del(ctx, key).Err()
}
