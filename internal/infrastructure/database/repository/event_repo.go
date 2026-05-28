package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/lagneid/game-platform/ent"
	"github.com/lagneid/game-platform/ent/event"
	"github.com/lagneid/game-platform/ent/eventparticipation"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// EventRepo 는 ent 기반 이벤트 리포지토리 구현체이다.
type EventRepo struct {
	client *ent.Client
}

func NewEventRepo(client *ent.Client) *EventRepo {
	return &EventRepo{client: client}
}

func (r *EventRepo) Create(ctx context.Context, e *entity.Event) (*entity.Event, error) {
	create := r.client.Event.Create().
		SetGameID(e.GameID).
		SetTitle(e.Title).
		SetDescription(e.Description).
		SetEventType(event.EventType(string(e.EventType))).
		SetImageURL(e.ImageURL).
		SetRewards(e.Rewards).
		SetConditions(e.Conditions).
		SetStartAt(e.StartAt).
		SetEndAt(e.EndAt).
		SetStatus(event.Status(string(e.Status)))
	if e.MaxParticipants != nil {
		create.SetMaxParticipants(*e.MaxParticipants)
	}
	created, err := create.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("이벤트 생성 실패: %w", err)
	}
	return toEntityEvent(created), nil
}

func (r *EventRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.Event, error) {
	e, err := r.client.Event.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("이벤트 조회 실패: %w", err)
	}
	return toEntityEvent(e), nil
}

func (r *EventRepo) Update(ctx context.Context, e *entity.Event) (*entity.Event, error) {
	update := r.client.Event.UpdateOneID(e.ID).
		SetTitle(e.Title).
		SetDescription(e.Description).
		SetEventType(event.EventType(string(e.EventType))).
		SetImageURL(e.ImageURL).
		SetRewards(e.Rewards).
		SetConditions(e.Conditions).
		SetStartAt(e.StartAt).
		SetEndAt(e.EndAt).
		SetStatus(event.Status(string(e.Status)))
	if e.MaxParticipants != nil {
		update.SetMaxParticipants(*e.MaxParticipants)
	} else {
		update.ClearMaxParticipants()
	}
	updated, err := update.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("이벤트 수정 실패: %w", err)
	}
	return toEntityEvent(updated), nil
}

func (r *EventRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.client.Event.DeleteOneID(id).Exec(ctx)
}

func (r *EventRepo) ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Event, error) {
	events, err := r.client.Event.Query().
		Where(event.GameIDEQ(gameID)).
		Order(ent.Desc(event.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("이벤트 목록 조회 실패: %w", err)
	}
	return toEntityEvents(events), nil
}

func (r *EventRepo) ListActiveEvents(ctx context.Context, gameID uuid.UUID) ([]*entity.Event, error) {
	now := time.Now()
	events, err := r.client.Event.Query().
		Where(
			event.GameIDEQ(gameID),
			event.StatusEQ(event.StatusActive),
			event.StartAtLTE(now),
			event.EndAtGTE(now),
		).
		Order(ent.Desc(event.FieldStartAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("활성 이벤트 조회 실패: %w", err)
	}
	return toEntityEvents(events), nil
}

func toEntityEvent(e *ent.Event) *entity.Event {
	return &entity.Event{
		ID:              e.ID,
		GameID:          e.GameID,
		Title:           e.Title,
		Description:     e.Description,
		EventType:       entity.EventType(string(e.EventType)),
		ImageURL:        e.ImageURL,
		Rewards:         e.Rewards,
		Conditions:      e.Conditions,
		MaxParticipants: e.MaxParticipants,
		StartAt:         e.StartAt,
		EndAt:           e.EndAt,
		Status:          entity.EventStatus(string(e.Status)),
		CreatedAt:       e.CreatedAt,
		UpdatedAt:       e.UpdatedAt,
	}
}

func toEntityEvents(events []*ent.Event) []*entity.Event {
	result := make([]*entity.Event, len(events))
	for i, e := range events {
		result[i] = toEntityEvent(e)
	}
	return result
}

// EventParticipationRepo 는 이벤트 참여 리포지토리이다.
type EventParticipationRepo struct {
	client *ent.Client
}

func NewEventParticipationRepo(client *ent.Client) *EventParticipationRepo {
	return &EventParticipationRepo{client: client}
}

func (r *EventParticipationRepo) Create(ctx context.Context, p *entity.EventParticipation) (*entity.EventParticipation, error) {
	created, err := r.client.EventParticipation.Create().
		SetEventID(p.EventID).
		SetUserID(p.UserID).
		SetGameID(p.GameID).
		SetProgress(p.Progress).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("이벤트 참여 생성 실패: %w", err)
	}
	return toEntityParticipation(created), nil
}

func (r *EventParticipationRepo) FindByEventAndUser(ctx context.Context, eventID, userID uuid.UUID) (*entity.EventParticipation, error) {
	p, err := r.client.EventParticipation.Query().
		Where(
			eventparticipation.EventIDEQ(eventID),
			eventparticipation.UserIDEQ(userID),
		).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("이벤트 참여 조회 실패: %w", err)
	}
	return toEntityParticipation(p), nil
}

func (r *EventParticipationRepo) UpdateRewarded(ctx context.Context, id uuid.UUID) error {
	now := time.Now()
	return r.client.EventParticipation.UpdateOneID(id).
		SetRewarded(true).
		SetRewardedAt(now).
		Exec(ctx)
}

func (r *EventParticipationRepo) CountByEvent(ctx context.Context, eventID uuid.UUID) (int, error) {
	return r.client.EventParticipation.Query().
		Where(eventparticipation.EventIDEQ(eventID)).
		Count(ctx)
}

func toEntityParticipation(p *ent.EventParticipation) *entity.EventParticipation {
	return &entity.EventParticipation{
		ID:         p.ID,
		EventID:    p.EventID,
		UserID:     p.UserID,
		GameID:     p.GameID,
		Progress:   p.Progress,
		Rewarded:   p.Rewarded,
		RewardedAt: p.RewardedAt,
		CreatedAt:  p.CreatedAt,
		UpdatedAt:  p.UpdatedAt,
	}
}
