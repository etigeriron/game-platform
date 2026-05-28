package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// MaintenanceRepository 는 점검 데이터 접근 인터페이스이다.
type MaintenanceRepository interface {
	Create(ctx context.Context, m *entity.Maintenance) (*entity.Maintenance, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Maintenance, error)
	Update(ctx context.Context, m *entity.Maintenance) (*entity.Maintenance, error)
	ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Maintenance, error)
	FindActiveByGameID(ctx context.Context, gameID uuid.UUID) (*entity.Maintenance, error)
}

// AppVersionRepository 는 앱 버전 데이터 접근 인터페이스이다.
type AppVersionRepository interface {
	CreateOrUpdate(ctx context.Context, v *entity.AppVersion) (*entity.AppVersion, error)
	FindByGameAndPlatform(ctx context.Context, gameID uuid.UUID, platform string) (*entity.AppVersion, error)
	ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.AppVersion, error)
}
