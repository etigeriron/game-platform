package mock

import (
	"context"

	"github.com/stretchr/testify/mock"

	"github.com/lagneid/game-platform/internal/domain/entity"
)

type MockSocialAuthProvider struct {
	mock.Mock
}

func (m *MockSocialAuthProvider) VerifyToken(ctx context.Context, token string) (*entity.SocialProfile, error) {
	args := m.Called(ctx, token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.SocialProfile), args.Error(1)
}
