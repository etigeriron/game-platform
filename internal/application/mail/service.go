package mail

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
	mailRepo    repository.MailRepository
	receiptRepo repository.MailReceiptRepository
	logger      zerolog.Logger
}

func NewService(
	mailRepo repository.MailRepository,
	receiptRepo repository.MailReceiptRepository,
	logger zerolog.Logger,
) *Service {
	return &Service{
		mailRepo:    mailRepo,
		receiptRepo: receiptRepo,
		logger:      logger,
	}
}

// SendMail 은 우편을 발송한다 (어드민).
func (s *Service) SendMail(ctx context.Context, gameID uuid.UUID, req *entity.SendMailRequest) (*entity.Mail, error) {
	senderType := "admin"
	if req.SenderType != "" {
		senderType = req.SenderType
	}

	var expiresAt *time.Time
	if req.ExpiresAt != nil {
		t, err := time.Parse(timeLayout, *req.ExpiresAt)
		if err != nil {
			return nil, apperror.ErrValidation("expires_at 형식이 잘못되었습니다 (ISO 8601)", nil)
		}
		expiresAt = &t
	}

	mail := &entity.Mail{
		GameID:      gameID,
		SenderType:  entity.MailSenderType(senderType),
		TargetType:  entity.MailTargetType(req.TargetType),
		TargetValue: req.TargetValue,
		Title:       req.Title,
		Body:        req.Body,
		Attachments: req.Attachments,
		ExpiresAt:   expiresAt,
	}

	created, err := s.mailRepo.Create(ctx, mail)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	// target_type=user 인 경우 각 유저에게 receipt 생성
	if req.TargetType == "user" && req.TargetValue != nil {
		if userIDs, ok := req.TargetValue["user_ids"].([]interface{}); ok {
			receipts := make([]*entity.MailReceipt, 0, len(userIDs))
			for _, uid := range userIDs {
				uidStr, ok := uid.(string)
				if !ok {
					continue
				}
				userUUID, err := uuid.Parse(uidStr)
				if err != nil {
					continue
				}
				receipts = append(receipts, &entity.MailReceipt{
					MailID: created.ID,
					UserID: userUUID,
				})
			}
			if len(receipts) > 0 {
				if err := s.receiptRepo.CreateBatch(ctx, receipts); err != nil {
					s.logger.Error().Err(err).Msg("우편 수신 이력 일괄 생성 실패")
				}
			}
		}
	}

	s.logger.Info().
		Str("mail_id", created.ID.String()).
		Str("target_type", req.TargetType).
		Msg("우편 발송")

	return created, nil
}

// ListMailbox 는 유저의 수신함을 조회한다 (클라이언트).
func (s *Service) ListMailbox(ctx context.Context, userID, gameID uuid.UUID) ([]*entity.MailWithReceipt, error) {
	mails, err := s.receiptRepo.ListByUser(ctx, userID, gameID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return mails, nil
}

// ReadMail 은 우편을 읽음 처리한다 (클라이언트).
func (s *Service) ReadMail(ctx context.Context, mailID, userID, gameID uuid.UUID) error {
	mail, err := s.mailRepo.FindByID(ctx, mailID)
	if err != nil {
		return apperror.ErrInternal(err)
	}
	if mail == nil {
		return apperror.ErrNotFound("MAIL")
	}

	if mail.GameID != gameID {
		return apperror.ErrNotFound("MAIL")
	}

	receipt, err := s.receiptRepo.FindByMailAndUser(ctx, mailID, userID)
	if err != nil {
		return apperror.ErrInternal(err)
	}
	if receipt == nil {
		if mail.TargetType == entity.MailTargetAll {
			newReceipt := &entity.MailReceipt{MailID: mailID, UserID: userID}
			receipt, err = s.receiptRepo.Create(ctx, newReceipt)
			if err != nil {
				return apperror.ErrInternal(err)
			}
		} else {
			return apperror.ErrNotFound("MAIL_RECEIPT")
		}
	}

	if receipt.ReadAt != nil {
		return nil
	}

	if err := s.receiptRepo.MarkRead(ctx, receipt.ID); err != nil {
		return apperror.ErrInternal(err)
	}
	return nil
}

// ClaimMail 은 우편의 첨부 보상을 수령한다 (클라이언트).
func (s *Service) ClaimMail(ctx context.Context, mailID, userID, gameID uuid.UUID) (*entity.Mail, error) {
	mail, err := s.mailRepo.FindByID(ctx, mailID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if mail == nil {
		return nil, apperror.ErrNotFound("MAIL")
	}

	if mail.GameID != gameID {
		return nil, apperror.ErrNotFound("MAIL")
	}

	if mail.ExpiresAt != nil && mail.ExpiresAt.Before(time.Now()) {
		return nil, apperror.ErrBadRequest("만료된 우편입니다")
	}

	receipt, err := s.receiptRepo.FindByMailAndUser(ctx, mailID, userID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if receipt == nil {
		if mail.TargetType == entity.MailTargetAll {
			newReceipt := &entity.MailReceipt{MailID: mailID, UserID: userID}
			receipt, err = s.receiptRepo.Create(ctx, newReceipt)
			if err != nil {
				return nil, apperror.ErrInternal(err)
			}
		} else {
			return nil, apperror.ErrNotFound("MAIL_RECEIPT")
		}
	}

	if receipt.ClaimedAt != nil {
		return nil, apperror.ErrConflict("MAIL_CLAIM", "이미 보상을 수령했습니다")
	}

	if receipt.ReadAt == nil {
		_ = s.receiptRepo.MarkRead(ctx, receipt.ID)
	}

	if err := s.receiptRepo.MarkClaimed(ctx, receipt.ID); err != nil {
		return nil, apperror.ErrInternal(err)
	}

	s.logger.Info().
		Str("mail_id", mailID.String()).
		Str("user_id", userID.String()).
		Msg("우편 보상 수령")

	return mail, nil
}

// ListByGameID 는 게임의 전체 우편 목록을 조회한다 (어드민).
func (s *Service) ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Mail, error) {
	mails, err := s.mailRepo.ListByGameID(ctx, gameID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return mails, nil
}

// GetByID 는 우편을 상세 조회한다 (어드민).
func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*entity.Mail, error) {
	mail, err := s.mailRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if mail == nil {
		return nil, apperror.ErrNotFound("MAIL")
	}
	return mail, nil
}
