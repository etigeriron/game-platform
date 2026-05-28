// internal/infrastructure/cache/game_cache.go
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

const gameCacheTTL = 5 * time.Minute

// GameCache 는 Redis 기반 게임 정보 캐시이다.
type GameCache struct {
	client *redis.Client
}

// NewGameCache 는 GameCache를 생성한다.
func NewGameCache(client *redis.Client) *GameCache {
	return &GameCache{client: client}
}

func gameCacheKey(gameID uuid.UUID) string {
	return fmt.Sprintf("game:%s", gameID.String())
}

// Get 은 캐시에서 게임 정보를 가져온다.
func (c *GameCache) Get(ctx context.Context, gameID uuid.UUID) (*entity.Game, error) {
	key := gameCacheKey(gameID)
	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}

	var game entity.Game
	if err := json.Unmarshal(data, &game); err != nil {
		return nil, err
	}
	return &game, nil
}

// Set 은 게임 정보를 캐시에 저장한다.
func (c *GameCache) Set(ctx context.Context, game *entity.Game) error {
	key := gameCacheKey(game.ID)
	data, err := json.Marshal(game)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, data, gameCacheTTL).Err()
}

// Invalidate 는 게임의 캐시를 무효화한다.
func (c *GameCache) Invalidate(ctx context.Context, gameID uuid.UUID) error {
	key := gameCacheKey(gameID)
	return c.client.Del(ctx, key).Err()
}
