package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// CouponRepository 는 쿠폰 데이터 접근 인터페이스이다.
type CouponRepository interface {
	Create(ctx context.Context, coupon *entity.Coupon) (*entity.Coupon, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Coupon, error)
	FindByCode(ctx context.Context, gameID uuid.UUID, code string) (*entity.Coupon, error)
	Update(ctx context.Context, coupon *entity.Coupon) (*entity.Coupon, error)
	Delete(ctx context.Context, id uuid.UUID) error
	ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Coupon, error)
	IncrementUses(ctx context.Context, id uuid.UUID) error
}

// CouponUsageRepository 는 쿠폰 사용 이력 접근 인터페이스이다.
type CouponUsageRepository interface {
	Create(ctx context.Context, usage *entity.CouponUsage) (*entity.CouponUsage, error)
	FindByCouponAndUser(ctx context.Context, couponID, userID uuid.UUID) (*entity.CouponUsage, error)
	CountByCoupon(ctx context.Context, couponID uuid.UUID) (int, error)
}
