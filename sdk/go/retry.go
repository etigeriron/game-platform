package gameplatformsdk

import (
	"context"
	"math"
	"math/rand"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RetryOptions configures retry behavior.
type RetryOptions struct {
	MaxRetries        int
	InitialBackoff    time.Duration
	MaxBackoff        time.Duration
	BackoffMultiplier float64
}

// DefaultRetryOptions returns sensible defaults.
func DefaultRetryOptions() RetryOptions {
	return RetryOptions{
		MaxRetries:        3,
		InitialBackoff:    200 * time.Millisecond,
		MaxBackoff:        5 * time.Second,
		BackoffMultiplier: 2.0,
	}
}

func isRetryable(code codes.Code) bool {
	return code == codes.Unavailable ||
		code == codes.DeadlineExceeded ||
		code == codes.ResourceExhausted
}

func withRetry[T any](ctx context.Context, opts RetryOptions, fn func() (T, error)) (T, error) {
	var zero T
	attempt := 0
	backoff := opts.InitialBackoff

	for {
		result, err := fn()
		if err == nil {
			return result, nil
		}

		st, ok := status.FromError(err)
		if !ok || !isRetryable(st.Code()) || attempt >= opts.MaxRetries {
			return zero, fromGRPCError(err)
		}

		attempt++
		jitter := time.Duration(rand.Int63n(50)) * time.Millisecond
		select {
		case <-ctx.Done():
			return zero, ctx.Err()
		case <-time.After(backoff + jitter):
		}
		backoff = time.Duration(math.Min(
			float64(backoff)*opts.BackoffMultiplier,
			float64(opts.MaxBackoff)))
	}
}
