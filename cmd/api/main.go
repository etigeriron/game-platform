// cmd/api/main.go
package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/lagneid/game-platform/internal/config"
	"github.com/lagneid/game-platform/internal/infrastructure/cache"
	"github.com/lagneid/game-platform/internal/infrastructure/database"
	dbrepository "github.com/lagneid/game-platform/internal/infrastructure/database/repository"
	"github.com/lagneid/game-platform/internal/infrastructure/messaging"
	pkglogger "github.com/lagneid/game-platform/pkg/logger"
	pkgvalidator "github.com/lagneid/game-platform/pkg/validator"

	adminapp "github.com/lagneid/game-platform/internal/application/admin"
	analyticsapp "github.com/lagneid/game-platform/internal/application/analytics"
	couponapp "github.com/lagneid/game-platform/internal/application/coupon"
	leaderboardapp "github.com/lagneid/game-platform/internal/application/leaderboard"
	remoteconfigapp "github.com/lagneid/game-platform/internal/application/remoteconfig"
	mailapp "github.com/lagneid/game-platform/internal/application/mail"
	authapp "github.com/lagneid/game-platform/internal/application/auth"
	bannerapp "github.com/lagneid/game-platform/internal/application/banner"
	eventapp "github.com/lagneid/game-platform/internal/application/event"
	maintenanceapp "github.com/lagneid/game-platform/internal/application/maintenance"
	paymentapp "github.com/lagneid/game-platform/internal/application/payment"
	pushapp "github.com/lagneid/game-platform/internal/application/push"
	"fmt"
	deliverygrpc "github.com/lagneid/game-platform/internal/delivery/grpc"
	grpcservice "github.com/lagneid/game-platform/internal/delivery/grpc/service"
	delivery "github.com/lagneid/game-platform/internal/delivery/http"
	"github.com/lagneid/game-platform/internal/delivery/http/handler"
	"github.com/lagneid/game-platform/internal/delivery/http/middleware"
	"github.com/lagneid/game-platform/internal/domain/entity"
	domainservice "github.com/lagneid/game-platform/internal/domain/service"
	infraauth "github.com/lagneid/game-platform/internal/infrastructure/auth"
	infrapayment "github.com/lagneid/game-platform/internal/infrastructure/payment"
	infrapush "github.com/lagneid/game-platform/internal/infrastructure/push"
	"github.com/lagneid/game-platform/internal/worker"

	// Swagger docs import (swag init 이후 생성됨)
	_ "github.com/lagneid/game-platform/docs"
)

