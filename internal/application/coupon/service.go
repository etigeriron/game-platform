package coupon

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/internal/domain/repository"
	"github.com/lagneid/game-platform/pkg/apperror"
)

const timeLayout = "2006-01-02T15:04:05Z07:00"

type Service struct {
	couponRepo repository.CouponRepository
	usageRepo  repository.CouponUsageRepository
	logger     zerolog.Logger
}

func NewService(
	couponRepo repository.CouponRepository,
	usageRepo repository.CouponUsageRepository,
	logger zerolog.Logger,
) *Service {
	return &Service{
		couponRepo: couponRepo,
		usageRepo:  usageRepo,
		logger:     logger,
	}
}

// Create 는 쿠폰을 생성한다 (어드민).
func (s *Service) Create(ctx context.Context, gameID uuid.UUID, req *entity.CreateCouponRequest) (*entity.Coupon, error) {
	startAt, err := time.Parse(timeLayout, req.StartAt)
	if err != nil {
		return nil, apperror.ErrValidation("start_at 형식이 잘못되었습니다 (ISO 8601)", nil)
	}
	endAt, err := time.Parse(timeLayout, req.EndAt)
	if err != nil {
		return nil, apperror.ErrValidation("end_at 형식이 잘못되었습니다 (ISO 8601)", nil)
	}

	existing, err := s.couponRepo.FindByCode(ctx, gameID, req.Code)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if existing != nil {
		return nil, apperror.ErrConflict("COUPON", "이미 존재하는 쿠폰 코드입니다")
	}

	coupon := &entity.Coupon{
		GameID:     gameID,
		Code:       req.Code,
		CouponType: entity.CouponType(req.CouponType),
		Rewards:    req.Rewards,
		MaxUses:    req.MaxUses,
		Conditions: req.Conditions,
		StartAt:    startAt,
		EndAt:      endAt,
		Status:     entity.CouponStatusActive,
	}

	created, err := s.couponRepo.Create(ctx, coupon)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	s.logger.Info().Str("coupon_id", created.ID.String()).Str("code", created.Code).Msg("쿠폰 생성")
	return created, nil
}

// GetByID 는 쿠폰 상세를 조회한다 (어드민).
func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*entity.Coupon, error) {
	c, err := s.couponRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if c == nil {
		return nil, apperror.ErrNotFound("COUPON")
	}
	return c, nil
}

// Update 는 쿠폰을 수정한다 (어드민).
func (s *Service) Update(ctx context.Context, id uuid.UUID, req *entity.UpdateCouponRequest) (*entity.Coupon, error) {
	existing, err := s.couponRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if existing == nil {
		return nil, apperror.ErrNotFound("COUPON")
	}

	if req.Rewards != nil {
		existing.Rewards = *req.Rewards
	}
	if req.MaxUses != nil {
		existing.MaxUses = *req.MaxUses
	}
	if req.Conditions != nil {
		existing.Conditions = *req.Conditions
	}
	if req.StartAt != nil {
		t, err := time.Parse(timeLayout, *req.StartAt)
		if err != nil {
			return nil, apperror.ErrValidation("start_at 형식 오류", nil)
		}
		existing.StartAt = t
	}
	if req.EndAt != nil {
		t, err := time.Parse(timeLayout, *req.EndAt)
		if err != nil {
			return nil, apperror.ErrValidation("end_at 형식 오류", nil)
		}
		existing.EndAt = t
	}
	if req.Status != nil {
		existing.Status = entity.CouponStatus(*req.Status)
	}

	updated, err := s.couponRepo.Update(ctx, existing)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return updated, nil
}

// Delete 는 쿠폰을 soft delete 한다 (어드민). status를 deleted로 변경한다.
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	existing, err := s.couponRepo.FindByID(ctx, id)
	if err != nil {
		return apperror.ErrInternal(err)
	}
	if existing == nil {
		return apperror.ErrNotFound("COUPON")
	}
	existing.Status = entity.CouponStatusDeleted
	if _, err := s.couponRepo.Update(ctx, existing); err != nil {
		return apperror.ErrInternal(err)
	}
	return nil
}

// ListByGameID 는 게임의 쿠폰 목록을 조회한다 (어드민).
func (s *Service) ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Coupon, error) {
	coupons, err := s.couponRepo.ListByGameID(ctx, gameID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return coupons, nil
}

// Redeem 은 쿠폰을 사용한다 (클라이언트).
func (s *Service) Redeem(ctx context.Context, gameID, userID uuid.UUID, code string) (*entity.RedeemCouponResponse, error) {
	coupon, err := s.couponRepo.FindByCode(ctx, gameID, code)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if coupon == nil {
		return nil, apperror.ErrNotFound("COUPON")
	}

	if coupon.Status != entity.CouponStatusActive {
		return nil, apperror.ErrBadRequest("비활성화된 쿠폰입니다")
	}

	now := time.Now()
	if now.Before(coupon.StartAt) {
		return nil, apperror.ErrBadRequest("아직 사용할 수 없는 쿠폰입니다")
	}
	if now.After(coupon.EndAt) {
		return nil, apperror.ErrBadRequest("만료된 쿠폰입니다")
	}

	if coupon.MaxUses > 0 && coupon.CurrentUses >= coupon.MaxUses {
		return nil, apperror.ErrBadRequest("쿠폰 사용 횟수가 초과되었습니다")
	}

	existingUsage, err := s.usageRepo.FindByCouponAndUser(ctx, coupon.ID, userID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if existingUsage != nil {
		return nil, apperror.ErrConflict("COUPON_USAGE", "이미 사용한 쿠폰입니다")
	}

	usage := &entity.CouponUsage{CouponID: coupon.ID, UserID: userID}
	if _, err := s.usageRepo.Create(ctx, usage); err != nil {
		return nil, apperror.ErrInternal(err)
	}

	if err := s.couponRepo.IncrementUses(ctx, coupon.ID); err != nil {
		return nil, apperror.ErrInternal(err)
	}

	s.logger.Info().
		Str("coupon_id", coupon.ID.String()).
		Str("user_id", userID.String()).
		Str("code", code).
		Msg("쿠폰 사용")

	return &entity.RedeemCouponResponse{
		CouponID: coupon.ID,
		Code:     coupon.Code,
		Rewards:  coupon.Rewards,
	}, nil
}
