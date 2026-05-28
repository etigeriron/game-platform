package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// LeaderboardRepository 는 리더보드 메타데이터(PostgreSQL) 접근 인터페이스이다.
type LeaderboardRepository interface {
	Create(ctx context.Context, lb *entity.Leaderboard) (*entity.Leaderboard, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Leaderboard, error)
	FindByName(ctx context.Context, gameID uuid.UUID, name string) (*entity.Leaderboard, error)
	Update(ctx context.Context, lb *entity.Leaderboard) (*entity.Leaderboard, error)
	Delete(ctx context.Context, id uuid.UUID) error
	ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Leaderboard, error)
}

// LeaderboardRankingRepository 는 Redis Sorted Set 기반 랭킹 데이터 접근 인터페이스이다.
type LeaderboardRankingRepository interface {
	// SetScore 는 유저의 점수를 등록/갱신한다 (ZADD).
	// sortOrder가 desc이면 GT(더 높은 점수만 갱신), asc이면 LT(더 낮은 점수만 갱신).
	SetScore(ctx context.Context, gameID, leaderboardID uuid.UUID, userID string, score float64, sortOrder entity.LeaderboardSortOrder) error

	// GetRank 는 유저의 순위를 조회한다 (ZREVRANK / ZRANK). 0-based 반환, 미존재 시 -1.
	GetRank(ctx context.Context, gameID, leaderboardID uuid.UUID, userID string, sortOrder entity.LeaderboardSortOrder) (int64, error)

	// GetScore 는 유저의 점수를 조회한다 (ZSCORE). 미존재 시 0, false 반환.
	GetScore(ctx context.Context, gameID, leaderboardID uuid.UUID, userID string) (float64, bool, error)

	// GetRankings 는 순위 목록을 조회한다 (ZREVRANGE / ZRANGE WITH SCORES).
	GetRankings(ctx context.Context, gameID, leaderboardID uuid.UUID, sortOrder entity.LeaderboardSortOrder, offset, limit int64) ([]*entity.LeaderboardEntry, error)

	// GetTotalCount 는 전체 엔트리 수를 반환한다 (ZCARD).
	GetTotalCount(ctx context.Context, gameID, leaderboardID uuid.UUID) (int64, error)

	// DeleteLeaderboard 는 리더보드의 모든 랭킹 데이터를 삭제한다 (DEL).
	DeleteLeaderboard(ctx context.Context, gameID, leaderboardID uuid.UUID) error
}
