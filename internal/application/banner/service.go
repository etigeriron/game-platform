package banner

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/internal/domain/repository"
	"github.com/lagneid/game-platform/internal/infrastructure/cache"
	"github.com/lagneid/game-platform/pkg/apperror"
)

const timeLayout = "2006-01-02T15:04:05Z07:00"

// Service 는 배너 서비스 구현체이다.
type Service struct {
	bannerRepo  repository.BannerRepository
	bannerCache *cache.BannerCache
	logger      zerolog.Logger
}

// NewService 는 배너 서비스를 생성한다.
func NewService(
	bannerRepo repository.BannerRepository,
	bannerCache *cache.BannerCache,
	logger zerolog.Logger,
) *Service {
	return &Service{
		bannerRepo:  bannerRepo,
		bannerCache: bannerCache,
		logger:      logger,
	}
}

// Create 는 배너를 생성한다 (어드민).
func (s *Service) Create(ctx context.Context, gameID uuid.UUID, req *entity.CreateBannerRequest) (*entity.Banner, error) {
	startAt, err := time.Parse(timeLayout, req.StartAt)
	if err != nil {
		return nil, apperror.ErrValidation("start_at 형식이 잘못되었습니다 (ISO 8601)", nil)
	}
	endAt, err := time.Parse(timeLayout, req.EndAt)
	if err != nil {
		return nil, apperror.ErrValidation("end_at 형식이 잘못되었습니다 (ISO 8601)", nil)
	}
	if endAt.Before(startAt) {
		return nil, apperror.ErrValidation("end_at은 start_at 이후여야 합니다", nil)
	}

	b := &entity.Banner{
		GameID:    gameID,
		Title:     req.Title,
		ImageURL:  req.ImageURL,
		LinkURL:   req.LinkURL,
		LinkType:  entity.BannerLinkType(defaultStr(req.LinkType, "external")),
		Position:  entity.BannerPosition(defaultStr(req.Position, "main")),
		Priority:  req.Priority,
		IsRolling: req.IsRolling,
		Platform:  entity.BannerPlatform(defaultStr(req.Platform, "all")),
		StartAt:   startAt,
		EndAt:     endAt,
		Status:    entity.BannerStatusDraft,
	}

	created, err := s.bannerRepo.Create(ctx, b)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	// 캐시 무효화
	_ = s.bannerCache.Invalidate(ctx, gameID)

	s.logger.Info().Str("banner_id", created.ID.String()).Str("game_id", gameID.String()).Msg("배너 생성")
	return created, nil
}

// GetByID 는 배너를 조회한다.
func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*entity.Banner, error) {
	b, err := s.bannerRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if b == nil {
		return nil, apperror.ErrNotFound("BANNER")
	}
	return b, nil
}

// Update 는 배너를 수정한다 (어드민).
func (s *Service) Update(ctx context.Context, id uuid.UUID, req *entity.UpdateBannerRequest) (*entity.Banner, error) {
	existing, err := s.bannerRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if existing == nil {
		return nil, apperror.ErrNotFound("BANNER")
	}

	// 필드별 업데이트
	if req.Title != nil {
		existing.Title = *req.Title
	}
	if req.ImageURL != nil {
		existing.ImageURL = *req.ImageURL
	}
	if req.LinkURL != nil {
		existing.LinkURL = *req.LinkURL
	}
	if req.LinkType != nil {
		existing.LinkType = entity.BannerLinkType(*req.LinkType)
	}
	if req.Position != nil {
		existing.Position = entity.BannerPosition(*req.Position)
	}
	if req.Priority != nil {
		existing.Priority = *req.Priority
	}
	if req.IsRolling != nil {
		existing.IsRolling = *req.IsRolling
	}
	if req.Platform != nil {
		existing.Platform = entity.BannerPlatform(*req.Platform)
	}
	if req.StartAt != nil {
		t, err := time.Parse(timeLayout, *req.StartAt)
		if err != nil {
			return nil, apperror.ErrValidation("start_at 형식이 잘못되었습니다", nil)
		}
		existing.StartAt = t
	}
	if req.EndAt != nil {
		t, err := time.Parse(timeLayout, *req.EndAt)
		if err != nil {
			return nil, apperror.ErrValidation("end_at 형식이 잘못되었습니다", nil)
		}
		existing.EndAt = t
	}
	if req.Status != nil {
		existing.Status = entity.BannerStatus(*req.Status)
	}

	updated, err := s.bannerRepo.Update(ctx, existing)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	_ = s.bannerCache.Invalidate(ctx, existing.GameID)
	return updated, nil
}

// Delete 는 배너를 삭제한다 (어드민).
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	existing, err := s.bannerRepo.FindByID(ctx, id)
	if err != nil {
		return apperror.ErrInternal(err)
	}
	if existing == nil {
		return apperror.ErrNotFound("BANNER")
	}

	if err := s.bannerRepo.Delete(ctx, id); err != nil {
		return apperror.ErrInternal(err)
	}

	_ = s.bannerCache.Invalidate(ctx, existing.GameID)
	return nil
}

// ListByGameID 는 게임별 전체 배너 목록을 조회한다 (어드민).
func (s *Service) ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Banner, error) {
	banners, err := s.bannerRepo.ListByGameID(ctx, gameID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return banners, nil
}

// ListActiveBanners 는 활성 배너를 조회한다 (클라이언트, 캐시 적용).
func (s *Service) ListActiveBanners(ctx context.Context, gameID uuid.UUID, platform string) ([]*entity.Banner, error) {
	// 1. 캐시 조회
	cached, err := s.bannerCache.Get(ctx, gameID, platform)
	if err != nil {
		s.logger.Warn().Err(err).Msg("배너 캐시 조회 실패, DB 폴백")
	}
	if cached != nil {
		return cached, nil
	}

	// 2. DB 조회
	banners, err := s.bannerRepo.ListActiveBanners(ctx, gameID, platform)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	// 3. 캐시 저장
	if err := s.bannerCache.Set(ctx, gameID, platform, banners); err != nil {
		s.logger.Warn().Err(err).Msg("배너 캐시 저장 실패")
	}

	return banners, nil
}

// RecordClick 은 배너 클릭을 기록한다.
func (s *Service) RecordClick(ctx context.Context, id uuid.UUID) error {
	if err := s.bannerRepo.IncrementClickCount(ctx, id); err != nil {
		return apperror.ErrInternal(err)
	}
	return nil
}

func defaultStr(val, def string) string {
	if val == "" {
		return def
	}
	return val
}
