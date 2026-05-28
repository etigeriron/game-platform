// internal/delivery/http/middleware/body_limit.go
package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/lagneid/game-platform/pkg/apperror"
	"github.com/lagneid/game-platform/pkg/response"
)

// BodyLimit 은 요청 본문 크기를 제한하는 미들웨어이다.
// maxBytes: 허용할 최대 본문 크기 (바이트). 0이면 제한 없음.
func BodyLimit(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if maxBytes <= 0 {
			c.Next()
			return
		}

		if c.Request.ContentLength > maxBytes {
			response.Abort(c, &apperror.AppError{
				Code:       "VALIDATION_BODY_TOO_LARGE",
				Message:    "Request body too large",
				HTTPStatus: http.StatusRequestEntityTooLarge,
			})
			return
		}

		// ContentLength가 -1(unknown)인 경우에도 실제 읽기 시 제한
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)

		c.Next()
	}
}
