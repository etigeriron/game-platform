package push

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/internal/domain/repository"
	"github.com/lagneid/game-platform/internal/infrastructure/push"
	"github.com/lagneid/game-platform/pkg/apperror"
)

const timeLayout = "2006-01-02T15:04:05Z07:00"

type Service struct {
	tokenRepo    repository.PushTokenRepository
	templateRepo repository.PushTemplateRepository
	scheduleRepo repository.PushScheduleRepository
	fcmSender    push.Sender
	apnsSender   push.Sender
	logger       zerolog.Logger
}

func NewService(
	tokenRepo repository.PushTokenRepository,
	templateRepo repository.PushTemplateRepository,
	scheduleRepo repository.PushScheduleRepository,
	fcmSender push.Sender,
	apnsSender push.Sender,
	logger zerolog.Logger,
) *Service {
	return &Service{
		tokenRepo:    tokenRepo,
		templateRepo: templateRepo,
		scheduleRepo: scheduleRepo,
		fcmSender:    fcmSender,
		apnsSender:   apnsSender,
		logger:       logger,
	}
}

// --- 토큰 관리 ---

// RegisterToken 은 푸시 토큰을 등록/갱신한다.
func (s *Service) RegisterToken(ctx context.Context, userID, gameID uuid.UUID, req *entity.RegisterPushTokenRequest) (*entity.PushToken, error) {
	token := &entity.PushToken{
		UserID:   userID,
		GameID:   gameID,
		Platform: req.Platform,
		Token:    req.Token,
	}

	result, err := s.tokenRepo.Upsert(ctx, token)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	s.logger.Info().
		Str("user_id", userID.String()).
		Str("platform", req.Platform).
		Msg("푸시 토큰 등록")
	return result, nil
}

// UnregisterToken 은 유저의 게임 푸시 토큰을 삭제한다.
func (s *Service) UnregisterToken(ctx context.Context, userID, gameID uuid.UUID) error {
	if err := s.tokenRepo.DeleteByUserAndGame(ctx, userID, gameID); err != nil {
		return apperror.ErrInternal(err)
	}
	return nil
}

// --- 즉시 발송 ---

