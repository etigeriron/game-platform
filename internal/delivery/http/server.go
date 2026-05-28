// internal/delivery/http/server.go
package http

import (
	"context"
	"fmt"
	"net/http"

	"github.com/rs/zerolog"

	"github.com/lagneid/game-platform/internal/config"
)

// Server 는 HTTP 서버를 감싸는 구조체이다.
type Server struct {
	httpServer *http.Server
	logger     zerolog.Logger
}

// NewServer 는 HTTP 서버를 생성한다.
func NewServer(cfg *config.ServerConfig, handler http.Handler, logger zerolog.Logger) *Server {
	return &Server{
		httpServer: &http.Server{
			Addr:         fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
			Handler:      handler,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
		},
		logger: logger,
	}
}

// Start 는 HTTP 서버를 시작한다.
func (s *Server) Start() error {
	s.logger.Info().
		Str("addr", s.httpServer.Addr).
		Msg("HTTP 서버 시작")

	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("HTTP 서버 시작 실패: %w", err)
	}
	return nil
}

// Shutdown 은 HTTP 서버를 graceful하게 종료한다.
func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info().Msg("HTTP 서버 종료 시작")
	return s.httpServer.Shutdown(ctx)
}
