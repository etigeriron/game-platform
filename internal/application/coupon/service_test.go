package coupon

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/lagneid/game-platform/internal/domain/entity"
	mockrepo "github.com/lagneid/game-platform/internal/testutil/mock"
)

func newTestCouponService() (
	*Service,
	*mockrepo.MockCouponRepository,
	*mockrepo.MockCouponUsageRepository,
) {
	couponRepo := new(mockrepo.MockCouponRepository)
	usageRepo := new(mockrepo.MockCouponUsageRepository)
	logger := zerolog.Nop()
	svc := NewService(couponRepo, usageRepo, logger)
	return svc, couponRepo, usageRepo
}

// --- Create Tests ---

func TestCreate_Success(t *testing.T) {
	svc, couponRepo, _ := newTestCouponService()
	ctx := context.Background()

	gameID := uuid.New()
	now := time.Now()
	req := &entity.CreateCouponRequest{
		Code:       "WELCOME2026",
		CouponType: "single",
		Rewards:    []map[string]interface{}{{"type": "gold", "amount": 100}},
		MaxUses:    1000,
		StartAt:    now.Format(timeLayout),
		EndAt:      now.Add(24 * time.Hour).Format(timeLayout),
	}

	couponRepo.On("FindByCode", ctx, gameID, "WELCOME2026").Return(nil, nil)
	created := &entity.Coupon{
		ID:     uuid.New(),
		GameID: gameID,
		Code:   "WELCOME2026",
		Status: entity.CouponStatusActive,
	}
	couponRepo.On("Create", ctx, mock.AnythingOfType("*entity.Coupon")).Return(created, nil)

	result, err := svc.Create(ctx, gameID, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "WELCOME2026", result.Code)
}

func TestCreate_DuplicateCode(t *testing.T) {
	svc, couponRepo, _ := newTestCouponService()
	ctx := context.Background()

	gameID := uuid.New()
	now := time.Now()
	req := &entity.CreateCouponRequest{
		Code:       "EXISTING",
		CouponType: "single",
		Rewards:    []map[string]interface{}{{"type": "gold", "amount": 50}},
		StartAt:    now.Format(timeLayout),
		EndAt:      now.Add(24 * time.Hour).Format(timeLayout),
	}

	existing := &entity.Coupon{ID: uuid.New(), Code: "EXISTING"}
	couponRepo.On("FindByCode", ctx, gameID, "EXISTING").Return(existing, nil)

	result, err := svc.Create(ctx, gameID, req)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "CONFLICT")
}

func TestCreate_InvalidDateFormat(t *testing.T) {
	svc, _, _ := newTestCouponService()
	ctx := context.Background()

	req := &entity.CreateCouponRequest{
		Code:       "BAD",
		CouponType: "single",
		Rewards:    []map[string]interface{}{},
		StartAt:    "invalid",
		EndAt:      "invalid",
	}

	result, err := svc.Create(ctx, uuid.New(), req)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "start_at 형식이 잘못되었습니다")
}

// --- Redeem Tests ---

func TestRedeem_Success(t *testing.T) {
	svc, couponRepo, usageRepo := newTestCouponService()
	ctx := context.Background()

	gameID := uuid.New()
	userID := uuid.New()
	couponID := uuid.New()

	coupon := &entity.Coupon{
		ID:          couponID,
		GameID:      gameID,
		Code:        "REDEEM-ME",
		CouponType:  entity.CouponTypeSingle,
		Rewards:     []map[string]interface{}{{"type": "gem", "amount": 500}},
		MaxUses:     100,
		CurrentUses: 5,
		Status:      entity.CouponStatusActive,
		StartAt:     time.Now().Add(-1 * time.Hour),
		EndAt:       time.Now().Add(1 * time.Hour),
	}

	couponRepo.On("FindByCode", ctx, gameID, "REDEEM-ME").Return(coupon, nil)
	usageRepo.On("FindByCouponAndUser", ctx, couponID, userID).Return(nil, nil)
	usageRepo.On("Create", ctx, mock.AnythingOfType("*entity.CouponUsage")).Return(&entity.CouponUsage{}, nil)
	couponRepo.On("IncrementUses", ctx, couponID).Return(nil)

	result, err := svc.Redeem(ctx, gameID, userID, "REDEEM-ME")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "REDEEM-ME", result.Code)
	assert.Len(t, result.Rewards, 1)
}

