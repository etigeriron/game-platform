package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/lagneid/game-platform/ent"
	entpushschedule "github.com/lagneid/game-platform/ent/pushschedule"
	entpushtemplate "github.com/lagneid/game-platform/ent/pushtemplate"
	entpushtoken "github.com/lagneid/game-platform/ent/pushtoken"
	"github.com/lagneid/game-platform/internal/domain/entity"
	domainrepo "github.com/lagneid/game-platform/internal/domain/repository"
)

// --- PushTokenRepo ---

type PushTokenRepo struct {
	client *ent.Client
}

func NewPushTokenRepo(client *ent.Client) *PushTokenRepo {
	return &PushTokenRepo{client: client}
}

func (r *PushTokenRepo) Upsert(ctx context.Context, token *entity.PushToken) (*entity.PushToken, error) {
	// 같은 토큰이 이미 있으면 업데이트
	existing, err := r.client.PushToken.Query().
		Where(entpushtoken.TokenEQ(token.Token)).
		Only(ctx)

	if err != nil && !ent.IsNotFound(err) {
		return nil, fmt.Errorf("푸시 토큰 조회 실패: %w", err)
	}

	if existing != nil {
		updated, err := r.client.PushToken.UpdateOneID(existing.ID).
			SetUserID(token.UserID).
			SetGameID(token.GameID).
			SetPlatform(entpushtoken.Platform(token.Platform)).
			SetIsActive(true).
			Save(ctx)
		if err != nil {
			return nil, fmt.Errorf("푸시 토큰 업데이트 실패: %w", err)
		}
		return toEntityPushToken(updated), nil
	}

	created, err := r.client.PushToken.Create().
		SetUserID(token.UserID).
		SetGameID(token.GameID).
		SetPlatform(entpushtoken.Platform(token.Platform)).
		SetToken(token.Token).
		SetIsActive(true).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("푸시 토큰 생성 실패: %w", err)
	}
	return toEntityPushToken(created), nil
}

func (r *PushTokenRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.client.PushToken.DeleteOneID(id).Exec(ctx)
}

func (r *PushTokenRepo) DeleteByUserAndGame(ctx context.Context, userID, gameID uuid.UUID) error {
	_, err := r.client.PushToken.Delete().
		Where(
			entpushtoken.UserIDEQ(userID),
			entpushtoken.GameIDEQ(gameID),
		).Exec(ctx)
	return err
}

func (r *PushTokenRepo) FindByUserAndGame(ctx context.Context, userID, gameID uuid.UUID) ([]*entity.PushToken, error) {
	tokens, err := r.client.PushToken.Query().
		Where(
			entpushtoken.UserIDEQ(userID),
			entpushtoken.GameIDEQ(gameID),
			entpushtoken.IsActiveEQ(true),
		).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("푸시 토큰 조회 실패: %w", err)
	}
	return toEntityPushTokens(tokens), nil
}

func (r *PushTokenRepo) FindActiveByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.PushToken, error) {
	tokens, err := r.client.PushToken.Query().
		Where(
			entpushtoken.GameIDEQ(gameID),
			entpushtoken.IsActiveEQ(true),
		).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("활성 푸시 토큰 조회 실패: %w", err)
	}
	return toEntityPushTokens(tokens), nil
}

func toEntityPushToken(t *ent.PushToken) *entity.PushToken {
	return &entity.PushToken{
		ID:        t.ID,
		UserID:    t.UserID,
		GameID:    t.GameID,
		Platform:  string(t.Platform),
		Token:     t.Token,
		IsActive:  t.IsActive,
		CreatedAt: t.CreatedAt,
		UpdatedAt: t.UpdatedAt,
	}
}

func toEntityPushTokens(tokens []*ent.PushToken) []*entity.PushToken {
	result := make([]*entity.PushToken, len(tokens))
	for i, t := range tokens {
		result[i] = toEntityPushToken(t)
	}
	return result
}

// --- PushTemplateRepo ---

type PushTemplateRepo struct {
	client *ent.Client
}

func NewPushTemplateRepo(client *ent.Client) *PushTemplateRepo {
	return &PushTemplateRepo{client: client}
}

func (r *PushTemplateRepo) Create(ctx context.Context, t *entity.PushTemplate) (*entity.PushTemplate, error) {
	create := r.client.PushTemplate.Create().
		SetGameID(t.GameID).
		SetName(t.Name).
		SetTitle(t.Title).
		SetBody(t.Body)
	if t.Data != nil {
		create.SetData(t.Data)
	}
	created, err := create.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("푸시 템플릿 생성 실패: %w", err)
	}
	return toEntityPushTemplate(created), nil
}

func (r *PushTemplateRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.PushTemplate, error) {
	t, err := r.client.PushTemplate.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("푸시 템플릿 조회 실패: %w", err)
	}
	return toEntityPushTemplate(t), nil
}

