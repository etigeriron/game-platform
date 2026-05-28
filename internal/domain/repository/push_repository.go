package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// PushTokenRepository 는 푸시 토큰 데이터 접근 인터페이스이다.
type PushTokenRepository interface {
	Upsert(ctx context.Context, token *entity.PushToken) (*entity.PushToken, error)
	Delete(ctx context.Context, id uuid.UUID) error
	DeleteByUserAndGame(ctx context.Context, userID, gameID uuid.UUID) error
	FindByUserAndGame(ctx context.Context, userID, gameID uuid.UUID) ([]*entity.PushToken, error)
	FindActiveByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.PushToken, error)
}

// PushTemplateRepository 는 푸시 템플릿 데이터 접근 인터페이스이다.
type PushTemplateRepository interface {
	Create(ctx context.Context, t *entity.PushTemplate) (*entity.PushTemplate, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entity.PushTemplate, error)
	Update(ctx context.Context, t *entity.PushTemplate) (*entity.PushTemplate, error)
	Delete(ctx context.Context, id uuid.UUID) error
	ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.PushTemplate, error)
}

// PushScheduleRepository 는 스케줄 푸시 데이터 접근 인터페이스이다.
type PushScheduleRepository interface {
	Create(ctx context.Context, s *entity.PushSchedule) (*entity.PushSchedule, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entity.PushSchedule, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status entity.PushScheduleStatus, counts *PushSendCounts) error
	ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.PushSchedule, error)
	FindPendingSchedules(ctx context.Context) ([]*entity.PushSchedule, error)
}

// PushSendCounts 는 푸시 발송 결과 카운트이다.
type PushSendCounts struct {
	TotalCount   int64
	SuccessCount int64
	FailCount    int64
	SentAt       bool
}
