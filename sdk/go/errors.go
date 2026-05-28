package gameplatformsdk

import (
	"fmt"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GamePlatformError wraps gRPC errors with parsed error codes.
type GamePlatformError struct {
	GRPCCode  codes.Code
	ErrorCode string
	Message   string
}

func (e *GamePlatformError) Error() string {
	return fmt.Sprintf("[%s] %s (grpc=%s)", e.ErrorCode, e.Message, e.GRPCCode)
}

// IsRetryable returns true if the error is transient and can be retried.
func (e *GamePlatformError) IsRetryable() bool {
	return e.GRPCCode == codes.Unavailable ||
		e.GRPCCode == codes.DeadlineExceeded ||
		e.GRPCCode == codes.ResourceExhausted
}

// IsAuthError returns true if the error is an authentication error.
func (e *GamePlatformError) IsAuthError() bool {
	return e.GRPCCode == codes.Unauthenticated
}

func fromGRPCError(err error) error {
	if err == nil {
		return nil
	}
	st, ok := status.FromError(err)
	if !ok {
		return err
	}
	msg := st.Message()
	code := ""
	if strings.HasPrefix(msg, "[") {
		if idx := strings.Index(msg, "]"); idx > 0 {
			code = msg[1:idx]
			msg = msg[idx+2:]
		}
	}
	return &GamePlatformError{
		GRPCCode:  st.Code(),
		ErrorCode: code,
		Message:   msg,
	}
}
