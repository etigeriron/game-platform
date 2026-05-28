// internal/delivery/http/middleware/recovery.go
package middleware

import (
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"github.com/lagneid/game-platform/pkg/apperror"
	"github.com/lagneid/game-platform/pkg/response"
)

// Recovery 는 패닉을 복구하고 500 에러를 반환하는 미들웨어이다.
func Recovery(logger zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				logger.Error().
					Str("request_id", c.GetString("request_id")).
					Interface("panic", r).
					Str("stack", string(debug.Stack())).
					Msg("패닉 복구")

				response.Abort(c, apperror.ErrInternal(nil))
			}
		}()

		c.Next()
	}
}
