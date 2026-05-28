package push

import (
	"context"

	"github.com/rs/zerolog"

	"github.com/lagneid/game-platform/internal/config"
)

// APNsSender 는 Apple Push Notification service 기반 푸시 발송자이다.
type APNsSender struct {
	cfg    *config.APNsConfig
	logger zerolog.Logger
}

// NewAPNsSender 는 APNsSender를 생성한다.
func NewAPNsSender(cfg *config.APNsConfig, logger zerolog.Logger) *APNsSender {
	return &APNsSender{
		cfg:    cfg,
		logger: logger,
	}
}

func (s *APNsSender) Send(ctx context.Context, msg *Message) error {
	// TODO: sideshow/apns2 SDK 연동
	// 현재는 로깅만 수행 (개발/테스트 용도)
	s.logger.Info().
		Str("token", msg.Token[:min(len(msg.Token), 20)]+"...").
		Str("title", msg.Title).
		Msg("[APNs] 푸시 발송")
	return nil
}

func (s *APNsSender) SendBatch(ctx context.Context, messages []*Message) []SendResult {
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
