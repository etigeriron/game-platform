package push

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/internal/domain/repository"
	mockrepo "github.com/lagneid/game-platform/internal/testutil/mock"
)

func newTestPushService() (
	*Service,
	*mockrepo.MockPushTokenRepository,
	*mockrepo.MockPushTemplateRepository,
	*mockrepo.MockPushScheduleRepository,
	*mockrepo.MockSender,
	*mockrepo.MockSender,
) {
	tokenRepo := new(mockrepo.MockPushTokenRepository)
	templateRepo := new(mockrepo.MockPushTemplateRepository)
	scheduleRepo := new(mockrepo.MockPushScheduleRepository)
	fcmSender := new(mockrepo.MockSender)
	apnsSender := new(mockrepo.MockSender)

	logger := zerolog.Nop()
	svc := NewService(tokenRepo, templateRepo, scheduleRepo, fcmSender, apnsSender, logger)

	return svc, tokenRepo, templateRepo, scheduleRepo, fcmSender, apnsSender
}

// --- RegisterToken Tests ---

func TestRegisterToken_Success(t *testing.T) {
	svc, tokenRepo, _, _, _, _ := newTestPushService()
	ctx := context.Background()

	userID := uuid.New()
	gameID := uuid.New()
	req := &entity.RegisterPushTokenRequest{Platform: "android", Token: "fcm-token-123"}

	resultToken := &entity.PushToken{
		ID:       uuid.New(),
		UserID:   userID,
		GameID:   gameID,
		Platform: "android",
		Token:    "fcm-token-123",
	}
	tokenRepo.On("Upsert", ctx, mock.AnythingOfType("*entity.PushToken")).Return(resultToken, nil)

	result, err := svc.RegisterToken(ctx, userID, gameID, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "fcm-token-123", result.Token)
	tokenRepo.AssertExpectations(t)
}

func TestRegisterToken_RepoError(t *testing.T) {
	svc, tokenRepo, _, _, _, _ := newTestPushService()
	ctx := context.Background()

	tokenRepo.On("Upsert", ctx, mock.Anything).Return(nil, errors.New("db error"))

	req := &entity.RegisterPushTokenRequest{Platform: "ios", Token: "token"}
	result, err := svc.RegisterToken(ctx, uuid.New(), uuid.New(), req)

	assert.Error(t, err)
	assert.Nil(t, result)
}

// --- UnregisterToken Tests ---

func TestUnregisterToken_Success(t *testing.T) {
	svc, tokenRepo, _, _, _, _ := newTestPushService()
	ctx := context.Background()

	userID := uuid.New()
	gameID := uuid.New()
	tokenRepo.On("DeleteByUserAndGame", ctx, userID, gameID).Return(nil)

	err := svc.UnregisterToken(ctx, userID, gameID)

	assert.NoError(t, err)
}

// --- ExecuteSchedule Tests ---

func TestExecuteSchedule_Success(t *testing.T) {
	svc, tokenRepo, _, scheduleRepo, fcmSender, apnsSender := newTestPushService()
	ctx := context.Background()

	gameID := uuid.New()
	scheduleID := uuid.New()
	schedule := &entity.PushSchedule{
		ID:          scheduleID,
		GameID:      gameID,
		Title:       "Test Push",
		Body:        "Hello World",
		TargetType:  entity.PushTargetAll,
		ScheduledAt: time.Now().Add(-1 * time.Minute),
		Status:      entity.PushScheduleStatusPending,
	}

	tokens := []*entity.PushToken{
		{ID: uuid.New(), UserID: uuid.New(), GameID: gameID, Platform: "android", Token: "fcm-1"},
		{ID: uuid.New(), UserID: uuid.New(), GameID: gameID, Platform: "ios", Token: "apns-1"},
	}

	scheduleRepo.On("UpdateStatus", ctx, scheduleID, entity.PushScheduleStatusSending, (*repository.PushSendCounts)(nil)).Return(nil)
	tokenRepo.On("FindActiveByGameID", ctx, gameID).Return(tokens, nil)
	fcmSender.On("Send", ctx, mock.AnythingOfType("*push.Message")).Return(nil)
	apnsSender.On("Send", ctx, mock.AnythingOfType("*push.Message")).Return(nil)
	scheduleRepo.On("UpdateStatus", ctx, scheduleID, entity.PushScheduleStatusSent, mock.AnythingOfType("*repository.PushSendCounts")).Return(nil)

	err := svc.ExecuteSchedule(ctx, schedule)

	assert.NoError(t, err)
	scheduleRepo.AssertExpectations(t)
	fcmSender.AssertExpectations(t)
	apnsSender.AssertExpectations(t)
}

