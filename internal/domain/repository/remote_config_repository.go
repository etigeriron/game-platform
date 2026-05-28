package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// RemoteConfigRepository 는 원격 설정 데이터 접근 인터페이스이다.
type RemoteConfigRepository interface {
	Create(ctx context.Context, cfg *entity.RemoteConfig) (*entity.RemoteConfig, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entity.RemoteConfig, error)
	FindByKey(ctx context.Context, gameID uuid.UUID, key string) (*entity.RemoteConfig, error)
	Update(ctx context.Context, cfg *entity.RemoteConfig) (*entity.RemoteConfig, error)
	Delete(ctx context.Context, id uuid.UUID) error
	ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.RemoteConfig, error)
	ListActiveByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.RemoteConfig, error)
}
