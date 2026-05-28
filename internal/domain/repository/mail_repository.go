package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// MailRepository 는 우편 데이터 접근 인터페이스이다.
type MailRepository interface {
	Create(ctx context.Context, mail *entity.Mail) (*entity.Mail, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Mail, error)
	ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Mail, error)
	DeleteExpired(ctx context.Context, gameID uuid.UUID) (int, error)
}

// MailReceiptRepository 는 우편 수신 이력 접근 인터페이스이다.
type MailReceiptRepository interface {
	Create(ctx context.Context, receipt *entity.MailReceipt) (*entity.MailReceipt, error)
	FindByMailAndUser(ctx context.Context, mailID, userID uuid.UUID) (*entity.MailReceipt, error)
	ListByUser(ctx context.Context, userID, gameID uuid.UUID) ([]*entity.MailWithReceipt, error)
	MarkRead(ctx context.Context, id uuid.UUID) error
	MarkClaimed(ctx context.Context, id uuid.UUID) error
	CreateBatch(ctx context.Context, receipts []*entity.MailReceipt) error
}
