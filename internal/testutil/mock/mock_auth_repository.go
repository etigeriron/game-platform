package mock

import (
	"context"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"

	"github.com/lagneid/game-platform/internal/domain/entity"
)

type MockAuthRepository struct {
	mock.Mock
}

func (m *MockAuthRepository) FindUserAuthByProvider(ctx context.Context, provider entity.AuthProvider, providerID string) (*entity.UserAuth, error) {
	args := m.Called(ctx, provider, providerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.UserAuth), args.Error(1)
}

func (m *MockAuthRepository) CreateUserWithAuth(ctx context.Context, provider entity.AuthProvider, providerID string, email *string) (*entity.User, error) {
	args := m.Called(ctx, provider, providerID, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.User), args.Error(1)
}

func (m *MockAuthRepository) FindUserByID(ctx context.Context, userID uuid.UUID) (*entity.User, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.User), args.Error(1)
}

func (m *MockAuthRepository) UpdateLastLogin(ctx context.Context, userID uuid.UUID) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}
