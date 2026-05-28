package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/lagneid/game-platform/ent"
	"github.com/lagneid/game-platform/ent/banner"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// BannerRepo 는 ent 기반 배너 리포지토리 구현체이다.
type BannerRepo struct {
	client *ent.Client
}

// NewBannerRepo 는 BannerRepo를 생성한다.
func NewBannerRepo(client *ent.Client) *BannerRepo {
	return &BannerRepo{client: client}
}

// Create 는 배너를 생성한다.
func (r *BannerRepo) Create(ctx context.Context, b *entity.Banner) (*entity.Banner, error) {
	created, err := r.client.Banner.Create().
		SetGameID(b.GameID).
		SetTitle(b.Title).
		SetImageURL(b.ImageURL).
		SetLinkURL(b.LinkURL).
		SetLinkType(banner.LinkType(string(b.LinkType))).
		SetPosition(banner.Position(string(b.Position))).
		SetPriority(b.Priority).
		SetIsRolling(b.IsRolling).
		SetPlatform(banner.Platform(string(b.Platform))).
		SetStartAt(b.StartAt).
		SetEndAt(b.EndAt).
		SetStatus(banner.Status(string(b.Status))).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("배너 생성 실패: %w", err)
	}
	return toEntityBanner(created), nil
}

// FindByID 는 배너 ID로 조회한다.
func (r *BannerRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.Banner, error) {
	b, err := r.client.Banner.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("배너 조회 실패: %w", err)
	}
	return toEntityBanner(b), nil
}

// Update 는 배너를 수정한다.
func (r *BannerRepo) Update(ctx context.Context, b *entity.Banner) (*entity.Banner, error) {
	update := r.client.Banner.UpdateOneID(b.ID).
		SetTitle(b.Title).
		SetImageURL(b.ImageURL).
		SetLinkURL(b.LinkURL).
		SetLinkType(banner.LinkType(string(b.LinkType))).
		SetPosition(banner.Position(string(b.Position))).
		SetPriority(b.Priority).
		SetIsRolling(b.IsRolling).
		SetPlatform(banner.Platform(string(b.Platform))).
		SetStartAt(b.StartAt).
		SetEndAt(b.EndAt).
		SetStatus(banner.Status(string(b.Status)))

	updated, err := update.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("배너 수정 실패: %w", err)
	}
	return toEntityBanner(updated), nil
}

// Delete 는 배너를 삭제한다.
func (r *BannerRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.client.Banner.DeleteOneID(id).Exec(ctx)
}

// ListByGameID 는 게임별 배너 목록을 조회한다 (어드민용).
func (r *BannerRepo) ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Banner, error) {
	banners, err := r.client.Banner.Query().
		Where(banner.GameIDEQ(gameID)).
		Order(ent.Desc(banner.FieldPriority), ent.Desc(banner.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("배너 목록 조회 실패: %w", err)
	}

	result := make([]*entity.Banner, len(banners))
	for i, b := range banners {
		result[i] = toEntityBanner(b)
	}
	return result, nil
}

// ListActiveBanners 는 현재 활성 배너를 조회한다 (클라이언트용).
func (r *BannerRepo) ListActiveBanners(ctx context.Context, gameID uuid.UUID, platform string) ([]*entity.Banner, error) {
	now := time.Now()
	query := r.client.Banner.Query().
		Where(
			banner.GameIDEQ(gameID),
			banner.StatusEQ(banner.StatusActive),
			banner.StartAtLTE(now),
			banner.EndAtGTE(now),
		)

	// 플랫폼 필터 (all 또는 특정 플랫폼)
	if platform != "" && platform != "all" {
		query = query.Where(
			banner.Or(
				banner.PlatformEQ(banner.PlatformAll),
				banner.PlatformEQ(banner.Platform(platform)),
			),
		)
	}

	banners, err := query.
		Order(ent.Desc(banner.FieldPriority), ent.Asc(banner.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("활성 배너 조회 실패: %w", err)
	}

	result := make([]*entity.Banner, len(banners))
	for i, b := range banners {
		result[i] = toEntityBanner(b)
	}
	return result, nil
}

// IncrementClickCount 는 클릭 수를 1 증가시킨다.
func (r *BannerRepo) IncrementClickCount(ctx context.Context, id uuid.UUID) error {
	return r.client.Banner.UpdateOneID(id).
		AddClickCount(1).
		Exec(ctx)
}

func toEntityBanner(b *ent.Banner) *entity.Banner {
	return &entity.Banner{
		ID:         b.ID,
		GameID:     b.GameID,
		Title:      b.Title,
		ImageURL:   b.ImageURL,
		LinkURL:    b.LinkURL,
		LinkType:   entity.BannerLinkType(string(b.LinkType)),
		Position:   entity.BannerPosition(string(b.Position)),
		Priority:   b.Priority,
		IsRolling:  b.IsRolling,
		Platform:   entity.BannerPlatform(string(b.Platform)),
		StartAt:    b.StartAt,
		EndAt:      b.EndAt,
		Status:     entity.BannerStatus(string(b.Status)),
		ClickCount: b.ClickCount,
		CreatedAt:  b.CreatedAt,
		UpdatedAt:  b.UpdatedAt,
	}
}
