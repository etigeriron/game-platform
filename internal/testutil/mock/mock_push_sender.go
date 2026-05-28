package mock

import (
	"context"

	"github.com/stretchr/testify/mock"

	"github.com/lagneid/game-platform/internal/infrastructure/push"
)

type MockSender struct {
	mock.Mock
}

func (m *MockSender) Send(ctx context.Context, msg *push.Message) error {
	args := m.Called(ctx, msg)
	return args.Error(0)
}

func (m *MockSender) SendBatch(ctx context.Context, messages []*push.Message) []push.SendResult {
	args := m.Called(ctx, messages)
	return args.Get(0).([]push.SendResult)
}
