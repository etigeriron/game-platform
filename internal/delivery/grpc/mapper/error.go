package mapper

import (
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/lagneid/game-platform/pkg/apperror"
)

// ToGRPCError converts an error (typically *apperror.AppError) to a gRPC status error.
func ToGRPCError(err error) error {
	if err == nil {
		return nil
	}

	appErr, ok := err.(*apperror.AppError)
	if !ok {
		return status.Errorf(codes.Internal, "internal server error")
	}

	code := httpStatusToGRPCCode(appErr.HTTPStatus)
	return status.Errorf(code, "[%s] %s", appErr.Code, appErr.Message)
}

func httpStatusToGRPCCode(httpStatus int) codes.Code {
	switch httpStatus {
	case http.StatusBadRequest:
		return codes.InvalidArgument
	case http.StatusUnauthorized:
		return codes.Unauthenticated
	case http.StatusForbidden:
		return codes.PermissionDenied
	case http.StatusNotFound:
		return codes.NotFound
	case http.StatusConflict:
		return codes.AlreadyExists
	case http.StatusTooManyRequests:
		return codes.ResourceExhausted
	case http.StatusServiceUnavailable:
		return codes.Unavailable
	default:
		return codes.Internal
	}
}
