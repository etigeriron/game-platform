// internal/delivery/http/middleware/security.go
package middleware

import (
	"github.com/gin-gonic/gin"
)

// SecurityHeaders 는 OWASP 권장 보안 헤더를 응답에 추가하는 미들웨어이다.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path

		// MIME sniffing 방지
		c.Header("X-Content-Type-Options", "nosniff")

		// Clickjacking 방지
		c.Header("X-Frame-Options", "DENY")

		// XSS 필터 활성화 (레거시 브라우저 대응)
		c.Header("X-XSS-Protection", "1; mode=block")

		// HTTPS 강제 (production 환경에서 활성)
		// Strict-Transport-Security는 reverse proxy(nginx 등)에서 설정하는 것이 일반적이나,
		// API 서버에서도 추가하면 이중 보호가 된다.
		c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")

		// Content Security Policy
		// /guide, /swagger 페이지는 인라인 CSS/JS가 필요하므로 허용
		if path == "/guide" || len(path) >= 8 && path[:8] == "/swagger" || len(path) >= 7 && path[:7] == "/public" {
			c.Header("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net https://fonts.googleapis.com; script-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net; img-src 'self' data:; font-src 'self' data: https://fonts.gstatic.com; connect-src 'self'; frame-ancestors 'none'")
		} else {
			c.Header("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		}

		// Referrer 정보 노출 제한
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")

		// 브라우저 기능 제한
		c.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=()")

		// 캐시 제어 (API 응답은 기본적으로 캐시하지 않음)
		c.Header("Cache-Control", "no-store, no-cache, must-revalidate")
		c.Header("Pragma", "no-cache")

		c.Next()
	}
}
