// internal/delivery/http/middleware/cors.go
package middleware

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// CORS 는 CORS 설정 미들웨어를 반환한다.
// allowedOrigins: 허용할 origin 목록 (빈 slice면 debug 모드에서 AllowAll)
func CORS(mode string, allowedOrigins []string) gin.HandlerFunc {
	config := cors.Config{
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Accept",
			"Authorization",
			"X-Request-ID",
			"X-Game-ID",
		},
		ExposeHeaders:    []string{"X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}

	if mode == "debug" {
		config.AllowAllOrigins = true
	} else {
		if len(allowedOrigins) > 0 {
			config.AllowOrigins = allowedOrigins
		} else {
			config.AllowOrigins = []string{
				"https://admin.game-platform.com",
			}
		}
	}

	return cors.New(config)
}
