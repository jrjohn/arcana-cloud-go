package client

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/jrjohn/arcana-cloud-go/internal/resilience"
)

// IsTransient reports whether a gRPC error is worth retrying and counts as a
// downstream failure for the circuit breaker. Business errors (NotFound,
// InvalidArgument, Unauthenticated, ...) are neither: the downstream answered.
func IsTransient(err error) bool {
	switch status.Code(err) {
	case codes.Unavailable, codes.DeadlineExceeded, codes.ResourceExhausted, codes.Aborted:
		return true
	default:
		return false
	}
}

// ResilienceUnaryClientInterceptor wraps every outbound unary call in a
// circuit breaker (outer) and a retry loop (inner). Either may be nil to
// disable it. Each attempt fails fast (WaitForReady(false)). When the breaker is open the call fails fast with Unavailable
// without touching the network.
func ResilienceUnaryClientInterceptor(cb *resilience.CircuitBreaker, retry *resilience.RetryConfig) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		// Fail fast instead of blocking until the connection is ready, so an
		// unreachable layer surfaces as Unavailable to retry and the breaker.
		callOpts := append(append([]grpc.CallOption{}, opts...), grpc.WaitForReady(false))
		call := func(ctx context.Context) error {
			return invoker(ctx, method, req, reply, cc, callOpts...)
		}
		attempt := call
		if retry != nil {
			attempt = func(ctx context.Context) error { return resilience.Retry(ctx, retry, call) }
		}
		if cb == nil {
			return attempt(ctx)
		}
		// Only transient failures trip the breaker; business errors pass
		// through it as successes and are returned unchanged.
		var callErr error
		err := cb.Execute(ctx, func(ctx context.Context) error {
			callErr = attempt(ctx)
			if callErr != nil && IsTransient(callErr) {
				return callErr
			}
			return nil
		})
		if err != nil && callErr == nil {
			return status.Errorf(codes.Unavailable, "%s: %v", method, err)
		}
		return callErr
	}
}