// @title           game-platform API
// @version         1.0
// @description     멀티게임 백엔드 플랫폼 API
// @host            localhost:51311
// @BasePath        /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Bearer {access_token}
func main() {
	// 커맨드 라인 플래그
	configPath := flag.String("config", "./configs", "설정 파일 디렉토리 경로")
	env := flag.String("env", "dev", "실행 환경 (dev, staging, prod)")
	flag.Parse()

	// 1. 설정 로딩
	cfg, err := config.Load(*configPath, *env)
	if err != nil {
		panic("설정 로딩 실패: " + err.Error())
	}

	// 2. 로거 초기화
	logger := pkglogger.New(cfg.Observability.Log.Level, cfg.Observability.Log.Format)
	logger.Info().
		Str("env", *env).
		Str("mode", cfg.Server.Mode).
		Msg("game-platform API 서버 시작")

	// 3. 커스텀 validator 등록
	if err := pkgvalidator.RegisterCustomValidations(); err != nil {
		logger.Fatal().Err(err).Msg("커스텀 validator 등록 실패")
	}

	// 4. PostgreSQL 연결 (ent)
	entClient, rawDB, err := database.NewEntClient(&cfg.Database, logger)
	if err != nil {
		logger.Fatal().Err(err).Msg("PostgreSQL 연결 실패")
	}
	defer database.Close(entClient, logger)

	// 4-1. Auto Migration
	if err := database.AutoMigrate(context.Background(), entClient, logger); err != nil {
		logger.Fatal().Err(err).Msg("DB auto migration 실패")
	}

	// 5. Redis 연결
	redisClient, err := cache.NewRedisClient(&cfg.Redis, logger)
	if err != nil {
		logger.Fatal().Err(err).Msg("Redis 연결 실패")
	}
	defer cache.Close(redisClient, logger)

	// 6. NATS 연결
	natsConn, err := messaging.NewNATSConn(&cfg.NATS, logger)
	if err != nil {
		logger.Fatal().Err(err).Msg("NATS 연결 실패")
	}
	defer messaging.Close(natsConn, logger)

	// JetStream 컨텍스트
	_, err = messaging.NewJetStream(natsConn, logger)
	if err != nil {
		logger.Fatal().Err(err).Msg("NATS JetStream 초기화 실패")
	}

	// 7. 인증 시스템 초기화
	tokenService := authapp.NewTokenService(&cfg.Auth.JWT)
	authRepo := dbrepository.NewAuthRepo(entClient)
	tokenRepo := cache.NewTokenRepo(redisClient, &cfg.Auth.JWT)

	// 소셜 프로바이더 등록
	providers := map[entity.AuthProvider]domainservice.SocialAuthProvider{
		entity.AuthProviderGoogle: infraauth.NewGoogleProvider(&cfg.Auth.Google),
		entity.AuthProviderApple:  infraauth.NewAppleProvider(&cfg.Auth.Apple),
	}

	authService := authapp.NewService(authRepo, tokenRepo, tokenService, providers, logger)
	authHandler := handler.NewAuthHandler(authService, logger)

	// 8. 게임/배너 시스템 초기화
	gameRepo := dbrepository.NewGameRepo(entClient)
	gameCache := cache.NewGameCache(redisClient)
	bannerRepo := dbrepository.NewBannerRepo(entClient)
	bannerCache := cache.NewBannerCache(redisClient)
	bannerService := bannerapp.NewService(bannerRepo, bannerCache, logger)
	bannerHandler := handler.NewBannerHandler(bannerService, logger)

	// 9. 이벤트 시스템 초기화
	eventRepo := dbrepository.NewEventRepo(entClient)
	participationRepo := dbrepository.NewEventParticipationRepo(entClient)
	eventService := eventapp.NewService(eventRepo, participationRepo, logger)
	eventHandler := handler.NewEventHandler(eventService, logger)

	// 10. 점검/버전 시스템 초기화
	maintenanceRepo := dbrepository.NewMaintenanceRepo(entClient)
	appVersionRepo := dbrepository.NewAppVersionRepo(entClient)
	maintenanceService := maintenanceapp.NewService(maintenanceRepo, appVersionRepo, logger)
	maintenanceHandler := handler.NewMaintenanceHandler(maintenanceService, logger)

	// 11. 푸시 알림 시스템 초기화
	pushTokenRepo := dbrepository.NewPushTokenRepo(entClient)
	pushTemplateRepo := dbrepository.NewPushTemplateRepo(entClient)
	pushScheduleRepo := dbrepository.NewPushScheduleRepo(entClient)
	fcmSender := infrapush.NewFCMSender(&cfg.Push.FCM, logger)
	apnsSender := infrapush.NewAPNsSender(&cfg.Push.APNs, logger)
	pushService := pushapp.NewService(pushTokenRepo, pushTemplateRepo, pushScheduleRepo, fcmSender, apnsSender, logger)
	pushHandler := handler.NewPushHandler(pushService, logger)

	// 11-1. Push Scheduler Worker
	var pushScheduler *worker.PushScheduler
	if cfg.Push.Scheduler.Enabled {
		pushScheduler = worker.NewPushScheduler(
			pushScheduleRepo,
			pushService,
			logger,
			cfg.Push.Scheduler.Interval,
		)
	}

	// 12. 상품/결제 시스템 초기화
	productRepo := dbrepository.NewProductRepo(entClient)
	paymentRepo := dbrepository.NewPaymentRepo(entClient)
	appleVerifier := infrapayment.NewAppleVerifier(&cfg.Payment.Apple, logger)
	googleVerifier := infrapayment.NewGoogleVerifier(&cfg.Payment.Google, logger)
	paymentService := paymentapp.NewService(productRepo, paymentRepo, appleVerifier, googleVerifier, logger)
	paymentHandler := handler.NewPaymentHandler(paymentService, logger)

	// 13. 관리자 시스템 초기화
	adminRepo := dbrepository.NewAdminRepo(entClient)
	auditLogRepo := dbrepository.NewAuditLogRepo(entClient)
	adminService := adminapp.NewService(adminRepo, auditLogRepo, gameRepo, &cfg.Admin, logger)
	adminHandler := handler.NewAdminHandler(adminService, logger)

	// 13-1. Analytics system initialization
	analyticsRepo := dbrepository.NewAnalyticsRepo(entClient, rawDB)
	statsCache := cache.NewStatsCache(redisClient)
	analyticsService := analyticsapp.NewService(analyticsRepo, statsCache, logger)
	analyticsHandler := handler.NewAnalyticsHandler(analyticsService, logger)

	// 13-2. Mail system initialization
	mailRepo := dbrepository.NewMailRepo(entClient)
	mailReceiptRepo := dbrepository.NewMailReceiptRepo(entClient)
	mailService := mailapp.NewService(mailRepo, mailReceiptRepo, logger)
	mailHandler := handler.NewMailHandler(mailService, logger)

	// 13-3. Coupon system initialization
	couponRepo := dbrepository.NewCouponRepo(entClient)
	couponUsageRepo := dbrepository.NewCouponUsageRepo(entClient)
	couponService := couponapp.NewService(couponRepo, couponUsageRepo, logger)
	couponHandler := handler.NewCouponHandler(couponService, logger)

	// 13-4. Leaderboard system initialization
	leaderboardRepo := dbrepository.NewLeaderboardRepo(entClient)
	leaderboardRedis := cache.NewLeaderboardRedis(redisClient)
	leaderboardService := leaderboardapp.NewService(leaderboardRepo, leaderboardRedis, logger)
	leaderboardHandler := handler.NewLeaderboardHandler(leaderboardService, logger)

	// 13-5. RemoteConfig system initialization
	remoteConfigRepo := dbrepository.NewRemoteConfigRepo(entClient)
	remoteConfigCache := cache.NewRemoteConfigCache(redisClient)
	remoteConfigService := remoteconfigapp.NewService(remoteConfigRepo, remoteConfigCache, logger)
	remoteConfigHandler := handler.NewRemoteConfigHandler(remoteConfigService, logger)

	// Rate Limiters
	rateLimiter := middleware.NewRateLimiter(cfg.RateLimit.RPS, cfg.RateLimit.Burst)
	userRateLimiter := middleware.NewUserRateLimiter(cfg.RateLimit.UserRPS, cfg.RateLimit.UserBurst)

	// 14. HTTP 라우터 생성
	router := delivery.NewRouter(&delivery.RouterDeps{
		Config:              cfg,
		Logger:              logger,
		TokenService:        tokenService,
		AdminService:        adminService,
		GameRepo:            gameRepo,
		GameCache:           gameCache,
		RateLimiter:         rateLimiter,
		UserRateLimiter:     userRateLimiter,
		AuditLogRepo:        auditLogRepo,
		AuthHandler:         authHandler,
		BannerHandler:       bannerHandler,
		EventHandler:        eventHandler,
		MaintenanceHandler:  maintenanceHandler,
		PushHandler:         pushHandler,
		PaymentHandler:      paymentHandler,
		AdminHandler:        adminHandler,
		AnalyticsHandler:    analyticsHandler,
		MailHandler:         mailHandler,
		CouponHandler:       couponHandler,
		LeaderboardHandler:  leaderboardHandler,
		RemoteConfigHandler: remoteConfigHandler,
	})

	// 14-1. gRPC server initialization
	var grpcServer *deliverygrpc.Server
	if cfg.GRPC.Enabled {
		grpcAuthService := grpcservice.NewAuthServiceServer(authService, logger)
		grpcGameService := grpcservice.NewGameServiceServer(
			bannerService, eventService, maintenanceService, pushService,
			paymentService, analyticsService, mailService, couponService,
			leaderboardService, remoteConfigService, logger,
		)
		grpcAdminService := grpcservice.NewAdminServiceServer(
			adminService, bannerService, eventService, maintenanceService,
			pushService, paymentService, analyticsService, mailService,
			couponService, leaderboardService, remoteConfigService, gameRepo, logger,
		)

		var err error
		grpcServer, err = deliverygrpc.NewServer(&deliverygrpc.ServerDeps{
			Config:          &cfg.GRPC,
			Logger:          logger,
			TokenService:    tokenService,
			AdminAppService: adminService,
			RPS:             cfg.RateLimit.RPS,
			Burst:           cfg.RateLimit.Burst,
			AuthService:     grpcAuthService,
			GameService:     grpcGameService,
			AdminService:    grpcAdminService,
		})
		if err != nil {
			logger.Fatal().Err(err).Msg("gRPC server initialization failed")
		}

		gwCtx := context.Background()
		grpcAddr := fmt.Sprintf(":%d", cfg.GRPC.Port)
		if err := deliverygrpc.RegisterGateway(gwCtx, router, grpcAddr, logger); err != nil {
			logger.Fatal().Err(err).Msg("gRPC-Gateway registration failed")
		}
	}

	// 15. HTTP server start
	server := delivery.NewServer(&cfg.Server, router, logger)

	// Worker context for graceful shutdown
	workerCtx, workerCancel := context.WithCancel(context.Background())
	defer workerCancel()

	// Rate limiter cleanup goroutines
	rateLimiterStop := make(chan struct{})
	go rateLimiter.StartCleanup(cfg.RateLimit.CleanupInterval, 30*time.Minute, rateLimiterStop)
	go userRateLimiter.StartCleanup(cfg.RateLimit.CleanupInterval, 30*time.Minute, rateLimiterStop)

	// Start push scheduler worker
	if pushScheduler != nil {
		go pushScheduler.Run(workerCtx)
	}

	go func() {
		if err := server.Start(); err != nil {
			logger.Fatal().Err(err).Msg("HTTP server abnormal shutdown")
		}
	}()

	// Start gRPC server
	if grpcServer != nil {
		go func() {
			if err := grpcServer.Start(); err != nil {
				logger.Fatal().Err(err).Msg("gRPC server abnormal shutdown")
			}
		}()
	}

	// 16. Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit

	logger.Info().Str("signal", sig.String()).Msg("shutdown signal received")

	// Stop workers first
	workerCancel()
	close(rateLimiterStop)

	// Shutdown gRPC server
	if grpcServer != nil {
		grpcServer.Shutdown(context.Background())
	}

	// Then gracefully shutdown HTTP server
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error().Err(err).Msg("HTTP server graceful shutdown failed")
	}

	logger.Info().Msg("game-platform API server shutdown complete")
}
