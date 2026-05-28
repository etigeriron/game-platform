package push

import (
	"context"

	"github.com/rs/zerolog"

	"github.com/lagneid/game-platform/internal/config"
)

// FCMSender 는 Firebase Cloud Messaging 기반 푸시 발송자이다.
type FCMSender struct {
	cfg    *config.FCMConfig
	logger zerolog.Logger
}

// NewFCMSender 는 FCMSender를 생성한다.
func NewFCMSender(cfg *config.FCMConfig, logger zerolog.Logger) *FCMSender {
	return &FCMSender{
		cfg:    cfg,
		logger: logger,
	}
}

func (s *FCMSender) Send(ctx context.Context, msg *Message) error {
	// TODO: firebase-admin-go SDK 연동
	// 현재는 로깅만 수행 (개발/테스트 용도)
	s.logger.Info().
		Str("token", msg.Token[:min(len(msg.Token), 20)]+"...").
		Str("title", msg.Title).
		Msg("[FCM] 푸시 발송")
	return nil
}

func (s *FCMSender) SendBatch(ctx context.Context, messages []*Message) []SendResult {
	results := make([]SendResult, len(messages))
	for i, msg := range messages {
		err := s.Send(ctx, msg)
		results[i] = SendResult{
			Token:   msg.Token,
			Success: err == nil,
		}
		if err != nil {
			results[i].Error = err.Error()
		}
	}
	return results
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
