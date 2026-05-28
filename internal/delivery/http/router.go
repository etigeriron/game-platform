// internal/delivery/http/router.go
package http

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	adminapp "github.com/lagneid/game-platform/internal/application/admin"
	authapp "github.com/lagneid/game-platform/internal/application/auth"
	"github.com/lagneid/game-platform/internal/config"
	"github.com/lagneid/game-platform/internal/delivery/http/handler"
	"github.com/lagneid/game-platform/internal/delivery/http/middleware"
	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/internal/domain/repository"
	"github.com/lagneid/game-platform/internal/infrastructure/cache"
)

// RouterDeps 는 라우터 생성에 필요한 의존성을 모은 구조체이다.
type RouterDeps struct {
	Config              *config.Config
	Logger              zerolog.Logger
	TokenService        *authapp.TokenService
	AdminService        *adminapp.Service
	GameRepo            repository.GameRepository
	GameCache           *cache.GameCache
	RateLimiter         *middleware.RateLimiter
	UserRateLimiter     *middleware.UserRateLimiter
	AuditLogRepo        repository.AuditLogRepository
	AuthHandler         *handler.AuthHandler
	BannerHandler       *handler.BannerHandler
	EventHandler        *handler.EventHandler
	MaintenanceHandler  *handler.MaintenanceHandler
	PushHandler         *handler.PushHandler
	PaymentHandler      *handler.PaymentHandler
	AdminHandler        *handler.AdminHandler
	AnalyticsHandler    *handler.AnalyticsHandler
	MailHandler         *handler.MailHandler
	CouponHandler       *handler.CouponHandler
	LeaderboardHandler  *handler.LeaderboardHandler
	RemoteConfigHandler *handler.RemoteConfigHandler
}

