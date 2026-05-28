package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// GameRepository 는 게임 데이터 접근 인터페이스이다.
type GameRepository interface {
	// FindByID 는 게임 ID로 게임을 조회한다.
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Game, error)

	// FindByAPIKey 는 API Key로 게임을 조회한다.
	FindByAPIKey(ctx context.Context, apiKey string) (*entity.Game, error)

	// Create 는 새 게임을 생성한다.
	Create(ctx context.Context, game *entity.Game) (*entity.Game, error)

	// Update 는 게임 정보를 수정한다.
	Update(ctx context.Context, game *entity.Game) (*entity.Game, error)

	// List 는 게임 목록을 조회한다.
	List(ctx context.Context) ([]*entity.Game, error)
}