func TestRedeem_CouponNotFound(t *testing.T) {
	svc, couponRepo, _ := newTestCouponService()
	ctx := context.Background()

	couponRepo.On("FindByCode", ctx, mock.Anything, "NOEXIST").Return(nil, nil)

	result, err := svc.Redeem(ctx, uuid.New(), uuid.New(), "NOEXIST")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "NOT_FOUND")
}

func TestRedeem_InactiveCoupon(t *testing.T) {
	svc, couponRepo, _ := newTestCouponService()
	ctx := context.Background()

	gameID := uuid.New()
	coupon := &entity.Coupon{
		ID:     uuid.New(),
		Code:   "INACTIVE",
		Status: entity.CouponStatusInactive,
	}
	couponRepo.On("FindByCode", ctx, gameID, "INACTIVE").Return(coupon, nil)

	result, err := svc.Redeem(ctx, gameID, uuid.New(), "INACTIVE")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "비활성화된 쿠폰")
}

func TestRedeem_ExpiredCoupon(t *testing.T) {
	svc, couponRepo, _ := newTestCouponService()
	ctx := context.Background()

	gameID := uuid.New()
	coupon := &entity.Coupon{
		ID:      uuid.New(),
		Code:    "EXPIRED",
		Status:  entity.CouponStatusActive,
		StartAt: time.Now().Add(-48 * time.Hour),
		EndAt:   time.Now().Add(-24 * time.Hour),
	}
	couponRepo.On("FindByCode", ctx, gameID, "EXPIRED").Return(coupon, nil)

	result, err := svc.Redeem(ctx, gameID, uuid.New(), "EXPIRED")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "만료된 쿠폰")
}

func TestRedeem_MaxUsesExceeded(t *testing.T) {
	svc, couponRepo, _ := newTestCouponService()
	ctx := context.Background()

	gameID := uuid.New()
	coupon := &entity.Coupon{
		ID:          uuid.New(),
		Code:        "FULL",
		Status:      entity.CouponStatusActive,
		MaxUses:     10,
		CurrentUses: 10,
		StartAt:     time.Now().Add(-1 * time.Hour),
		EndAt:       time.Now().Add(1 * time.Hour),
	}
	couponRepo.On("FindByCode", ctx, gameID, "FULL").Return(coupon, nil)

	result, err := svc.Redeem(ctx, gameID, uuid.New(), "FULL")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "사용 횟수가 초과")
}

func TestRedeem_AlreadyUsed(t *testing.T) {
	svc, couponRepo, usageRepo := newTestCouponService()
	ctx := context.Background()

	gameID := uuid.New()
	userID := uuid.New()
	couponID := uuid.New()

	coupon := &entity.Coupon{
		ID:          couponID,
		Code:        "USED",
		Status:      entity.CouponStatusActive,
		MaxUses:     100,
		CurrentUses: 5,
		StartAt:     time.Now().Add(-1 * time.Hour),
		EndAt:       time.Now().Add(1 * time.Hour),
	}
	couponRepo.On("FindByCode", ctx, gameID, "USED").Return(coupon, nil)
	existingUsage := &entity.CouponUsage{ID: uuid.New(), CouponID: couponID, UserID: userID}
	usageRepo.On("FindByCouponAndUser", ctx, couponID, userID).Return(existingUsage, nil)

	result, err := svc.Redeem(ctx, gameID, userID, "USED")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "CONFLICT")
}

// --- Delete Tests ---

func TestDelete_Success(t *testing.T) {
	svc, couponRepo, _ := newTestCouponService()
	ctx := context.Background()

	couponID := uuid.New()
	existing := &entity.Coupon{ID: couponID, Status: entity.CouponStatusActive}
	couponRepo.On("FindByID", ctx, couponID).Return(existing, nil)
	couponRepo.On("Update", ctx, mock.AnythingOfType("*entity.Coupon")).Return(existing, nil)

	err := svc.Delete(ctx, couponID)

	assert.NoError(t, err)
}

func TestDelete_NotFound(t *testing.T) {
	svc, couponRepo, _ := newTestCouponService()
	ctx := context.Background()

	couponID := uuid.New()
	couponRepo.On("FindByID", ctx, couponID).Return(nil, nil)

	err := svc.Delete(ctx, couponID)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "NOT_FOUND")
}

func TestDelete_RepoError(t *testing.T) {
	svc, couponRepo, _ := newTestCouponService()
	ctx := context.Background()

	couponID := uuid.New()
	couponRepo.On("FindByID", ctx, couponID).Return(nil, errors.New("db error"))

	err := svc.Delete(ctx, couponID)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "INTERNAL_ERROR")
}