// SendImmediate 는 푸시를 즉시 발송한다.
func (s *Service) SendImmediate(ctx context.Context, gameID uuid.UUID, req *entity.SendPushRequest) (*entity.PushSchedule, error) {
	// 대상 토큰 조회
	tokens, err := s.tokenRepo.FindActiveByGameID(ctx, gameID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	// 발송 기록 생성
	schedule := &entity.PushSchedule{
		GameID:      gameID,
		Title:       req.Title,
		Body:        req.Body,
		TargetType:  entity.PushTargetType(req.TargetType),
		TargetValue: req.TargetValue,
		ScheduledAt: time.Now(),
		Status:      entity.PushScheduleStatusSending,
	}
	created, err := s.scheduleRepo.Create(ctx, schedule)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	// 비동기 발송
	go s.sendToTokens(context.Background(), created.ID, tokens, req.Title, req.Body, req.Data)

	return created, nil
}

// ExecuteSchedule executes a pending push schedule by finding tokens and sending messages.
// This is called by the push scheduler worker.
func (s *Service) ExecuteSchedule(ctx context.Context, schedule *entity.PushSchedule) error {
	// 1. Mark as sending
	if err := s.scheduleRepo.UpdateStatus(ctx, schedule.ID, entity.PushScheduleStatusSending, nil); err != nil {
		return fmt.Errorf("schedule status update failed: %w", err)
	}

	// 2. Find active tokens for the game
	tokens, err := s.tokenRepo.FindActiveByGameID(ctx, schedule.GameID)
	if err != nil {
		// Mark as failed on error
		_ = s.scheduleRepo.UpdateStatus(ctx, schedule.ID, entity.PushScheduleStatusFailed, nil)
		return fmt.Errorf("token lookup failed: %w", err)
	}

	if len(tokens) == 0 {
		s.logger.Warn().
			Str("schedule_id", schedule.ID.String()).
			Msg("no active tokens for scheduled push")
		counts := &repository.PushSendCounts{
			TotalCount:   0,
			SuccessCount: 0,
			FailCount:    0,
			SentAt:       true,
		}
		_ = s.scheduleRepo.UpdateStatus(ctx, schedule.ID, entity.PushScheduleStatusSent, counts)
		return nil
	}

	// 3. Convert schedule data for sending
	data := make(map[string]interface{})
	if schedule.TargetValue != nil {
		if d, ok := schedule.TargetValue["data"]; ok {
			if m, ok := d.(map[string]interface{}); ok {
				data = m
			}
		}
	}

	// 4. Send to tokens (synchronous in worker context)
	s.sendToTokens(ctx, schedule.ID, tokens, schedule.Title, schedule.Body, data)

	s.logger.Info().
		Str("schedule_id", schedule.ID.String()).
		Int("token_count", len(tokens)).
		Msg("scheduled push executed")

	return nil
}

// sendToTokens 는 토큰 목록에 푸시를 발송하고 결과를 업데이트한다.
func (s *Service) sendToTokens(ctx context.Context, scheduleID uuid.UUID, tokens []*entity.PushToken, title, body string, data map[string]interface{}) {
	var successCount, failCount int64

	// data를 map[string]string으로 변환
	strData := make(map[string]string)
	for k, v := range data {
		strData[k] = fmt.Sprint(v)
	}

	for _, token := range tokens {
		msg := &push.Message{
			Token: token.Token,
			Title: title,
			Body:  body,
			Data:  strData,
		}

		var sender push.Sender
		if token.Platform == "ios" {
			sender = s.apnsSender
		} else {
			sender = s.fcmSender
		}

		if err := sender.Send(ctx, msg); err != nil {
			failCount++
			s.logger.Warn().Err(err).Str("token_id", token.ID.String()).Msg("푸시 발송 실패")
		} else {
			successCount++
		}
	}

	// 결과 업데이트
	status := entity.PushScheduleStatusSent
	if failCount > 0 && successCount == 0 {
		status = entity.PushScheduleStatusFailed
	}

	counts := &repository.PushSendCounts{
		TotalCount:   int64(len(tokens)),
		SuccessCount: successCount,
		FailCount:    failCount,
		SentAt:       true,
	}

	if err := s.scheduleRepo.UpdateStatus(ctx, scheduleID, status, counts); err != nil {
		s.logger.Error().Err(err).Msg("푸시 발송 결과 업데이트 실패")
	}
}

// --- 스케줄 푸시 ---

// CreateSchedule 은 예약 발송을 생성한다.
func (s *Service) CreateSchedule(ctx context.Context, gameID uuid.UUID, req *entity.CreatePushScheduleRequest) (*entity.PushSchedule, error) {
	scheduledAt, err := time.Parse(timeLayout, req.ScheduledAt)
	if err != nil {
		return nil, apperror.ErrValidation("scheduled_at 형식이 잘못되었습니다 (ISO 8601)", nil)
	}

	schedule := &entity.PushSchedule{
		GameID:      gameID,
		Title:       req.Title,
		Body:        req.Body,
		TargetType:  entity.PushTargetType(req.TargetType),
		TargetValue: req.TargetValue,
		ScheduledAt: scheduledAt,
	}

	if req.TemplateID != nil {
		tid, err := uuid.Parse(*req.TemplateID)
		if err != nil {
			return nil, apperror.ErrValidation("template_id 형식 오류", nil)
		}
		schedule.TemplateID = &tid
	}

	created, err := s.scheduleRepo.Create(ctx, schedule)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	s.logger.Info().Str("schedule_id", created.ID.String()).Msg("스케줄 푸시 생성")
	return created, nil
}

// GetSchedule 은 스케줄 상세를 조회한다.
func (s *Service) GetSchedule(ctx context.Context, id uuid.UUID) (*entity.PushSchedule, error) {
	schedule, err := s.scheduleRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if schedule == nil {
		return nil, apperror.ErrNotFound("PUSH_SCHEDULE")
	}
	return schedule, nil
}

// ListSchedules 는 게임의 스케줄 목록을 조회한다.
func (s *Service) ListSchedules(ctx context.Context, gameID uuid.UUID) ([]*entity.PushSchedule, error) {
	schedules, err := s.scheduleRepo.ListByGameID(ctx, gameID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return schedules, nil
}

// CancelSchedule 은 대기 중인 스케줄을 취소한다.
func (s *Service) CancelSchedule(ctx context.Context, id uuid.UUID) error {
	schedule, err := s.scheduleRepo.FindByID(ctx, id)
	if err != nil {
		return apperror.ErrInternal(err)
	}
	if schedule == nil {
		return apperror.ErrNotFound("PUSH_SCHEDULE")
	}
	if schedule.Status != entity.PushScheduleStatusPending {
		return apperror.ErrBadRequest("대기 중인 스케줄만 취소할 수 있습니다")
	}

	if err := s.scheduleRepo.UpdateStatus(ctx, id, entity.PushScheduleStatusCancelled, nil); err != nil {
		return apperror.ErrInternal(err)
	}
	return nil
}

// --- 템플릿 관리 ---

func (s *Service) CreateTemplate(ctx context.Context, gameID uuid.UUID, req *entity.CreatePushTemplateRequest) (*entity.PushTemplate, error) {
	t := &entity.PushTemplate{
		GameID: gameID,
		Name:   req.Name,
		Title:  req.Title,
		Body:   req.Body,
		Data:   req.Data,
	}

	created, err := s.templateRepo.Create(ctx, t)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return created, nil
}

func (s *Service) GetTemplate(ctx context.Context, id uuid.UUID) (*entity.PushTemplate, error) {
	t, err := s.templateRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if t == nil {
		return nil, apperror.ErrNotFound("PUSH_TEMPLATE")
	}
	return t, nil
}

func (s *Service) UpdateTemplate(ctx context.Context, id uuid.UUID, req *entity.UpdatePushTemplateRequest) (*entity.PushTemplate, error) {
	existing, err := s.templateRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if existing == nil {
		return nil, apperror.ErrNotFound("PUSH_TEMPLATE")
	}

	if req.Name != nil {
		existing.Name = *req.Name
	}
	if req.Title != nil {
		existing.Title = *req.Title
	}
	if req.Body != nil {
		existing.Body = *req.Body
	}
	if req.Data != nil {
		existing.Data = *req.Data
	}

	updated, err := s.templateRepo.Update(ctx, existing)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return updated, nil
}

func (s *Service) DeleteTemplate(ctx context.Context, id uuid.UUID) error {
	existing, err := s.templateRepo.FindByID(ctx, id)
	if err != nil {
		return apperror.ErrInternal(err)
	}
	if existing == nil {
		return apperror.ErrNotFound("PUSH_TEMPLATE")
	}
	if err := s.templateRepo.Delete(ctx, id); err != nil {
		return apperror.ErrInternal(err)
	}
	return nil
}

func (s *Service) ListTemplates(ctx context.Context, gameID uuid.UUID) ([]*entity.PushTemplate, error) {
	templates, err := s.templateRepo.ListByGameID(ctx, gameID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return templates, nil
}
