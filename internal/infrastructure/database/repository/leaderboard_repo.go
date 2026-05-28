package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/lagneid/game-platform/ent"
	entleaderboard "github.com/lagneid/game-platform/ent/leaderboard"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// LeaderboardRepo 는 ent 기반 리더보드 리포지토리 구현체이다.
type LeaderboardRepo struct {
	client *ent.Client
}

func NewLeaderboardRepo(client *ent.Client) *LeaderboardRepo {
	return &LeaderboardRepo{client: client}
}

func (r *LeaderboardRepo) Create(ctx context.Context, lb *entity.Leaderboard) (*entity.Leaderboard, error) {
	create := r.client.Leaderboard.Create().
		SetGameID(lb.GameID).
		SetName(lb.Name).
		SetDisplayName(lb.DisplayName).
		SetSortOrder(entleaderboard.SortOrder(string(lb.SortOrder))).
		SetResetSchedule(entleaderboard.ResetSchedule(string(lb.ResetSchedule))).
		SetMaxEntries(lb.MaxEntries).
		SetStatus(entleaderboard.Status(string(lb.Status)))
	if lb.SeasonStart != nil {
		create.SetSeasonStart(*lb.SeasonStart)
	}
	if lb.SeasonEnd != nil {
		create.SetSeasonEnd(*lb.SeasonEnd)
	}
	if lb.Metadata != nil {
		create.SetMetadata(lb.Metadata)
	}
	created, err := create.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("리더보드 생성 실패: %w", err)
	}
	return toEntityLeaderboard(created), nil
}

func (r *LeaderboardRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.Leaderboard, error) {
	lb, err := r.client.Leaderboard.Query().
		Where(entleaderboard.IDEQ(id)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("리더보드 조회 실패: %w", err)
	}
	return toEntityLeaderboard(lb), nil
}

func (r *LeaderboardRepo) FindByName(ctx context.Context, gameID uuid.UUID, name string) (*entity.Leaderboard, error) {
	lb, err := r.client.Leaderboard.Query().
		Where(
			entleaderboard.GameIDEQ(gameID),
			entleaderboard.NameEQ(name),
		).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("리더보드 이름 조회 실패: %w", err)
	}
	return toEntityLeaderboard(lb), nil
}

func (r *LeaderboardRepo) Update(ctx context.Context, lb *entity.Leaderboard) (*entity.Leaderboard, error) {
	update := r.client.Leaderboard.UpdateOneID(lb.ID).
		SetDisplayName(lb.DisplayName).
		SetSortOrder(entleaderboard.SortOrder(string(lb.SortOrder))).
		SetResetSchedule(entleaderboard.ResetSchedule(string(lb.ResetSchedule))).
		SetMaxEntries(lb.MaxEntries).
		SetStatus(entleaderboard.Status(string(lb.Status)))
	if lb.SeasonStart != nil {
		update.SetSeasonStart(*lb.SeasonStart)
	} else {
		update.ClearSeasonStart()
	}
	if lb.SeasonEnd != nil {
		update.SetSeasonEnd(*lb.SeasonEnd)
	} else {
		update.ClearSeasonEnd()
	}
	if lb.Metadata != nil {
		update.SetMetadata(lb.Metadata)
	} else {
		update.ClearMetadata()
	}
	updated, err := update.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("리더보드 수정 실패: %w", err)
	}
	return toEntityLeaderboard(updated), nil
}

func (r *LeaderboardRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.client.Leaderboard.DeleteOneID(id).Exec(ctx)
}

func (r *LeaderboardRepo) ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Leaderboard, error) {
	lbs, err := r.client.Leaderboard.Query().
		Where(entleaderboard.GameIDEQ(gameID)).
		Order(ent.Desc(entleaderboard.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("리더보드 목록 조회 실패: %w", err)
	}
	result := make([]*entity.Leaderboard, len(lbs))
	for i, lb := range lbs {
		result[i] = toEntityLeaderboard(lb)
	}
	return result, nil
}

func toEntityLeaderboard(lb *ent.Leaderboard) *entity.Leaderboard {
	result := &entity.Leaderboard{
		ID:            lb.ID,
		GameID:        lb.GameID,
		Name:          lb.Name,
		DisplayName:   lb.DisplayName,
		SortOrder:     entity.LeaderboardSortOrder(string(lb.SortOrder)),
		ResetSchedule: entity.LeaderboardResetSchedule(string(lb.ResetSchedule)),
		MaxEntries:    lb.MaxEntries,
		Metadata:      lb.Metadata,
		Status:        entity.LeaderboardStatus(string(lb.Status)),
		CreatedAt:     lb.CreatedAt,
		UpdatedAt:     lb.UpdatedAt,
	}
	if lb.SeasonStart != nil {
		result.SeasonStart = lb.SeasonStart
	}
	if lb.SeasonEnd != nil {
		result.SeasonEnd = lb.SeasonEnd
	}
	return result
}
