package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/lagneid/game-platform/ent"
	entcoupon "github.com/lagneid/game-platform/ent/coupon"
	entcouponusage "github.com/lagneid/game-platform/ent/couponusage"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// CouponRepo 는 ent 기반 쿠폰 리포지토리 구현체이다.
type CouponRepo struct {
	client *ent.Client
}

func NewCouponRepo(client *ent.Client) *CouponRepo {
	return &CouponRepo{client: client}
}

func (r *CouponRepo) Create(ctx context.Context, c *entity.Coupon) (*entity.Coupon, error) {
	create := r.client.Coupon.Create().
		SetGameID(c.GameID).
		SetCode(c.Code).
		SetCouponType(entcoupon.CouponType(string(c.CouponType))).
		SetRewards(c.Rewards).
		SetMaxUses(c.MaxUses).
		SetStartAt(c.StartAt).
		SetEndAt(c.EndAt).
		SetStatus(entcoupon.Status(string(c.Status)))
	if c.Conditions != nil {
		create.SetConditions(c.Conditions)
	}
	created, err := create.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("쿠폰 생성 실패: %w", err)
	}
	return toEntityCoupon(created), nil
}

func (r *CouponRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.Coupon, error) {
	c, err := r.client.Coupon.Query().
		Where(
			entcoupon.IDEQ(id),
			entcoupon.StatusNEQ(entcoupon.StatusDeleted),
		).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("쿠폰 조회 실패: %w", err)
	}
	return toEntityCoupon(c), nil
}

func (r *CouponRepo) FindByCode(ctx context.Context, gameID uuid.UUID, code string) (*entity.Coupon, error) {
	c, err := r.client.Coupon.Query().
		Where(
			entcoupon.GameIDEQ(gameID),
			entcoupon.CodeEQ(code),
			entcoupon.StatusNEQ(entcoupon.StatusDeleted),
		).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("쿠폰 코드 조회 실패: %w", err)
	}
	return toEntityCoupon(c), nil
}

func (r *CouponRepo) Update(ctx context.Context, c *entity.Coupon) (*entity.Coupon, error) {
	update := r.client.Coupon.UpdateOneID(c.ID).
		SetRewards(c.Rewards).
		SetMaxUses(c.MaxUses).
		SetStartAt(c.StartAt).
		SetEndAt(c.EndAt).
		SetStatus(entcoupon.Status(string(c.Status)))
	if c.Conditions != nil {
		update.SetConditions(c.Conditions)
	} else {
		update.ClearConditions()
	}
	updated, err := update.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("쿠폰 수정 실패: %w", err)
	}
	return toEntityCoupon(updated), nil
}

func (r *CouponRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.client.Coupon.DeleteOneID(id).Exec(ctx)
}

func (r *CouponRepo) ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Coupon, error) {
	coupons, err := r.client.Coupon.Query().
		Where(
			entcoupon.GameIDEQ(gameID),
			entcoupon.StatusNEQ(entcoupon.StatusDeleted),
		).
		Order(ent.Desc(entcoupon.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("쿠폰 목록 조회 실패: %w", err)
	}
	return toEntityCoupons(coupons), nil
}

func (r *CouponRepo) IncrementUses(ctx context.Context, id uuid.UUID) error {
	return r.client.Coupon.UpdateOneID(id).
		AddCurrentUses(1).
		Exec(ctx)
}

func toEntityCoupon(c *ent.Coupon) *entity.Coupon {
	return &entity.Coupon{
		ID:          c.ID,
		GameID:      c.GameID,
		Code:        c.Code,
		CouponType:  entity.CouponType(string(c.CouponType)),
		Rewards:     c.Rewards,
		MaxUses:     c.MaxUses,
		CurrentUses: c.CurrentUses,
		Conditions:  c.Conditions,
		StartAt:     c.StartAt,
		EndAt:       c.EndAt,
		Status:      entity.CouponStatus(string(c.Status)),
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
	}
}

func toEntityCoupons(coupons []*ent.Coupon) []*entity.Coupon {
	result := make([]*entity.Coupon, len(coupons))
	for i, c := range coupons {
		result[i] = toEntityCoupon(c)
	}
	return result
}

// CouponUsageRepo 는 쿠폰 사용 이력 리포지토리이다.
type CouponUsageRepo struct {
	client *ent.Client
}

func NewCouponUsageRepo(client *ent.Client) *CouponUsageRepo {
	return &CouponUsageRepo{client: client}
}

func (r *CouponUsageRepo) Create(ctx context.Context, u *entity.CouponUsage) (*entity.CouponUsage, error) {
	created, err := r.client.CouponUsage.Create().
		SetCouponID(u.CouponID).
		SetUserID(u.UserID).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("쿠폰 사용 이력 생성 실패: %w", err)
	}
	return toEntityCouponUsage(created), nil
}

func (r *CouponUsageRepo) FindByCouponAndUser(ctx context.Context, couponID, userID uuid.UUID) (*entity.CouponUsage, error) {
	u, err := r.client.CouponUsage.Query().
		Where(
			entcouponusage.CouponIDEQ(couponID),
			entcouponusage.UserIDEQ(userID),
		).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("쿠폰 사용 이력 조회 실패: %w", err)
	}
	return toEntityCouponUsage(u), nil
}

func (r *CouponUsageRepo) CountByCoupon(ctx context.Context, couponID uuid.UUID) (int, error) {
	return r.client.CouponUsage.Query().
		Where(entcouponusage.CouponIDEQ(couponID)).
		Count(ctx)
}

func toEntityCouponUsage(u *ent.CouponUsage) *entity.CouponUsage {
	return &entity.CouponUsage{
		ID:       u.ID,
		CouponID: u.CouponID,
		UserID:   u.UserID,
		UsedAt:   u.UsedAt,
	}
}
