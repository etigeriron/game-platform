package mock

import (
	"context"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"

	"github.com/lagneid/game-platform/internal/domain/entity"
)

// --- LeaderboardRepository ---

type MockLeaderboardRepository struct {
	mock.Mock
}

func (m *MockLeaderboardRepository) Create(ctx context.Context, lb *entity.Leaderboard) (*entity.Leaderboard, error) {
	args := m.Called(ctx, lb)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Leaderboard), args.Error(1)
}

func (m *MockLeaderboardRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.Leaderboard, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Leaderboard), args.Error(1)
}

func (m *MockLeaderboardRepository) FindByName(ctx context.Context, gameID uuid.UUID, name string) (*entity.Leaderboard, error) {
	args := m.Called(ctx, gameID, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Leaderboard), args.Error(1)
}

func (m *MockLeaderboardRepository) Update(ctx context.Context, lb *entity.Leaderboard) (*entity.Leaderboard, error) {
	args := m.Called(ctx, lb)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Leaderboard), args.Error(1)
}

func (m *MockLeaderboardRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockLeaderboardRepository) ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Leaderboard, error) {
	args := m.Called(ctx, gameID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Leaderboard), args.Error(1)
}

// --- LeaderboardRankingRepository ---

type MockLeaderboardRankingRepository struct {
	mock.Mock
}

func (m *MockLeaderboardRankingRepository) SetScore(ctx context.Context, gameID, leaderboardID uuid.UUID, userID string, score float64, sortOrder entity.LeaderboardSortOrder) error {
	args := m.Called(ctx, gameID, leaderboardID, userID, score, sortOrder)
	return args.Error(0)
}

func (m *MockLeaderboardRankingRepository) GetRank(ctx context.Context, gameID, leaderboardID uuid.UUID, userID string, sortOrder entity.LeaderboardSortOrder) (int64, error) {
	args := m.Called(ctx, gameID, leaderboardID, userID, sortOrder)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockLeaderboardRankingRepository) GetScore(ctx context.Context, gameID, leaderboardID uuid.UUID, userID string) (float64, bool, error) {
	args := m.Called(ctx, gameID, leaderboardID, userID)
	return args.Get(0).(float64), args.Bool(1), args.Error(2)
}

func (m *MockLeaderboardRankingRepository) GetRankings(ctx context.Context, gameID, leaderboardID uuid.UUID, sortOrder entity.LeaderboardSortOrder, offset, limit int64) ([]*entity.LeaderboardEntry, error) {
	args := m.Called(ctx, gameID, leaderboardID, sortOrder, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.LeaderboardEntry), args.Error(1)
}

func (m *MockLeaderboardRankingRepository) GetTotalCount(ctx context.Context, gameID, leaderboardID uuid.UUID) (int64, error) {
	args := m.Called(ctx, gameID, leaderboardID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockLeaderboardRankingRepository) DeleteLeaderboard(ctx context.Context, gameID, leaderboardID uuid.UUID) error {
	args := m.Called(ctx, gameID, leaderboardID)
	return args.Error(0)
}
