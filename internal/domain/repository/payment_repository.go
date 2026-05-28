package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// ProductRepository 는 상품 데이터 접근 인터페이스이다.
type ProductRepository interface {
	Create(ctx context.Context, p *entity.Product) (*entity.Product, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Product, error)
	Update(ctx context.Context, p *entity.Product) (*entity.Product, error)
	ListByGameID(ctx context.Context, gameID uuid.UUID, activeOnly bool) ([]*entity.Product, error)
}

// PaymentRepository 는 결제 데이터 접근 인터페이스이다.
type PaymentRepository interface {
	Create(ctx context.Context, p *entity.Payment) (*entity.Payment, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Payment, error)
	FindByTransactionID(ctx context.Context, transactionID string) (*entity.Payment, error)
	Update(ctx context.Context, p *entity.Payment) (*entity.Payment, error)
	ListByUserAndGame(ctx context.Context, userID, gameID uuid.UUID) ([]*entity.Payment, error)
	ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Payment, error)
}