func TestExecuteSchedule_NoTokens(t *testing.T) {
	svc, tokenRepo, _, scheduleRepo, _, _ := newTestPushService()
	ctx := context.Background()

	scheduleID := uuid.New()
	schedule := &entity.PushSchedule{
		ID:     scheduleID,
		GameID: uuid.New(),
		Title:  "Test",
		Body:   "Body",
		Status: entity.PushScheduleStatusPending,
	}

	scheduleRepo.On("UpdateStatus", ctx, scheduleID, entity.PushScheduleStatusSending, (*repository.PushSendCounts)(nil)).Return(nil)
	tokenRepo.On("FindActiveByGameID", ctx, schedule.GameID).Return([]*entity.PushToken{}, nil)
	scheduleRepo.On("UpdateStatus", ctx, scheduleID, entity.PushScheduleStatusSent, mock.AnythingOfType("*repository.PushSendCounts")).Return(nil)

	err := svc.ExecuteSchedule(ctx, schedule)

	assert.NoError(t, err)
}

func TestExecuteSchedule_TokenLookupError(t *testing.T) {
	svc, tokenRepo, _, scheduleRepo, _, _ := newTestPushService()
	ctx := context.Background()

	scheduleID := uuid.New()
	schedule := &entity.PushSchedule{
		ID:     scheduleID,
		GameID: uuid.New(),
		Title:  "Test",
		Body:   "Body",
		Status: entity.PushScheduleStatusPending,
	}

	scheduleRepo.On("UpdateStatus", ctx, scheduleID, entity.PushScheduleStatusSending, (*repository.PushSendCounts)(nil)).Return(nil)
	tokenRepo.On("FindActiveByGameID", ctx, schedule.GameID).Return(nil, errors.New("db error"))
	scheduleRepo.On("UpdateStatus", ctx, scheduleID, entity.PushScheduleStatusFailed, (*repository.PushSendCounts)(nil)).Return(nil)

	err := svc.ExecuteSchedule(ctx, schedule)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "token lookup failed")
}

// --- CancelSchedule Tests ---

func TestCancelSchedule_Success(t *testing.T) {
	svc, _, _, scheduleRepo, _, _ := newTestPushService()
	ctx := context.Background()

	scheduleID := uuid.New()
	schedule := &entity.PushSchedule{ID: scheduleID, Status: entity.PushScheduleStatusPending}

	scheduleRepo.On("FindByID", ctx, scheduleID).Return(schedule, nil)
	scheduleRepo.On("UpdateStatus", ctx, scheduleID, entity.PushScheduleStatusCancelled, (*repository.PushSendCounts)(nil)).Return(nil)

	err := svc.CancelSchedule(ctx, scheduleID)

	assert.NoError(t, err)
}

func TestCancelSchedule_NotPending(t *testing.T) {
	svc, _, _, scheduleRepo, _, _ := newTestPushService()
	ctx := context.Background()

	scheduleID := uuid.New()
	schedule := &entity.PushSchedule{ID: scheduleID, Status: entity.PushScheduleStatusSent}

	scheduleRepo.On("FindByID", ctx, scheduleID).Return(schedule, nil)

	err := svc.CancelSchedule(ctx, scheduleID)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "대기 중인 스케줄만 취소할 수 있습니다")
}

func TestCancelSchedule_NotFound(t *testing.T) {
	svc, _, _, scheduleRepo, _, _ := newTestPushService()
	ctx := context.Background()

	scheduleID := uuid.New()
	scheduleRepo.On("FindByID", ctx, scheduleID).Return(nil, nil)

	err := svc.CancelSchedule(ctx, scheduleID)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "NOT_FOUND")
}

// --- CreateSchedule Tests ---

func TestCreateSchedule_Success(t *testing.T) {
	svc, _, _, scheduleRepo, _, _ := newTestPushService()
	ctx := context.Background()

	gameID := uuid.New()
	scheduledAt := time.Now().Add(1 * time.Hour).Format(timeLayout)
	req := &entity.CreatePushScheduleRequest{
		Title:       "Future Push",
		Body:        "This will be sent later",
		TargetType:  "all",
		ScheduledAt: scheduledAt,
	}

	createdSchedule := &entity.PushSchedule{
		ID:     uuid.New(),
		GameID: gameID,
		Title:  "Future Push",
		Body:   "This will be sent later",
		Status: entity.PushScheduleStatusPending,
	}
	scheduleRepo.On("Create", ctx, mock.AnythingOfType("*entity.PushSchedule")).Return(createdSchedule, nil)

	result, err := svc.CreateSchedule(ctx, gameID, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Future Push", result.Title)
}

func TestCreateSchedule_InvalidDate(t *testing.T) {
	svc, _, _, _, _, _ := newTestPushService()
	ctx := context.Background()

	req := &entity.CreatePushScheduleRequest{
		Title:       "Bad Date",
		Body:        "Body",
		TargetType:  "all",
		ScheduledAt: "not-a-date",
	}

	result, err := svc.CreateSchedule(ctx, uuid.New(), req)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "scheduled_at 형식이 잘못되었습니다")
}
