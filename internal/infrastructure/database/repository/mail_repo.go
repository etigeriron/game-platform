package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/lagneid/game-platform/ent"
	entmail "github.com/lagneid/game-platform/ent/mail"
	entmailreceipt "github.com/lagneid/game-platform/ent/mailreceipt"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// MailRepo 는 ent 기반 우편 리포지토리 구현체이다.
type MailRepo struct {
	client *ent.Client
}

func NewMailRepo(client *ent.Client) *MailRepo {
	return &MailRepo{client: client}
}

func (r *MailRepo) Create(ctx context.Context, m *entity.Mail) (*entity.Mail, error) {
	create := r.client.Mail.Create().
		SetGameID(m.GameID).
		SetSenderType(entmail.SenderType(string(m.SenderType))).
		SetTargetType(entmail.TargetType(string(m.TargetType))).
		SetTitle(m.Title).
		SetBody(m.Body)
	if m.TargetValue != nil {
		create.SetTargetValue(m.TargetValue)
	}
	if m.Attachments != nil {
		create.SetAttachments(m.Attachments)
	}
	if m.ExpiresAt != nil {
		create.SetExpiresAt(*m.ExpiresAt)
	}
	created, err := create.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("우편 생성 실패: %w", err)
	}
	return toEntityMail(created), nil
}

func (r *MailRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.Mail, error) {
	m, err := r.client.Mail.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("우편 조회 실패: %w", err)
	}
	return toEntityMail(m), nil
}

func (r *MailRepo) ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Mail, error) {
	mails, err := r.client.Mail.Query().
		Where(entmail.GameIDEQ(gameID)).
		Order(ent.Desc(entmail.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("우편 목록 조회 실패: %w", err)
	}
	return toEntityMails(mails), nil
}

func (r *MailRepo) DeleteExpired(ctx context.Context, gameID uuid.UUID) (int, error) {
	now := time.Now()
	count, err := r.client.Mail.Delete().
		Where(
			entmail.GameIDEQ(gameID),
			entmail.ExpiresAtNotNil(),
			entmail.ExpiresAtLT(now),
		).Exec(ctx)
	if err != nil {
		return 0, fmt.Errorf("만료 우편 삭제 실패: %w", err)
	}
	return count, nil
}

func toEntityMail(m *ent.Mail) *entity.Mail {
	return &entity.Mail{
		ID:          m.ID,
		GameID:      m.GameID,
		SenderType:  entity.MailSenderType(string(m.SenderType)),
		TargetType:  entity.MailTargetType(string(m.TargetType)),
		TargetValue: m.TargetValue,
		Title:       m.Title,
		Body:        m.Body,
		Attachments: m.Attachments,
		ExpiresAt:   m.ExpiresAt,
		CreatedAt:   m.CreatedAt,
	}
}

func toEntityMails(mails []*ent.Mail) []*entity.Mail {
	result := make([]*entity.Mail, len(mails))
	for i, m := range mails {
		result[i] = toEntityMail(m)
	}
	return result
}

// MailReceiptRepo 는 우편 수신 이력 리포지토리이다.
type MailReceiptRepo struct {
	client *ent.Client
}

func NewMailReceiptRepo(client *ent.Client) *MailReceiptRepo {
	return &MailReceiptRepo{client: client}
}

func (r *MailReceiptRepo) Create(ctx context.Context, rc *entity.MailReceipt) (*entity.MailReceipt, error) {
	created, err := r.client.MailReceipt.Create().
		SetMailID(rc.MailID).
		SetUserID(rc.UserID).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("우편 수신 이력 생성 실패: %w", err)
	}
	return toEntityMailReceipt(created), nil
}

func (r *MailReceiptRepo) FindByMailAndUser(ctx context.Context, mailID, userID uuid.UUID) (*entity.MailReceipt, error) {
	rc, err := r.client.MailReceipt.Query().
		Where(
			entmailreceipt.MailIDEQ(mailID),
			entmailreceipt.UserIDEQ(userID),
		).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("우편 수신 이력 조회 실패: %w", err)
	}
	return toEntityMailReceipt(rc), nil
}

