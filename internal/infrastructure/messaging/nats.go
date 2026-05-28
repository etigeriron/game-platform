// internal/infrastructure/messaging/nats.go
package messaging

import (
	"fmt"

	"github.com/nats-io/nats.go"
	"github.com/rs/zerolog"

	"github.com/lagneid/game-platform/internal/config"
)

// NewNATSConn 은 NATS 서버에 연결한다.
func NewNATSConn(cfg *config.NATSConfig, logger zerolog.Logger) (*nats.Conn, error) {
	nc, err := nats.Connect(
		cfg.URL,
		nats.Name("game-platform"),
		nats.RetryOnFailedConnect(true),
		nats.MaxReconnects(-1), // 무한 재연결
		nats.DisconnectErrHandler(func(conn *nats.Conn, err error) {
			if err != nil {
				logger.Warn().Err(err).Msg("NATS 연결 해제")
			}
		}),
		nats.ReconnectHandler(func(conn *nats.Conn) {
			logger.Info().Str("url", conn.ConnectedUrl()).Msg("NATS 재연결 성공")
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("NATS 연결 실패: %w", err)
	}

	logger.Info().
		Str("url", cfg.URL).
		Msg("NATS 연결 성공")

	return nc, nil
}

// NewJetStream 은 NATS JetStream 컨텍스트를 생성한다.
func NewJetStream(nc *nats.Conn, logger zerolog.Logger) (nats.JetStreamContext, error) {
	js, err := nc.JetStream()
	if err != nil {
		return nil, fmt.Errorf("JetStream 컨텍스트 생성 실패: %w", err)
	}

	logger.Info().Msg("NATS JetStream 컨텍스트 생성 성공")
	return js, nil
}

// Close 는 NATS 연결을 닫는다.
func Close(nc *nats.Conn, logger zerolog.Logger) {
	nc.Close()
	logger.Info().Msg("NATS 연결 닫기 완료")
}
