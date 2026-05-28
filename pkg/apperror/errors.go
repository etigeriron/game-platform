// pkg/apperror/errors.go
package apperror

import (
	"fmt"
	"net/http"
)

// AppError 는 애플리케이션 에러를 나타낸다.
type AppError struct {
	Code       string      `json:"code"`
	Message    string      `json:"message"`
	Details    interface{} `json:"details,omitempty"`
	HTTPStatus int         `json:"-"`
	Err        error       `json:"-"`
}

// Error 는 error 인터페이스를 구현한다.
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Unwrap 은 내부 에러를 반환한다.
func (e *AppError) Unwrap() error {
	return e.Err
}

// --- 인증 에러 (AUTH_*) ---

func ErrTokenExpired() *AppError {
	return &AppError{
		Code:       "AUTH_TOKEN_EXPIRED",
		Message:    "Access token has expired",
		HTTPStatus: http.StatusUnauthorized,
	}
}

func ErrInvalidToken() *AppError {
	return &AppError{
		Code:       "AUTH_INVALID_TOKEN",
		Message:    "Invalid or malformed token",
		HTTPStatus: http.StatusUnauthorized,
	}
}

func ErrUnauthorized() *AppError {
	return &AppError{
		Code:       "AUTH_UNAUTHORIZED",
		Message:    "Authentication required",
		HTTPStatus: http.StatusUnauthorized,
	}
}

// --- 권한 에러 (PERM_*) ---

func ErrInsufficientPermission() *AppError {
	return &AppError{
		Code:       "PERM_INSUFFICIENT",
		Message:    "Insufficient permission",
		HTTPStatus: http.StatusForbidden,
	}
}

// --- 리소스 없음 (NOT_FOUND_*) ---

func ErrNotFound(resource string) *AppError {
	return &AppError{
		Code:       fmt.Sprintf("NOT_FOUND_%s", resource),
		Message:    fmt.Sprintf("%s not found", resource),
		HTTPStatus: http.StatusNotFound,
	}
}

// --- 입력값 검증 (VALIDATION_*) ---

func ErrValidation(message string, details interface{}) *AppError {
	return &AppError{
		Code:       "VALIDATION_FAILED",
		Message:    message,
		Details:    details,
		HTTPStatus: http.StatusBadRequest,
	}
}

func ErrBadRequest(message string) *AppError {
	return &AppError{
		Code:       "VALIDATION_BAD_REQUEST",
		Message:    message,
		HTTPStatus: http.StatusBadRequest,
	}
}

// --- 충돌 (CONFLICT_*) ---

func ErrConflict(resource string, message string) *AppError {
	return &AppError{
		Code:       fmt.Sprintf("CONFLICT_%s", resource),
		Message:    message,
		HTTPStatus: http.StatusConflict,
	}
}

// --- Rate Limit (RATE_LIMIT_*) ---

func ErrRateLimitExceeded() *AppError {
	return &AppError{
		Code:       "RATE_LIMIT_EXCEEDED",
		Message:    "Too many requests",
		HTTPStatus: http.StatusTooManyRequests,
	}
}

// --- 점검 (MAINTENANCE_*) ---

func ErrMaintenance(message string) *AppError {
	return &AppError{
		Code:       "MAINTENANCE_IN_PROGRESS",
		Message:    message,
		HTTPStatus: http.StatusServiceUnavailable,
	}
}

// --- 내부 에러 (INTERNAL_*) ---

func ErrInternal(err error) *AppError {
	return &AppError{
		Code:       "INTERNAL_ERROR",
		Message:    "Internal server error",
		HTTPStatus: http.StatusInternalServerError,
		Err:        err,
	}
}
