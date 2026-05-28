package mock

import (
	"context"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"

	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/internal/domain/repository"
)

// --- PushTokenRepository ---

type MockPushTokenRepository struct {
	mock.Mock
}

func (m *MockPushTokenRepository) Upsert(ctx context.Context, token *entity.PushToken) (*entity.PushToken, error) {
	args := m.Called(ctx, token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.PushToken), args.Error(1)
}

func (m *MockPushTokenRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockPushTokenRepository) DeleteByUserAndGame(ctx context.Context, userID, gameID uuid.UUID) error {
	args := m.Called(ctx, userID, gameID)
	return args.Error(0)
}

func (m *MockPushTokenRepository) FindByUserAndGame(ctx context.Context, userID, gameID uuid.UUID) ([]*entity.PushToken, error) {
	args := m.Called(ctx, userID, gameID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.PushToken), args.Error(1)
}

func (m *MockPushTokenRepository) FindActiveByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.PushToken, error) {
	args := m.Called(ctx, gameID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.PushToken), args.Error(1)
}

// --- PushTemplateRepository ---

type MockPushTemplateRepository struct {
	mock.Mock
}

func (m *MockPushTemplateRepository) Create(ctx context.Context, t *entity.PushTemplate) (*entity.PushTemplate, error) {
	args := m.Called(ctx, t)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.PushTemplate), args.Error(1)
}

func (m *MockPushTemplateRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.PushTemplate, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.PushTemplate), args.Error(1)
}

func (m *MockPushTemplateRepository) Update(ctx context.Context, t *entity.PushTemplate) (*entity.PushTemplate, error) {
	args := m.Called(ctx, t)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.PushTemplate), args.Error(1)
}

func (m *MockPushTemplateRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockPushTemplateRepository) ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.PushTemplate, error) {
	args := m.Called(ctx, gameID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.PushTemplate), args.Error(1)
}

// --- PushScheduleRepository ---

type MockPushScheduleRepository struct {
	mock.Mock
}

func (m *MockPushScheduleRepository) Create(ctx context.Context, s *entity.PushSchedule) (*entity.PushSchedule, error) {
	args := m.Called(ctx, s)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.PushSchedule), args.Error(1)
}

func (m *MockPushScheduleRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.PushSchedule, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.PushSchedule), args.Error(1)
}

func (m *MockPushScheduleRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status entity.PushScheduleStatus, counts *repository.PushSendCounts) error {
	args := m.Called(ctx, id, status, counts)
	return args.Error(0)
}

func (m *MockPushScheduleRepository) ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.PushSchedule, error) {
	args := m.Called(ctx, gameID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.PushSchedule), args.Error(1)
}

func (m *MockPushScheduleRepository) FindPendingSchedules(ctx context.Context) ([]*entity.PushSchedule, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.PushSchedule), args.Error(1)
}