// NewRouter 는 Gin 엔진을 생성하고 미들웨어, 라우트를 설정한다.
func NewRouter(deps *RouterDeps) *gin.Engine {
	gin.SetMode(deps.Config.Server.Mode)

	router := gin.New()

	// --- 글로벌 미들웨어 체인 ---
	router.Use(middleware.RequestID())
	router.Use(middleware.Logger(deps.Logger))
	router.Use(middleware.Recovery(deps.Logger))
	router.Use(middleware.CORS(deps.Config.Server.Mode, deps.Config.Security.CORSAllowedOrigins))
	router.Use(middleware.SecurityHeaders())
	router.Use(middleware.BodyLimit(deps.Config.Security.MaxBodySize))
	router.Use(middleware.Prometheus())

	// --- 시스템 엔드포인트 ---
	router.GET("/health", healthCheckHandler())
	router.GET("/ready", readinessCheckHandler())

	// Prometheus metrics endpoint
	if deps.Config.Observability.Metrics.Enabled {
		router.GET("/metrics", gin.WrapH(promhttp.Handler()))
	}

	// --- Swagger UI ---
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// --- Static Files (public/ 폴더) ---
	router.Static("/public", "./public")

	// --- Platform Guide ---
	router.GET("/guide", func(c *gin.Context) {
		wd, _ := os.Getwd()
		filePath := wd + "/platform-guide.html"
		if _, err := os.Stat(filePath); err != nil {
			c.String(http.StatusNotFound, "platform-guide.html not found (wd: %s)", wd)
			return
		}
		c.File(filePath)
	})

	// --- API v1 ---
	v1 := router.Group("/v1")
	v1.Use(deps.RateLimiter.Middleware())
	{
		// 인증 (공개)
		auth := v1.Group("/auth")
		{
			auth.POST("/login/social", deps.AuthHandler.SocialLogin)
			auth.POST("/login/guest", deps.AuthHandler.GuestLogin)
			auth.POST("/refresh", deps.AuthHandler.RefreshToken)
		}

		// 인증 (인증 필요)
		authProtected := v1.Group("/auth")
		authProtected.Use(middleware.Auth(deps.TokenService))
		authProtected.Use(deps.UserRateLimiter.Middleware())
		{
			authProtected.POST("/logout", deps.AuthHandler.Logout)
		}

		// 게임별 API (인증 + 게임 컨텍스트 필요)
		games := v1.Group("/games/:game_id")
		games.Use(middleware.Auth(deps.TokenService))
		games.Use(deps.UserRateLimiter.Middleware())
		games.Use(middleware.GameContext(deps.GameRepo, deps.GameCache))
		{
			// 게임 초기화
			games.GET("/init", deps.MaintenanceHandler.GameInit)

			// 배너
			games.GET("/banners", deps.BannerHandler.ListActiveBanners)
			games.POST("/banners/:id/click", deps.BannerHandler.RecordClick)

			// 이벤트
			games.GET("/events", deps.EventHandler.ListActiveEvents)
			games.POST("/events/:id/participate", deps.EventHandler.Participate)
			games.POST("/events/:id/claim", deps.EventHandler.ClaimReward)

			// 푸시 토큰
			games.POST("/push/token", deps.PushHandler.RegisterToken)
			games.DELETE("/push/token", deps.PushHandler.UnregisterToken)

			// 상품/결제
			games.GET("/products", deps.PaymentHandler.ListProducts)
			games.POST("/payments/verify", deps.PaymentHandler.VerifyReceipt)
			games.GET("/payments/history", deps.PaymentHandler.PaymentHistory)

			// Analytics
			games.POST("/analytics/events", deps.AnalyticsHandler.TrackEvents)

			// 우편
			games.GET("/mails", deps.MailHandler.ListMailbox)
			games.POST("/mails/:id/read", deps.MailHandler.ReadMail)
			games.POST("/mails/:id/claim", deps.MailHandler.ClaimMail)

			// 쿠폰
			games.POST("/coupons/redeem", deps.CouponHandler.RedeemCoupon)

			// 리더보드
			games.POST("/leaderboards/:id/score", deps.LeaderboardHandler.SubmitScore)
			games.GET("/leaderboards/:id/rankings", deps.LeaderboardHandler.GetRankings)
			games.GET("/leaderboards/:id/me", deps.LeaderboardHandler.GetMyRank)

			// Remote Config
			games.GET("/config", deps.RemoteConfigHandler.GetClientConfigs)
		}

		// --- 어드민 API ---
		admin := v1.Group("/admin")
		{
			// 관리자 인증 (공개)
			adminAuth := admin.Group("/auth")
			{
				adminAuth.POST("/login", deps.AdminHandler.Login)
			}

			// 관리자 인증 필요한 API
			adminProtected := admin.Group("")
			adminProtected.Use(middleware.AdminAuth(deps.AdminService))
			adminProtected.Use(middleware.AuditLogMiddleware(deps.AuditLogRepo, deps.Logger))
			{
				// 관리자 관리 (super_admin 전용)
				adminMgmt := adminProtected.Group("/admins")
				adminMgmt.Use(middleware.RequireRole(entity.AdminRoleSuperAdmin))
				{
					adminMgmt.GET("", deps.AdminHandler.ListAdmins)
					adminMgmt.POST("", deps.AdminHandler.CreateAdmin)
					adminMgmt.GET("/:id", deps.AdminHandler.GetAdmin)
					adminMgmt.PATCH("/:id", deps.AdminHandler.UpdateAdmin)
					adminMgmt.DELETE("/:id", deps.AdminHandler.DeleteAdmin)
				}

				// 게임 관리 (admin 이상)
				adminProtected.GET("/games", deps.AdminHandler.ListGames)
				adminProtected.GET("/games/:game_id", deps.AdminHandler.GetGame)
				adminProtected.POST("/games", middleware.RequireRole(entity.AdminRoleAdmin), deps.AdminHandler.CreateGame)
				adminProtected.PATCH("/games/:game_id", middleware.RequireRole(entity.AdminRoleAdmin), deps.AdminHandler.UpdateGame)

				// 감사 로그 (super_admin 전용)
				adminProtected.GET("/audit-logs", middleware.RequireRole(entity.AdminRoleSuperAdmin), deps.AdminHandler.ListAuditLogs)
				adminProtected.GET("/audit-logs/:id", middleware.RequireRole(entity.AdminRoleSuperAdmin), deps.AdminHandler.GetAuditLog)

				// 게임별 어드민 API (operator 이상 + 게임 스코프 체크)
				adminGames := adminProtected.Group("/games/:game_id")
				adminGames.Use(middleware.GameContext(deps.GameRepo, deps.GameCache))
				adminGames.Use(middleware.RequireRole(entity.AdminRoleOperator))
				adminGames.Use(middleware.RequireGameScope(deps.AdminService))
				{
					// 배너 관리
					adminGames.GET("/banners", deps.BannerHandler.AdminListBanners)
					adminGames.POST("/banners", deps.BannerHandler.AdminCreateBanner)
					adminGames.GET("/banners/:id", deps.BannerHandler.AdminGetBanner)
					adminGames.PATCH("/banners/:id", deps.BannerHandler.AdminUpdateBanner)
					adminGames.DELETE("/banners/:id", deps.BannerHandler.AdminDeleteBanner)

					// 이벤트 관리
					adminGames.GET("/events", deps.EventHandler.AdminListEvents)
					adminGames.POST("/events", deps.EventHandler.AdminCreateEvent)
					adminGames.GET("/events/:id", deps.EventHandler.AdminGetEvent)
					adminGames.PATCH("/events/:id", deps.EventHandler.AdminUpdateEvent)
					adminGames.DELETE("/events/:id", deps.EventHandler.AdminDeleteEvent)

					// 점검 관리
					adminGames.GET("/maintenances", deps.MaintenanceHandler.AdminListMaintenances)
					adminGames.POST("/maintenances", deps.MaintenanceHandler.AdminCreateMaintenance)
					adminGames.GET("/maintenances/:id", deps.MaintenanceHandler.AdminGetMaintenance)
					adminGames.PATCH("/maintenances/:id", deps.MaintenanceHandler.AdminUpdateMaintenance)

					// 앱 버전 관리
					adminGames.GET("/versions", deps.MaintenanceHandler.AdminListAppVersions)
					adminGames.PUT("/versions", deps.MaintenanceHandler.AdminCreateOrUpdateAppVersion)

					// 푸시 관리
					adminGames.POST("/push/send", deps.PushHandler.AdminSendPush)
					adminGames.GET("/push/schedules", deps.PushHandler.AdminListSchedules)
					adminGames.POST("/push/schedules", deps.PushHandler.AdminCreateSchedule)
					adminGames.GET("/push/schedules/:id", deps.PushHandler.AdminGetSchedule)
					adminGames.DELETE("/push/schedules/:id", deps.PushHandler.AdminCancelSchedule)

					// 푸시 템플릿 관리
					adminGames.GET("/push/templates", deps.PushHandler.AdminListTemplates)
					adminGames.POST("/push/templates", deps.PushHandler.AdminCreateTemplate)
					adminGames.GET("/push/templates/:id", deps.PushHandler.AdminGetTemplate)
					adminGames.PATCH("/push/templates/:id", deps.PushHandler.AdminUpdateTemplate)
					adminGames.DELETE("/push/templates/:id", deps.PushHandler.AdminDeleteTemplate)

					// 상품 관리
					adminGames.GET("/products", deps.PaymentHandler.AdminListProducts)
					adminGames.POST("/products", deps.PaymentHandler.AdminCreateProduct)
					adminGames.PATCH("/products/:id", deps.PaymentHandler.AdminUpdateProduct)

					// 결제 관리
					adminGames.GET("/payments", deps.PaymentHandler.AdminListPayments)
					adminGames.POST("/payments/:id/refund", deps.PaymentHandler.AdminRefund)

					// Statistics
					adminGames.GET("/stats/overview", deps.AnalyticsHandler.AdminGetOverview)
					adminGames.GET("/stats/retention", deps.AnalyticsHandler.AdminGetRetention)
					adminGames.GET("/stats/revenue", deps.AnalyticsHandler.AdminGetRevenue)
					adminGames.GET("/stats/events", deps.AnalyticsHandler.AdminGetEventStats)

					// 우편 관리
					adminGames.GET("/mails", deps.MailHandler.AdminListMails)
					adminGames.POST("/mails", deps.MailHandler.AdminSendMail)
					adminGames.GET("/mails/:id", deps.MailHandler.AdminGetMail)

					// 쿠폰 관리
					adminGames.GET("/coupons", deps.CouponHandler.AdminListCoupons)
					adminGames.POST("/coupons", deps.CouponHandler.AdminCreateCoupon)
					adminGames.GET("/coupons/:id", deps.CouponHandler.AdminGetCoupon)
					adminGames.PATCH("/coupons/:id", deps.CouponHandler.AdminUpdateCoupon)
					adminGames.DELETE("/coupons/:id", deps.CouponHandler.AdminDeleteCoupon)

					// 리더보드 관리
					adminGames.GET("/leaderboards", deps.LeaderboardHandler.AdminListLeaderboards)
					adminGames.POST("/leaderboards", deps.LeaderboardHandler.AdminCreateLeaderboard)
					adminGames.GET("/leaderboards/:id", deps.LeaderboardHandler.AdminGetLeaderboard)
					adminGames.PATCH("/leaderboards/:id", deps.LeaderboardHandler.AdminUpdateLeaderboard)
					adminGames.DELETE("/leaderboards/:id", deps.LeaderboardHandler.AdminDeleteLeaderboard)
					adminGames.POST("/leaderboards/:id/reset", deps.LeaderboardHandler.AdminResetLeaderboard)

					// Remote Config 관리
					adminGames.GET("/configs", deps.RemoteConfigHandler.AdminListConfigs)
					adminGames.POST("/configs", deps.RemoteConfigHandler.AdminCreateConfig)
					adminGames.GET("/configs/:id", deps.RemoteConfigHandler.AdminGetConfig)
					adminGames.PATCH("/configs/:id", deps.RemoteConfigHandler.AdminUpdateConfig)
					adminGames.DELETE("/configs/:id", deps.RemoteConfigHandler.AdminDeleteConfig)
				}
			}
		}
	}

	return router
}

func healthCheckHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	}
}

func readinessCheckHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ready",
		})
	}
}
