package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// AdminRepository 는 관리자 데이터 접근 인터페이스이다.
type AdminRepository interface {
	Create(ctx context.Context, admin *entity.Admin) (*entity.Admin, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Admin, error)
	FindByEmail(ctx context.Context, email string) (*entity.Admin, error)
	Update(ctx context.Context, admin *entity.Admin) (*entity.Admin, error)
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context) ([]*entity.Admin, error)
}

// AuditLogRepository 는 감사 로그 데이터 접근 인터페이스이다.
type AuditLogRepository interface {
	Create(ctx context.Context, log *entity.AuditLog) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.AuditLog, error)
	ListByAdmin(ctx context.Context, adminID uuid.UUID, limit int) ([]*entity.AuditLog, error)
	ListRecent(ctx context.Context, limit int) ([]*entity.AuditLog, error)
	SearchByAdminName(ctx context.Context, query string, limit int) ([]*entity.AuditLog, error)
}
