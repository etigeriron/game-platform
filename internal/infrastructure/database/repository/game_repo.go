package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/lagneid/game-platform/ent"
	"github.com/lagneid/game-platform/ent/game"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// GameRepo 는 ent 기반 게임 리포지토리 구현체이다.
type GameRepo struct {
	client *ent.Client
}

// NewGameRepo 는 GameRepo를 생성한다.
func NewGameRepo(client *ent.Client) *GameRepo {
	return &GameRepo{client: client}
}

// FindByID 는 게임 ID로 게임을 조회한다.
func (r *GameRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.Game, error) {
	g, err := r.client.Game.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("게임 조회 실패: %w", err)
	}
	return toEntityGame(g), nil
}

// FindByAPIKey 는 API Key로 게임을 조회한다.
func (r *GameRepo) FindByAPIKey(ctx context.Context, apiKey string) (*entity.Game, error) {
	g, err := r.client.Game.Query().
		Where(game.APIKeyEQ(apiKey)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("게임 조회 실패 (api_key): %w", err)
	}
	return toEntityGame(g), nil
}

// Create 는 새 게임을 생성한다.
func (r *GameRepo) Create(ctx context.Context, g *entity.Game) (*entity.Game, error) {
	created, err := r.client.Game.Create().
		SetName(g.Name).
		SetPackageName(g.PackageName).
		SetAPIKey(g.APIKey).
		SetAPISecret(g.APISecret).
		SetStatus(game.Status(string(g.Status))).
		SetSettings(g.Settings).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("게임 생성 실패: %w", err)
	}
	return toEntityGame(created), nil
}

// Update 는 게임 정보를 수정한다.
func (r *GameRepo) Update(ctx context.Context, g *entity.Game) (*entity.Game, error) {
	updated, err := r.client.Game.UpdateOneID(g.ID).
		SetName(g.Name).
		SetPackageName(g.PackageName).
		SetStatus(game.Status(string(g.Status))).
		SetSettings(g.Settings).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("게임 수정 실패: %w", err)
	}
	return toEntityGame(updated), nil
}

// List 는 게임 목록을 조회한다.
func (r *GameRepo) List(ctx context.Context) ([]*entity.Game, error) {
	games, err := r.client.Game.Query().
		Order(ent.Desc(game.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("게임 목록 조회 실패: %w", err)
	}

	result := make([]*entity.Game, len(games))
	for i, g := range games {
		result[i] = toEntityGame(g)
	}
	return result, nil
}

func toEntityGame(g *ent.Game) *entity.Game {
	return &entity.Game{
		ID:          g.ID,
		Name:        g.Name,
		PackageName: g.PackageName,
		APIKey:      g.APIKey,
		APISecret:   g.APISecret,
		Status:      entity.GameStatus(string(g.Status)),
		Settings:    g.Settings,
		CreatedAt:   g.CreatedAt,
		UpdatedAt:   g.UpdatedAt,
	}
}
