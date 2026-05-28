package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// EventRepository 는 이벤트 데이터 접근 인터페이스이다.
type EventRepository interface {
	Create(ctx context.Context, event *entity.Event) (*entity.Event, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Event, error)
	Update(ctx context.Context, event *entity.Event) (*entity.Event, error)
	Delete(ctx context.Context, id uuid.UUID) error
	ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Event, error)
	ListActiveEvents(ctx context.Context, gameID uuid.UUID) ([]*entity.Event, error)
}

// EventParticipationRepository 는 이벤트 참여 데이터 접근 인터페이스이다.
type EventParticipationRepository interface {
	Create(ctx context.Context, p *entity.EventParticipation) (*entity.EventParticipation, error)
	FindByEventAndUser(ctx context.Context, eventID, userID uuid.UUID) (*entity.EventParticipation, error)
	UpdateRewarded(ctx context.Context, id uuid.UUID) error
	CountByEvent(ctx context.Context, eventID uuid.UUID) (int, error)
}