func (r *PushTemplateRepo) Update(ctx context.Context, t *entity.PushTemplate) (*entity.PushTemplate, error) {
	update := r.client.PushTemplate.UpdateOneID(t.ID).
		SetName(t.Name).
		SetTitle(t.Title).
		SetBody(t.Body)
	if t.Data != nil {
		update.SetData(t.Data)
	} else {
		update.ClearData()
	}
	updated, err := update.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("푸시 템플릿 수정 실패: %w", err)
	}
	return toEntityPushTemplate(updated), nil
}

func (r *PushTemplateRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.client.PushTemplate.DeleteOneID(id).Exec(ctx)
}

func (r *PushTemplateRepo) ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.PushTemplate, error) {
	templates, err := r.client.PushTemplate.Query().
		Where(entpushtemplate.GameIDEQ(gameID)).
		Order(ent.Desc(entpushtemplate.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("푸시 템플릿 목록 조회 실패: %w", err)
	}
	result := make([]*entity.PushTemplate, len(templates))
	for i, t := range templates {
		result[i] = toEntityPushTemplate(t)
	}
	return result, nil
}

func toEntityPushTemplate(t *ent.PushTemplate) *entity.PushTemplate {
	return &entity.PushTemplate{
		ID:        t.ID,
		GameID:    t.GameID,
		Name:      t.Name,
		Title:     t.Title,
		Body:      t.Body,
		Data:      t.Data,
		CreatedAt: t.CreatedAt,
		UpdatedAt: t.UpdatedAt,
	}
}

// --- PushScheduleRepo ---

type PushScheduleRepo struct {
	client *ent.Client
}

func NewPushScheduleRepo(client *ent.Client) *PushScheduleRepo {
	return &PushScheduleRepo{client: client}
}

func (r *PushScheduleRepo) Create(ctx context.Context, s *entity.PushSchedule) (*entity.PushSchedule, error) {
	create := r.client.PushSchedule.Create().
		SetGameID(s.GameID).
		SetTitle(s.Title).
		SetBody(s.Body).
		SetTargetType(entpushschedule.TargetType(string(s.TargetType))).
		SetScheduledAt(s.ScheduledAt).
		SetStatus(entpushschedule.StatusPending)
	if s.TemplateID != nil {
		create.SetTemplateID(*s.TemplateID)
	}
	if s.TargetValue != nil {
		create.SetTargetValue(s.TargetValue)
	}
	created, err := create.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("스케줄 푸시 생성 실패: %w", err)
	}
	return toEntityPushSchedule(created), nil
}

func (r *PushScheduleRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.PushSchedule, error) {
	s, err := r.client.PushSchedule.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("스케줄 푸시 조회 실패: %w", err)
	}
	return toEntityPushSchedule(s), nil
}

func (r *PushScheduleRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status entity.PushScheduleStatus, counts *domainrepo.PushSendCounts) error {
	update := r.client.PushSchedule.UpdateOneID(id).
		SetStatus(entpushschedule.Status(string(status)))
	if counts != nil {
		update.SetTotalCount(counts.TotalCount).
			SetSuccessCount(counts.SuccessCount).
			SetFailCount(counts.FailCount)
		if counts.SentAt {
			now := time.Now()
			update.SetSentAt(now)
		}
	}
	return update.Exec(ctx)
}

func (r *PushScheduleRepo) ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.PushSchedule, error) {
	schedules, err := r.client.PushSchedule.Query().
		Where(entpushschedule.GameIDEQ(gameID)).
		Order(ent.Desc(entpushschedule.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("스케줄 푸시 목록 조회 실패: %w", err)
	}
	return toEntityPushSchedules(schedules), nil
}

func (r *PushScheduleRepo) FindPendingSchedules(ctx context.Context) ([]*entity.PushSchedule, error) {
	now := time.Now()
	schedules, err := r.client.PushSchedule.Query().
		Where(
			entpushschedule.StatusEQ(entpushschedule.StatusPending),
			entpushschedule.ScheduledAtLTE(now),
		).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("대기 중인 스케줄 조회 실패: %w", err)
	}
	return toEntityPushSchedules(schedules), nil
}

func toEntityPushSchedule(s *ent.PushSchedule) *entity.PushSchedule {
	return &entity.PushSchedule{
		ID:           s.ID,
		GameID:       s.GameID,
		TemplateID:   s.TemplateID,
		Title:        s.Title,
		Body:         s.Body,
		TargetType:   entity.PushTargetType(string(s.TargetType)),
		TargetValue:  s.TargetValue,
		ScheduledAt:  s.ScheduledAt,
		SentAt:       s.SentAt,
		Status:       entity.PushScheduleStatus(string(s.Status)),
		TotalCount:   s.TotalCount,
		SuccessCount: s.SuccessCount,
		FailCount:    s.FailCount,
		CreatedAt:    s.CreatedAt,
		UpdatedAt:    s.UpdatedAt,
	}
}

func toEntityPushSchedules(schedules []*ent.PushSchedule) []*entity.PushSchedule {
	result := make([]*entity.PushSchedule, len(schedules))
	for i, s := range schedules {
		result[i] = toEntityPushSchedule(s)
	}
	return result
}
