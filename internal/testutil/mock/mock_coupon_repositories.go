package mock

import (
	"context"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"

	"github.com/lagneid/game-platform/internal/domain/entity"
)

// --- CouponRepository ---

type MockCouponRepository struct {
	mock.Mock
}

func (m *MockCouponRepository) Create(ctx context.Context, coupon *entity.Coupon) (*entity.Coupon, error) {
	args := m.Called(ctx, coupon)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Coupon), args.Error(1)
}

func (m *MockCouponRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.Coupon, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Coupon), args.Error(1)
}

func (m *MockCouponRepository) FindByCode(ctx context.Context, gameID uuid.UUID, code string) (*entity.Coupon, error) {
	args := m.Called(ctx, gameID, code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Coupon), args.Error(1)
}

func (m *MockCouponRepository) Update(ctx context.Context, coupon *entity.Coupon) (*entity.Coupon, error) {
	args := m.Called(ctx, coupon)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Coupon), args.Error(1)
}

func (m *MockCouponRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockCouponRepository) ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Coupon, error) {
	args := m.Called(ctx, gameID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Coupon), args.Error(1)
}

func (m *MockCouponRepository) IncrementUses(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// --- CouponUsageRepository ---

type MockCouponUsageRepository struct {
	mock.Mock
}

func (m *MockCouponUsageRepository) Create(ctx context.Context, usage *entity.CouponUsage) (*entity.CouponUsage, error) {
	args := m.Called(ctx, usage)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.CouponUsage), args.Error(1)
}

func (m *MockCouponUsageRepository) FindByCouponAndUser(ctx context.Context, couponID, userID uuid.UUID) (*entity.CouponUsage, error) {
	args := m.Called(ctx, couponID, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.CouponUsage), args.Error(1)
}

func (m *MockCouponUsageRepository) CountByCoupon(ctx context.Context, couponID uuid.UUID) (int, error) {
	args := m.Called(ctx, couponID)
	return args.Int(0), args.Error(1)
}
