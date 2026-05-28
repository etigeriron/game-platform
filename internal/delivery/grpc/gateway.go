package grpc

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	adminv1 "github.com/lagneid/game-platform/gen/go/admin/v1"
	authv1 "github.com/lagneid/game-platform/gen/go/auth/v1"
	gamev1 "github.com/lagneid/game-platform/gen/go/game/v1"
)

// RegisterGateway registers gRPC-Gateway REST handlers on the Gin engine.
// Mounted on /grpc/* to avoid conflicts with existing /v1/* Gin routes.
func RegisterGateway(ctx context.Context, router *gin.Engine, grpcAddr string, logger zerolog.Logger) error {
	mux := runtime.NewServeMux(
		runtime.WithIncomingHeaderMatcher(customHeaderMatcher),
	)

	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	endpoint := fmt.Sprintf("localhost%s", grpcAddr)

	if err := authv1.RegisterAuthServiceHandlerFromEndpoint(ctx, mux, endpoint, opts); err != nil {
		return fmt.Errorf("failed to register auth gateway: %w", err)
	}
	if err := gamev1.RegisterGameServiceHandlerFromEndpoint(ctx, mux, endpoint, opts); err != nil {
		return fmt.Errorf("failed to register game gateway: %w", err)
	}
	if err := adminv1.RegisterAdminServiceHandlerFromEndpoint(ctx, mux, endpoint, opts); err != nil {
		return fmt.Errorf("failed to register admin gateway: %w", err)
	}

	// Mount on /grpc/* prefix (Phase 1 - safe, no conflicts)
	// In Phase 2, this can be moved to serve on /v1/* by replacing Gin routes.
	router.Any("/grpc/*path", gin.WrapH(http.StripPrefix("/grpc", mux)))

	logger.Info().Str("grpc_endpoint", endpoint).Msg("gRPC-Gateway registered on /grpc/*")
	return nil
}

func customHeaderMatcher(key string) (string, bool) {
	switch key {
	case "Authorization", "authorization":
		return "authorization", true
	case "X-Game-Id", "x-game-id":
		return "x-game-id", true
	default:
		return runtime.DefaultHeaderMatcher(key)
	}
}
