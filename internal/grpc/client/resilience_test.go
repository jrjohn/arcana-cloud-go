package client

import (
	"context"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/jrjohn/arcana-cloud-go/api/proto/pb"
	"github.com/jrjohn/arcana-cloud-go/internal/resilience"
)

// flakyUserService fails the first `fail` calls with code, then succeeds.
type flakyUserService struct {
	pb.UnimplementedUserServiceServer
	calls atomic.Int32
	fail  atomic.Int32
	code  codes.Code
}

func (s *flakyUserService) GetUser(context.Context, *pb.GetUserRequest) (*pb.UserResponse, error) {
	s.calls.Add(1)
	if s.fail.Load() > 0 {
		s.fail.Add(-1)
		return nil, status.Error(s.code, "injected")
	}
	return &pb.UserResponse{}, nil
}

// startServer runs a real gRPC server on loopback and returns a client
// built through NewGRPCClient with the given policies.
func startServer(t *testing.T, svc *flakyUserService, cb *resilience.CircuitBreaker, retry *resilience.RetryConfig) *GRPCClient {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := grpc.NewServer()
	pb.RegisterUserServiceServer(srv, svc)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	cfg := DefaultClientConfig("127.0.0.1", lis.Addr().(*net.TCPAddr).Port)
	cfg.CircuitBreaker = cb
	cfg.Retry = retry
	c, err := NewGRPCClient(cfg, zap.NewNop())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func fastRetry(attempts int) *resilience.RetryConfig {
	rc := resilience.DefaultRetryConfig()
	rc.MaxAttempts = attempts
	rc.InitialInterval = time.Millisecond
	rc.MaxInterval = 2 * time.Millisecond
	rc.ShouldRetry = IsTransient
	return rc
}

func getUser(c *GRPCClient) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := c.UserServiceClient().GetUser(ctx, &pb.GetUserRequest{})
	return err
}

func TestRetry_TransientErrorRetriedUntilSuccess(t *testing.T) {
	svc := &flakyUserService{code: codes.Unavailable}
	svc.fail.Store(2)
	c := startServer(t, svc, nil, fastRetry(3))

	if err := getUser(c); err != nil {
		t.Fatalf("want success after retries, got %v", err)
	}
	if n := svc.calls.Load(); n != 3 {
		t.Fatalf("server saw %d calls, want 3 (2 failures + 1 success)", n)
	}
}

// Control: a business error is not retried.
func TestRetry_NonTransientErrorNotRetried(t *testing.T) {
	svc := &flakyUserService{code: codes.NotFound}
	svc.fail.Store(2)
	c := startServer(t, svc, nil, fastRetry(3))

	if err := getUser(c); status.Code(err) != codes.NotFound {
		t.Fatalf("want NotFound, got %v", err)
	}
	if n := svc.calls.Load(); n != 1 {
		t.Fatalf("server saw %d calls, want 1", n)
	}
}

// Control: no retry policy → the transient failure reaches the caller.
func TestRetry_DisabledTransientErrorNotRetried(t *testing.T) {
	svc := &flakyUserService{code: codes.Unavailable}
	svc.fail.Store(1)
	c := startServer(t, svc, nil, nil)

	if err := getUser(c); status.Code(err) != codes.Unavailable {
		t.Fatalf("want Unavailable, got %v", err)
	}
	if n := svc.calls.Load(); n != 1 {
		t.Fatalf("server saw %d calls, want 1", n)
	}
}

func TestCircuitBreaker_OpensFailsFastThenRecovers(t *testing.T) {
	cfg := resilience.DefaultCircuitBreakerConfig("test")
	cfg.FailureThreshold = 3
	cfg.SuccessThreshold = 1
	cfg.MaxHalfOpenRequests = 1
	cfg.Timeout = 50 * time.Millisecond
	cb := resilience.NewCircuitBreaker(cfg, zap.NewNop())

	svc := &flakyUserService{code: codes.Unavailable}
	svc.fail.Store(1000)
	c := startServer(t, svc, cb, nil)

	for range 3 {
		if err := getUser(c); status.Code(err) != codes.Unavailable {
			t.Fatalf("want Unavailable from server, got %v", err)
		}
	}
	if cb.State() != resilience.StateOpen {
		t.Fatalf("breaker state %v after 3 failures, want OPEN", cb.State())
	}

	// Open: fails fast without reaching the server.
	before := svc.calls.Load()
	err := getUser(c)
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("open breaker: want Unavailable, got %v", err)
	}
	if svc.calls.Load() != before {
		t.Fatalf("open breaker let a call through (%d -> %d)", before, svc.calls.Load())
	}

	// Downstream recovers; after the open timeout a half-open probe closes it.
	svc.fail.Store(0)
	time.Sleep(80 * time.Millisecond)
	if err := getUser(c); err != nil {
		t.Fatalf("half-open probe: %v", err)
	}
	if cb.State() != resilience.StateClosed {
		t.Fatalf("breaker state %v after successful probe, want CLOSED", cb.State())
	}
}

// Control: business errors (downstream answered) never open the breaker.
func TestCircuitBreaker_BusinessErrorsDoNotOpen(t *testing.T) {
	cfg := resilience.DefaultCircuitBreakerConfig("test")
	cfg.FailureThreshold = 2
	cb := resilience.NewCircuitBreaker(cfg, zap.NewNop())
	svc := &flakyUserService{code: codes.NotFound}
	svc.fail.Store(1000)
	c := startServer(t, svc, cb, nil)

	for range 5 {
		_ = getUser(c)
	}
	if cb.State() != resilience.StateClosed || svc.calls.Load() != 5 {
		t.Fatalf("state %v calls %d, want CLOSED and 5", cb.State(), svc.calls.Load())
	}
}
