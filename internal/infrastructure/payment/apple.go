package payment

import (
	"context"

	"github.com/rs/zerolog"

	"github.com/lagneid/game-platform/internal/config"
)

// AppleVerifier 는 Apple App Store 영수증 검증자이다.
type AppleVerifier struct {
	cfg    *config.ApplePaymentConfig
	logger zerolog.Logger
}

// NewAppleVerifier 는 AppleVerifier를 생성한다.
func NewAppleVerifier(cfg *config.ApplePaymentConfig, logger zerolog.Logger) *AppleVerifier {
	return &AppleVerifier{
		cfg:    cfg,
		logger: logger,
	}
}

func (v *AppleVerifier) Verify(ctx context.Context, receipt string) (*VerifyResult, error) {
	// TODO: App Store Server API v2 연동
	// 현재는 로깅만 수행 (개발/테스트 용도)
	v.logger.Info().
		Bool("sandbox", v.cfg.Sandbox).
		Msg("[Apple] 영수증 검증 요청")

	return &VerifyResult{
		Valid: true,
	}, nil
}
