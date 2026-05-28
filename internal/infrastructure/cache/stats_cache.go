// internal/infrastructure/cache/stats_cache.go
package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const statsCacheTTL = 3 * time.Minute

// StatsCache 는 Redis 기반 통계 데이터 캐시이다.
type StatsCache struct {
	client *redis.Client
}

// NewStatsCache 는 StatsCache를 생성한다.
func NewStatsCache(client *redis.Client) *StatsCache {
	return &StatsCache{client: client}
}

func statsCacheKey(gameID uuid.UUID, statType, startDate, endDate string) string {
	return fmt.Sprintf("stats:%s:%s:%s:%s", gameID.String(), statType, startDate, endDate)
}

// Get 은 캐시에서 통계 데이터를 가져온다. result는 unmarshal 대상 포인터.
func (c *StatsCache) Get(ctx context.Context, gameID uuid.UUID, statType, startDate, endDate string, result interface{}) (bool, error) {
	key := statsCacheKey(gameID, statType, startDate, endDate)
	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return false, nil
		}
		return false, err
	}

	if err := json.Unmarshal(data, result); err != nil {
		return false, err
	}
	return true, nil
}

// Set 은 통계 데이터를 캐시에 저장한다.
func (c *StatsCache) Set(ctx context.Context, gameID uuid.UUID, statType, startDate, endDate string, data interface{}) error {
	key := statsCacheKey(gameID, statType, startDate, endDate)
	bytes, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, bytes, statsCacheTTL).Err()
}
