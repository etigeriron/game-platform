package grpc

import (
	"context"
	"fmt"
	"net"

	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	adminapp "github.com/lagneid/game-platform/internal/application/admin"
	authapp "github.com/lagneid/game-platform/internal/application/auth"
	"github.com/lagneid/game-platform/internal/config"
	"github.com/lagneid/game-platform/internal/delivery/grpc/interceptor"
	grpcservice "github.com/lagneid/game-platform/internal/delivery/grpc/service"
	adminv1 "github.com/lagneid/game-platform/gen/go/admin/v1"
	authv1 "github.com/lagneid/game-platform/gen/go/auth/v1"
	gamev1 "github.com/lagneid/game-platform/gen/go/game/v1"
)

type Server struct {
	grpcServer *grpc.Server
	listener   net.Listener
	logger     zerolog.Logger
}

type ServerDeps struct {
	Config           *config.GRPCConfig
	Logger           zerolog.Logger
	TokenService     *authapp.TokenService
	AdminAppService  *adminapp.Service
	RPS              float64
	Burst            int
	AuthService      *grpcservice.AuthServiceServer
	GameService      *grpcservice.GameServiceServer
	AdminService     *grpcservice.AdminServiceServer
}

func NewServer(deps *ServerDeps) (*Server, error) {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", deps.Config.Port))
	if err != nil {
		return nil, fmt.Errorf("gRPC listen failed on port %d: %w", deps.Config.Port, err)
	}

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.RecoveryUnaryInterceptor(deps.Logger),
			interceptor.LoggingUnaryInterceptor(deps.Logger),
			interceptor.RateLimitUnaryInterceptor(deps.RPS, deps.Burst),
			interceptor.AuthUnaryInterceptor(deps.TokenService, deps.AdminAppService),
		),
	)

	authv1.RegisterAuthServiceServer(grpcServer, deps.AuthService)
	gamev1.RegisterGameServiceServer(grpcServer, deps.GameService)
	adminv1.RegisterAdminServiceServer(grpcServer, deps.AdminService)

	if deps.Config.EnableReflection {
		reflection.Register(grpcServer)
	}

	return &Server{grpcServer: grpcServer, listener: lis, logger: deps.Logger}, nil
}

func (s *Server) Start() error {
	s.logger.Info().Str("addr", s.listener.Addr().String()).Msg("gRPC server starting")
	return s.grpcServer.Serve(s.listener)
}

func (s *Server) Shutdown(_ context.Context) {
	s.logger.Info().Msg("gRPC server shutting down")
	s.grpcServer.GracefulStop()
}
