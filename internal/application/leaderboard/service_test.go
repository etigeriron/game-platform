package leaderboard

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/lagneid/game-platform/internal/domain/entity"
	mockrepo "github.com/lagneid/game-platform/internal/testutil/mock"
)

func newTestLeaderboardService() (
	*Service,
	*mockrepo.MockLeaderboardRepository,
	*mockrepo.MockLeaderboardRankingRepository,
) {
	lbRepo := new(mockrepo.MockLeaderboardRepository)
	rankingRepo := new(mockrepo.MockLeaderboardRankingRepository)
	logger := zerolog.Nop()
	svc := NewService(lbRepo, rankingRepo, logger)
	return svc, lbRepo, rankingRepo
}

func TestSubmitScore_Success(t *testing.T) {
	svc, lbRepo, rankingRepo := newTestLeaderboardService()
	ctx := context.Background()

	gameID := uuid.New()
	lbID := uuid.New()
	userID := "user-abc"

	lb := &entity.Leaderboard{
		ID:        lbID,
		GameID:    gameID,
		SortOrder: entity.LeaderboardSortDesc,
		Status:    entity.LeaderboardStatusActive,
	}

	lbRepo.On("FindByID", ctx, lbID).Return(lb, nil)
	rankingRepo.On("SetScore", ctx, gameID, lbID, userID, float64(1500), entity.LeaderboardSortDesc).Return(nil)
	rankingRepo.On("GetScore", ctx, gameID, lbID, userID).Return(float64(1500), true, nil)
	rankingRepo.On("GetRank", ctx, gameID, lbID, userID, entity.LeaderboardSortDesc).Return(int64(2), nil)

	result, err := svc.SubmitScore(ctx, gameID, lbID, userID, 1500)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, float64(1500), result.Score)
	assert.Equal(t, int64(3), result.Rank) // 0-based 2 + 1 = 3
}

func TestSubmitScore_LeaderboardNotFound(t *testing.T) {
	svc, lbRepo, _ := newTestLeaderboardService()
	ctx := context.Background()

	lbID := uuid.New()
	lbRepo.On("FindByID", ctx, lbID).Return(nil, nil)

	result, err := svc.SubmitScore(ctx, uuid.New(), lbID, "user", 100)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "NOT_FOUND")
}

func TestSubmitScore_GameMismatch(t *testing.T) {
	svc, lbRepo, _ := newTestLeaderboardService()
	ctx := context.Background()

	lbID := uuid.New()
	lb := &entity.Leaderboard{ID: lbID, GameID: uuid.New(), Status: entity.LeaderboardStatusActive}
	lbRepo.On("FindByID", ctx, lbID).Return(lb, nil)

	result, err := svc.SubmitScore(ctx, uuid.New(), lbID, "user", 100)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "NOT_FOUND")
}

func TestSubmitScore_InactiveLeaderboard(t *testing.T) {
	svc, lbRepo, _ := newTestLeaderboardService()
	ctx := context.Background()

	gameID := uuid.New()
	lbID := uuid.New()
	lb := &entity.Leaderboard{ID: lbID, GameID: gameID, Status: entity.LeaderboardStatusInactive}
	lbRepo.On("FindByID", ctx, lbID).Return(lb, nil)

	result, err := svc.SubmitScore(ctx, gameID, lbID, "user", 100)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "비활성화된 리더보드")
}

func TestGetRankings_Success(t *testing.T) {
	svc, lbRepo, rankingRepo := newTestLeaderboardService()
	ctx := context.Background()

	gameID := uuid.New()
	lbID := uuid.New()
	lb := &entity.Leaderboard{ID: lbID, GameID: gameID, SortOrder: entity.LeaderboardSortDesc}

	entries := []*entity.LeaderboardEntry{
		{UserID: "user-1", Score: 2000, Rank: 0},
		{UserID: "user-2", Score: 1500, Rank: 1},
	}

	lbRepo.On("FindByID", ctx, lbID).Return(lb, nil)
	rankingRepo.On("GetRankings", ctx, gameID, lbID, entity.LeaderboardSortDesc, int64(0), int64(10)).Return(entries, nil)
	rankingRepo.On("GetTotalCount", ctx, gameID, lbID).Return(int64(50), nil)

	result, err := svc.GetRankings(ctx, gameID, lbID, 0, 10)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Len(t, result.Entries, 2)
	assert.Equal(t, int64(1), result.Entries[0].Rank)
	assert.Equal(t, int64(2), result.Entries[1].Rank)
	assert.Equal(t, int64(50), result.Total)
}

