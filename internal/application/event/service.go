package event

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
	eventRepo         repository.EventRepository
	participationRepo repository.EventParticipationRepository
	logger            zerolog.Logger
}

func NewService(
	eventRepo repository.EventRepository,
	participationRepo repository.EventParticipationRepository,
	logger zerolog.Logger,
) *Service {
	return &Service{
		eventRepo:         eventRepo,
		participationRepo: participationRepo,
		logger:            logger,
	}
}

// Create 는 이벤트를 생성한다 (어드민).
func (s *Service) Create(ctx context.Context, gameID uuid.UUID, req *entity.CreateEventRequest) (*entity.Event, error) {
	startAt, err := time.Parse(timeLayout, req.StartAt)
	if err != nil {
		return nil, apperror.ErrValidation("start_at 형식이 잘못되었습니다 (ISO 8601)", nil)
	}
	endAt, err := time.Parse(timeLayout, req.EndAt)
	if err != nil {
		return nil, apperror.ErrValidation("end_at 형식이 잘못되었습니다 (ISO 8601)", nil)
	}

	eventType := "custom"
	if req.EventType != "" {
		eventType = req.EventType
	}

	e := &entity.Event{
		GameID:          gameID,
		Title:           req.Title,
		Description:     req.Description,
		EventType:       entity.EventType(eventType),
		ImageURL:        req.ImageURL,
		Rewards:         req.Rewards,
		Conditions:      req.Conditions,
		MaxParticipants: req.MaxParticipants,
		StartAt:         startAt,
		EndAt:           endAt,
		Status:          entity.EventStatusDraft,
	}

	created, err := s.eventRepo.Create(ctx, e)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	s.logger.Info().Str("event_id", created.ID.String()).Msg("이벤트 생성")
	return created, nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*entity.Event, error) {
	e, err := s.eventRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if e == nil {
		return nil, apperror.ErrNotFound("EVENT")
	}
	return e, nil
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, req *entity.UpdateEventRequest) (*entity.Event, error) {
	existing, err := s.eventRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if existing == nil {
		return nil, apperror.ErrNotFound("EVENT")
	}

	if req.Title != nil {
		existing.Title = *req.Title
	}
	if req.Description != nil {
		existing.Description = *req.Description
	}
	if req.EventType != nil {
		existing.EventType = entity.EventType(*req.EventType)
	}
	if req.ImageURL != nil {
		existing.ImageURL = *req.ImageURL
	}
	if req.Rewards != nil {
		existing.Rewards = *req.Rewards
	}
	if req.Conditions != nil {
		existing.Conditions = *req.Conditions
	}
	if req.MaxParticipants != nil {
		existing.MaxParticipants = req.MaxParticipants
	}
	if req.StartAt != nil {
		t, err := time.Parse(timeLayout, *req.StartAt)
		if err != nil {
			return nil, apperror.ErrValidation("start_at 형식 오류", nil)
		}
		existing.StartAt = t
	}
	if req.EndAt != nil {
		t, err := time.Parse(timeLayout, *req.EndAt)
		if err != nil {
			return nil, apperror.ErrValidation("end_at 형식 오류", nil)
		}
		existing.EndAt = t
	}
	if req.Status != nil {
		existing.Status = entity.EventStatus(*req.Status)
	}

	updated, err := s.eventRepo.Update(ctx, existing)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	existing, err := s.eventRepo.FindByID(ctx, id)
	if err != nil {
		return apperror.ErrInternal(err)
	}
	if existing == nil {
		return apperror.ErrNotFound("EVENT")
	}
	if err := s.eventRepo.Delete(ctx, id); err != nil {
		return apperror.ErrInternal(err)
	}
	return nil
}

func (s *Service) ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Event, error) {
	events, err := s.eventRepo.ListByGameID(ctx, gameID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return events, nil
}

func (s *Service) ListActiveEvents(ctx context.Context, gameID uuid.UUID) ([]*entity.Event, error) {
	events, err := s.eventRepo.ListActiveEvents(ctx, gameID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return events, nil
}

// Participate 는 이벤트에 참여한다 (클라이언트).
func (s *Service) Participate(ctx context.Context, eventID, userID, gameID uuid.UUID) (*entity.EventParticipation, error) {
	e, err := s.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if e == nil {
		return nil, apperror.ErrNotFound("EVENT")
	}
	if e.Status != entity.EventStatusActive {
		return nil, apperror.ErrBadRequest("활성화되지 않은 이벤트입니다")
	}

	// 중복 참여 체크
	existing, err := s.participationRepo.FindByEventAndUser(ctx, eventID, userID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if existing != nil {
		return nil, apperror.ErrConflict("EVENT_PARTICIPATION", "이미 참여한 이벤트입니다")
	}

	// 최대 참여자 수 체크
	if e.MaxParticipants != nil {
		count, err := s.participationRepo.CountByEvent(ctx, eventID)
		if err != nil {
			return nil, apperror.ErrInternal(err)
		}
		if count >= *e.MaxParticipants {
			return nil, apperror.ErrBadRequest("참여 인원이 초과되었습니다")
		}
	}

	p := &entity.EventParticipation{
		EventID: eventID,
		UserID:  userID,
		GameID:  gameID,
	}

	created, err := s.participationRepo.Create(ctx, p)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return created, nil
}

// ClaimReward 는 이벤트 보상을 수령한다 (클라이언트).
func (s *Service) ClaimReward(ctx context.Context, eventID, userID uuid.UUID) error {
	p, err := s.participationRepo.FindByEventAndUser(ctx, eventID, userID)
	if err != nil {
		return apperror.ErrInternal(err)
	}
	if p == nil {
		return apperror.ErrBadRequest("이벤트에 참여하지 않았습니다")
	}
	if p.Rewarded {
		return apperror.ErrConflict("REWARD", "이미 보상을 수령했습니다")
	}

	if err := s.participationRepo.UpdateRewarded(ctx, p.ID); err != nil {
		return apperror.ErrInternal(err)
	}
	return nil
}