func (r *MailReceiptRepo) ListByUser(ctx context.Context, userID, gameID uuid.UUID) ([]*entity.MailWithReceipt, error) {
	now := time.Now()

	// 전체 우편 (target_type=all) 조회 - 만료 안 된 것만
	allMails, err := r.client.Mail.Query().
		Where(
			entmail.GameIDEQ(gameID),
			entmail.TargetTypeEQ(entmail.TargetTypeAll),
			entmail.Or(
				entmail.ExpiresAtIsNil(),
				entmail.ExpiresAtGTE(now),
			),
		).
		Order(ent.Desc(entmail.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("전체 우편 조회 실패: %w", err)
	}

	// 개인 우편 (receipt가 있는 것) 조회
	personalReceipts, err := r.client.MailReceipt.Query().
		Where(entmailreceipt.UserIDEQ(userID)).
		WithMail().
		Order(ent.Desc(entmailreceipt.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("개인 우편 조회 실패: %w", err)
	}

	result := make([]*entity.MailWithReceipt, 0)

	// 전체 우편의 receipt를 한 번의 쿼리로 조회
	allMailIDs := make([]uuid.UUID, len(allMails))
	for i, m := range allMails {
		allMailIDs[i] = m.ID
	}
	receiptMap := make(map[uuid.UUID]*ent.MailReceipt)
	if len(allMailIDs) > 0 {
		receipts, err := r.client.MailReceipt.Query().
			Where(
				entmailreceipt.MailIDIn(allMailIDs...),
				entmailreceipt.UserIDEQ(userID),
			).All(ctx)
		if err != nil {
			return nil, fmt.Errorf("전체 우편 receipt 조회 실패: %w", err)
		}
		for _, rc := range receipts {
			receiptMap[rc.MailID] = rc
		}
	}

	// 전체 우편 처리
	for _, m := range allMails {
		mEntity := toEntityMail(m)
		item := &entity.MailWithReceipt{Mail: *mEntity}
		if rc, ok := receiptMap[m.ID]; ok {
			item.ReadAt = rc.ReadAt
			item.ClaimedAt = rc.ClaimedAt
		}
		result = append(result, item)
	}

	// 개인 우편 처리 (target_type != all)
	for _, rc := range personalReceipts {
		if rc.Edges.Mail == nil {
			continue
		}
		mail := rc.Edges.Mail
		if entity.MailTargetType(string(mail.TargetType)) == entity.MailTargetAll {
			continue
		}
		if mail.GameID != gameID {
			continue
		}
		if mail.ExpiresAt != nil && mail.ExpiresAt.Before(now) {
			continue
		}
		mEntity := toEntityMail(mail)
		item := &entity.MailWithReceipt{
			Mail:      *mEntity,
			ReadAt:    rc.ReadAt,
			ClaimedAt: rc.ClaimedAt,
		}
		result = append(result, item)
	}

	return result, nil
}

func (r *MailReceiptRepo) MarkRead(ctx context.Context, id uuid.UUID) error {
	now := time.Now()
	return r.client.MailReceipt.UpdateOneID(id).
		SetReadAt(now).
		Exec(ctx)
}

func (r *MailReceiptRepo) MarkClaimed(ctx context.Context, id uuid.UUID) error {
	now := time.Now()
	return r.client.MailReceipt.UpdateOneID(id).
		SetClaimedAt(now).
		Exec(ctx)
}

func (r *MailReceiptRepo) CreateBatch(ctx context.Context, receipts []*entity.MailReceipt) error {
	bulk := make([]*ent.MailReceiptCreate, len(receipts))
	for i, rc := range receipts {
		bulk[i] = r.client.MailReceipt.Create().
			SetMailID(rc.MailID).
			SetUserID(rc.UserID)
	}
	_, err := r.client.MailReceipt.CreateBulk(bulk...).Save(ctx)
	if err != nil {
		return fmt.Errorf("우편 수신 이력 일괄 생성 실패: %w", err)
	}
	return nil
}

func toEntityMailReceipt(rc *ent.MailReceipt) *entity.MailReceipt {
	return &entity.MailReceipt{
		ID:        rc.ID,
		MailID:    rc.MailID,
		UserID:    rc.UserID,
		ReadAt:    rc.ReadAt,
		ClaimedAt: rc.ClaimedAt,
		CreatedAt: rc.CreatedAt,
	}
}
