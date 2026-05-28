// pkg/response/response.go
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/lagneid/game-platform/pkg/apperror"
)

// SuccessResponse 는 성공 응답의 포맷이다.
type SuccessResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Meta    *Meta       `json:"meta,omitempty"`
}

// Meta 는 페이지네이션 등 부가 정보를 담는다.
type Meta struct {
	Cursor  string `json:"cursor,omitempty"`
	HasMore bool   `json:"has_more"`
	Total   *int64 `json:"total,omitempty"`
}

// ErrorResponse 는 에러 응답의 포맷이다.
type ErrorResponse struct {
	Success bool      `json:"success"`
	Error   ErrorBody `json:"error"`
}

// ErrorBody 는 에러 상세 정보이다.
type ErrorBody struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// OK 는 200 성공 응답을 반환한다.
func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Data:    data,
	})
}

// OKWithMeta 는 메타 정보가 포함된 200 성공 응답을 반환한다.
func OKWithMeta(c *gin.Context, data interface{}, meta *Meta) {
	c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Data:    data,
		Meta:    meta,
	})
}

// Created 는 201 응답을 반환한다.
func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, SuccessResponse{
		Success: true,
		Data:    data,
	})
}

// NoContent 는 204 응답을 반환한다.
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// Error 는 에러 응답을 반환한다.
func Error(c *gin.Context, err error) {
	if appErr, ok := err.(*apperror.AppError); ok {
		c.JSON(appErr.HTTPStatus, ErrorResponse{
			Success: false,
			Error: ErrorBody{
				Code:    appErr.Code,
				Message: appErr.Message,
				Details: appErr.Details,
			},
		})
		return
	}

	c.JSON(http.StatusInternalServerError, ErrorResponse{
		Success: false,
		Error: ErrorBody{
			Code:    "INTERNAL_ERROR",
			Message: "Internal server error",
		},
	})
}

// Abort 는 에러 응답을 반환하고 요청 처리를 중단한다.
func Abort(c *gin.Context, err error) {
	if appErr, ok := err.(*apperror.AppError); ok {
		c.AbortWithStatusJSON(appErr.HTTPStatus, ErrorResponse{
			Success: false,
			Error: ErrorBody{
				Code:    appErr.Code,
				Message: appErr.Message,
				Details: appErr.Details,
			},
		})
		return
	}

	c.AbortWithStatusJSON(http.StatusInternalServerError, ErrorResponse{
		Success: false,
		Error: ErrorBody{
			Code:    "INTERNAL_ERROR",
			Message: "Internal server error",
		},
	})
}
