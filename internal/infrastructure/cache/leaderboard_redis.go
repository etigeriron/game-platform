package cache

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/lagneid/game-platform/internal/domain/entity"
)

// LeaderboardRedis 는 Redis Sorted Set 기반 리더보드 랭킹 리포지토리이다.
type LeaderboardRedis struct {
	client *redis.Client
}

// NewLeaderboardRedis 는 LeaderboardRedis를 생성한다.
func NewLeaderboardRedis(client *redis.Client) *LeaderboardRedis {
	return &LeaderboardRedis{client: client}
}

func leaderboardKey(gameID, leaderboardID uuid.UUID) string {
	return fmt.Sprintf("leaderboard:%s:%s", gameID.String(), leaderboardID.String())
}

// SetScore 는 유저의 점수를 등록/갱신한다.
// sortOrder가 desc이면 ZADD GT(더 높은 점수만 갱신), asc이면 ZADD LT(더 낮은 점수만 갱신).
func (r *LeaderboardRedis) SetScore(ctx context.Context, gameID, leaderboardID uuid.UUID, userID string, score float64, sortOrder entity.LeaderboardSortOrder) error {
	key := leaderboardKey(gameID, leaderboardID)
	member := redis.Z{Score: score, Member: userID}

	if sortOrder == entity.LeaderboardSortDesc {
		// 내림차순: 더 높은 점수만 갱신 (GT)
		return r.client.ZAddGT(ctx, key, member).Err()
	}
	// 오름차순: 더 낮은 점수만 갱신 (LT)
	return r.client.ZAddLT(ctx, key, member).Err()
}

// GetRank 는 유저의 순위를 조회한다. 0-based 반환. 미존재 시 -1.
func (r *LeaderboardRedis) GetRank(ctx context.Context, gameID, leaderboardID uuid.UUID, userID string, sortOrder entity.LeaderboardSortOrder) (int64, error) {
	key := leaderboardKey(gameID, leaderboardID)
	var rank int64
	var err error

	if sortOrder == entity.LeaderboardSortDesc {
		rank, err = r.client.ZRevRank(ctx, key, userID).Result()
	} else {
		rank, err = r.client.ZRank(ctx, key, userID).Result()
	}

	if err != nil {
		if err == redis.Nil {
			return -1, nil
		}
		return -1, fmt.Errorf("랭킹 조회 실패: %w", err)
	}
	return rank, nil
}

// GetScore 는 유저의 점수를 조회한다. 미존재 시 0, false 반환.
func (r *LeaderboardRedis) GetScore(ctx context.Context, gameID, leaderboardID uuid.UUID, userID string) (float64, bool, error) {
	key := leaderboardKey(gameID, leaderboardID)
	score, err := r.client.ZScore(ctx, key, userID).Result()
	if err != nil {
		if err == redis.Nil {
			return 0, false, nil
		}
		return 0, false, fmt.Errorf("점수 조회 실패: %w", err)
	}
	return score, true, nil
}

// GetRankings 는 순위 목록을 조회한다.
func (r *LeaderboardRedis) GetRankings(ctx context.Context, gameID, leaderboardID uuid.UUID, sortOrder entity.LeaderboardSortOrder, offset, limit int64) ([]*entity.LeaderboardEntry, error) {
	key := leaderboardKey(gameID, leaderboardID)
	start := offset
	stop := offset + limit - 1

	var members []redis.Z
	var err error

	if sortOrder == entity.LeaderboardSortDesc {
		members, err = r.client.ZRevRangeWithScores(ctx, key, start, stop).Result()
	} else {
		members, err = r.client.ZRangeWithScores(ctx, key, start, stop).Result()
	}

	if err != nil {
		return nil, fmt.Errorf("랭킹 목록 조회 실패: %w", err)
	}

	entries := make([]*entity.LeaderboardEntry, len(members))
	for i, m := range members {
		entries[i] = &entity.LeaderboardEntry{
			UserID: m.Member.(string),
			Score:  m.Score,
			Rank:   offset + int64(i),
		}
	}
	return entries, nil
}

// GetTotalCount 는 전체 엔트리 수를 반환한다.
func (r *LeaderboardRedis) GetTotalCount(ctx context.Context, gameID, leaderboardID uuid.UUID) (int64, error) {
	key := leaderboardKey(gameID, leaderboardID)
	count, err := r.client.ZCard(ctx, key).Result()
	if err != nil {
		return 0, fmt.Errorf("엔트리 수 조회 실패: %w", err)
	}
	return count, nil
}

// DeleteLeaderboard 는 리더보드의 모든 랭킹 데이터를 삭제한다.
func (r *LeaderboardRedis) DeleteLeaderboard(ctx context.Context, gameID, leaderboardID uuid.UUID) error {
	key := leaderboardKey(gameID, leaderboardID)
	return r.client.Del(ctx, key).Err()
}
