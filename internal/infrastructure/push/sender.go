package push

import "context"

// Message 는 푸시 메시지 페이로드이다.
type Message struct {
	Token string
	Title string
	Body  string
	Data  map[string]string
}

// SendResult 는 개별 푸시 발송 결과이다.
type SendResult struct {
	Token   string
	Success bool
	Error   string
}

// Sender 는 플랫폼별 푸시 발송 인터페이스이다.
type Sender interface {
	Send(ctx context.Context, msg *Message) error
	SendBatch(ctx context.Context, messages []*Message) []SendResult
}
