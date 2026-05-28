package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	authapp "github.com/lagneid/game-platform/internal/application/auth"
	"github.com/lagneid/game-platform/pkg/apperror"
	"github.com/lagneid/game-platform/pkg/response"
)

const (
	// AuthUserIDKey 는 gin.Context에 저장되는 유저 ID 키이다.
	AuthUserIDKey = "auth_user_id"
	// AuthTokenIDKey 는 gin.Context에 저장되는 토큰 ID 키이다.
	AuthTokenIDKey = "auth_token_id"
)

// Auth 는 JWT 인증 미들웨어를 반환한다.
func Auth(tokenService *authapp.TokenService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Abort(c, apperror.ErrUnauthorized())
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
			response.Abort(c, apperror.ErrInvalidToken())
			return
		}

		claims, err := tokenService.ValidateToken(parts[1])
		if err != nil {
			response.Abort(c, apperror.ErrTokenExpired())
			return
		}

		c.Set(AuthUserIDKey, claims.UserID)
		c.Set(AuthTokenIDKey, claims.TokenID)
		c.Next()
	}
}
