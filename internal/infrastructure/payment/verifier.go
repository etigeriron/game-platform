package payment

import "context"

// VerifyResult 는 영수증 검증 결과이다.
type VerifyResult struct {
	Valid         bool
	TransactionID string
	ProductID     string
	Error         string
}

// ReceiptVerifier 는 스토어 영수증 검증 인터페이스이다.
type ReceiptVerifier interface {
	Verify(ctx context.Context, receipt string) (*VerifyResult, error)
}
