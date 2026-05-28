package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// BannerRepository 는 배너 데이터 접근 인터페이스이다.
type BannerRepository interface {
	// Create 는 배너를 생성한다.
	Create(ctx context.Context, banner *entity.Banner) (*entity.Banner, error)

	// FindByID 는 배너 ID로 조회한다.
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Banner, error)

	// Update 는 배너를 수정한다.
	Update(ctx context.Context, banner *entity.Banner) (*entity.Banner, error)

	// Delete 는 배너를 삭제한다.
	Delete(ctx context.Context, id uuid.UUID) error

	// ListByGameID 는 게임별 배너 목록을 조회한다 (어드민용, 모든 상태).
	ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Banner, error)

	// ListActiveBanners 는 게임의 활성 배너를 조회한다 (클라이언트용).
	ListActiveBanners(ctx context.Context, gameID uuid.UUID, platform string) ([]*entity.Banner, error)

	// IncrementClickCount 는 클릭 수를 1 증가시킨다.
	IncrementClickCount(ctx context.Context, id uuid.UUID) error
}
