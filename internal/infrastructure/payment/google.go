package payment

import (
	"context"

	"github.com/rs/zerolog"

	"github.com/lagneid/game-platform/internal/config"
)

// GoogleVerifier 는 Google Play 영수증 검증자이다.
type GoogleVerifier struct {
	cfg    *config.GooglePaymentConfig
	logger zerolog.Logger
}

// NewGoogleVerifier 는 GoogleVerifier를 생성한다.
func NewGoogleVerifier(cfg *config.GooglePaymentConfig, logger zerolog.Logger) *GoogleVerifier {
	return &GoogleVerifier{
		cfg:    cfg,
		logger: logger,
	}
}

func (v *GoogleVerifier) Verify(ctx context.Context, receipt string) (*VerifyResult, error) {
	// TODO: Google Play Developer API 연동
	// 현재는 로깅만 수행 (개발/테스트 용도)
	v.logger.Info().Msg("[Google] 영수증 검증 요청")

	return &VerifyResult{
		Valid: true,
	}, nil
}