func TestGetMyRank_Success(t *testing.T) {
	svc, lbRepo, rankingRepo := newTestLeaderboardService()
	ctx := context.Background()

	gameID := uuid.New()
	lbID := uuid.New()
	lb := &entity.Leaderboard{ID: lbID, GameID: gameID, SortOrder: entity.LeaderboardSortDesc}

	lbRepo.On("FindByID", ctx, lbID).Return(lb, nil)
	rankingRepo.On("GetScore", ctx, gameID, lbID, "user-me").Return(float64(1234), true, nil)
	rankingRepo.On("GetRank", ctx, gameID, lbID, "user-me", entity.LeaderboardSortDesc).Return(int64(4), nil)

	result, err := svc.GetMyRank(ctx, gameID, lbID, "user-me")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, float64(1234), result.Score)
	assert.Equal(t, int64(5), result.Rank)
}

func TestGetMyRank_NotRanked(t *testing.T) {
	svc, lbRepo, rankingRepo := newTestLeaderboardService()
	ctx := context.Background()

	gameID := uuid.New()
	lbID := uuid.New()
	lb := &entity.Leaderboard{ID: lbID, GameID: gameID, SortOrder: entity.LeaderboardSortDesc}

	lbRepo.On("FindByID", ctx, lbID).Return(lb, nil)
	rankingRepo.On("GetScore", ctx, gameID, lbID, "new-user").Return(float64(0), false, nil)

	result, err := svc.GetMyRank(ctx, gameID, lbID, "new-user")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, int64(-1), result.Rank)
}

func TestCreate_Success(t *testing.T) {
	svc, lbRepo, _ := newTestLeaderboardService()
	ctx := context.Background()

	gameID := uuid.New()
	req := &entity.CreateLeaderboardRequest{
		Name:          "weekly-score",
		DisplayName:   "Weekly Score",
		SortOrder:     "desc",
		ResetSchedule: "weekly",
		MaxEntries:    1000,
	}

	lbRepo.On("FindByName", ctx, gameID, "weekly-score").Return(nil, nil)
	created := &entity.Leaderboard{ID: uuid.New(), GameID: gameID, Name: "weekly-score"}
	lbRepo.On("Create", ctx, mock.AnythingOfType("*entity.Leaderboard")).Return(created, nil)

	result, err := svc.Create(ctx, gameID, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "weekly-score", result.Name)
}

func TestCreate_DuplicateName(t *testing.T) {
	svc, lbRepo, _ := newTestLeaderboardService()
	ctx := context.Background()

	gameID := uuid.New()
	req := &entity.CreateLeaderboardRequest{
		Name: "existing", DisplayName: "Existing", SortOrder: "desc", ResetSchedule: "none",
	}

	existing := &entity.Leaderboard{ID: uuid.New(), Name: "existing"}
	lbRepo.On("FindByName", ctx, gameID, "existing").Return(existing, nil)

	result, err := svc.Create(ctx, gameID, req)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "CONFLICT")
}

func TestResetLeaderboard_Success(t *testing.T) {
	svc, lbRepo, rankingRepo := newTestLeaderboardService()
	ctx := context.Background()

	gameID := uuid.New()
	lbID := uuid.New()
	lb := &entity.Leaderboard{ID: lbID, GameID: gameID}

	lbRepo.On("FindByID", ctx, lbID).Return(lb, nil)
	rankingRepo.On("DeleteLeaderboard", ctx, gameID, lbID).Return(nil)

	err := svc.ResetLeaderboard(ctx, gameID, lbID)
	assert.NoError(t, err)
}

func TestDelete_Success(t *testing.T) {
	svc, lbRepo, rankingRepo := newTestLeaderboardService()
	ctx := context.Background()

	gameID := uuid.New()
	lbID := uuid.New()
	lb := &entity.Leaderboard{ID: lbID, GameID: gameID}

	lbRepo.On("FindByID", ctx, lbID).Return(lb, nil)
	rankingRepo.On("DeleteLeaderboard", ctx, gameID, lbID).Return(nil)
	lbRepo.On("Delete", ctx, lbID).Return(nil)

	err := svc.Delete(ctx, gameID, lbID)
	assert.NoError(t, err)
}

func TestDelete_RedisError_StillDeletes(t *testing.T) {
	svc, lbRepo, rankingRepo := newTestLeaderboardService()
	ctx := context.Background()

	gameID := uuid.New()
	lbID := uuid.New()
	lb := &entity.Leaderboard{ID: lbID, GameID: gameID}

	lbRepo.On("FindByID", ctx, lbID).Return(lb, nil)
	rankingRepo.On("DeleteLeaderboard", ctx, gameID, lbID).Return(errors.New("redis error"))
	lbRepo.On("Delete", ctx, lbID).Return(nil)

	err := svc.Delete(ctx, gameID, lbID)
	assert.NoError(t, err)
	lbRepo.AssertCalled(t, "Delete", ctx, lbID)
}
