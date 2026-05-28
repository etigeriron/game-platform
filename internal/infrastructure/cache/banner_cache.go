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

const bannerCacheTTL = 5 * time.Minute

// BannerCache 는 Redis 기반 배너 캐시이다.
type BannerCache struct {
	client *redis.Client
}

// NewBannerCache 는 BannerCache를 생성한다.
func NewBannerCache(client *redis.Client) *BannerCache {
	return &BannerCache{client: client}
}

func bannerCacheKey(gameID uuid.UUID, platform string) string {
	return fmt.Sprintf("banners:%s:%s", gameID.String(), platform)
}

// Get 은 캐시에서 배너 목록을 가져온다.
func (c *BannerCache) Get(ctx context.Context, gameID uuid.UUID, platform string) ([]*entity.Banner, error) {
	key := bannerCacheKey(gameID, platform)
	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}

	var banners []*entity.Banner
	if err := json.Unmarshal(data, &banners); err != nil {
		return nil, err
	}
	return banners, nil
}

// Set 은 배너 목록을 캐시에 저장한다.
func (c *BannerCache) Set(ctx context.Context, gameID uuid.UUID, platform string, banners []*entity.Banner) error {
	key := bannerCacheKey(gameID, platform)
	data, err := json.Marshal(banners)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, data, bannerCacheTTL).Err()
}

// Invalidate 는 게임의 배너 캐시를 무효화한다.
func (c *BannerCache) Invalidate(ctx context.Context, gameID uuid.UUID) error {
	pattern := fmt.Sprintf("banners:%s:*", gameID.String())
	var cursor uint64
	for {
		keys, nextCursor, err := c.client.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			c.client.Del(ctx, keys...)
		}
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
	return nil
}
