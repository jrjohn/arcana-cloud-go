package di

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/fx"
	"go.uber.org/fx/fxtest"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/jrjohn/arcana-cloud-go/api/proto/pb"
	"github.com/jrjohn/arcana-cloud-go/internal/config"
	"github.com/jrjohn/arcana-cloud-go/internal/domain/entity"
	"github.com/jrjohn/arcana-cloud-go/internal/domain/repository"
	serviceimpl "github.com/jrjohn/arcana-cloud-go/internal/domain/service/impl"
	"github.com/jrjohn/arcana-cloud-go/internal/health"
	"github.com/jrjohn/arcana-cloud-go/internal/jobs"
	"github.com/jrjohn/arcana-cloud-go/internal/jobs/handler"
	"github.com/jrjohn/arcana-cloud-go/internal/jobs/scheduler"
	"github.com/jrjohn/arcana-cloud-go/internal/testutil"
	"github.com/jrjohn/arcana-cloud-go/internal/testutil/mocks"
)

// The parts have their own tests. These check that the server connects them.

// Starting the application starts the workers and the scheduler, and they go on when the start is
// over and its context has ended.
func TestJobs_WorkersAndSchedulerStartWithTheServer(t *testing.T) {
	testutil.SkipIfNoRedis(t)
	client := testutil.NewTestRedisClient(t, testutil.DefaultTestConfig())

	tokens := mocks.NewMockRefreshTokenRepository()
	var service jobs.Service
	var sched *scheduler.Scheduler
	app := fxtest.New(t, fx.NopLogger,
		fx.Supply(client),
		fx.Provide(func() repository.RefreshTokenRepository { return tokens }, serviceimpl.NewMaintenanceService),
		fx.Provide(zap.NewNop, provideJobQueue, provideLockManager, provideWorkerPool, provideScheduler,
			provideJobService, provideHandlerRegistry),
		fx.Invoke(RegisterJobHandlers, RegisterScheduledJobs, startJobWorkers),
		fx.Populate(&service, &sched),
	)
	app.RequireStart()
	defer app.RequireStop()

	ctx := context.Background()
	id, err := service.Enqueue(ctx, "email", handler.EmailJobPayload{To: []string{"a@example.com"}, Subject: "hello"})
	if err != nil {
		t.Fatal(err)
	}
	testutil.WaitForCondition(t, 10*time.Second, func() bool {
		job, err := service.GetJob(ctx, id)
		return err == nil && job.Status == jobs.JobStatusCompleted
	}, "the queued job is processed")

	// The daily clean-up really deletes: what expired 31 days ago goes, what expired 29 days ago stays.
	day := 24 * time.Hour
	tokens.AddToken(&entity.RefreshToken{ID: 1, Token: "old", ExpiresAt: time.Now().Add(-31 * day)})
	tokens.AddToken(&entity.RefreshToken{ID: 2, Token: "recent", ExpiresAt: time.Now().Add(-29 * day)})
	tokens.AddToken(&entity.RefreshToken{ID: 3, Token: "valid", ExpiresAt: time.Now().Add(day)})
	for _, job := range sched.ListScheduledJobs() {
		if job.Name != "daily-token-cleanup" {
			continue
		}
		if _, err := service.Enqueue(ctx, job.JobType, job.Payload); err != nil {
			t.Fatal(err)
		}
	}
	testutil.WaitForCondition(t, 10*time.Second, func() bool {
		old, _ := tokens.GetByToken(ctx, "old")
		return old == nil
	}, "the token that expired long ago is deleted")
	for _, name := range []string{"recent", "valid"} {
		if kept, _ := tokens.GetByToken(ctx, name); kept == nil {
			t.Errorf("token %q was deleted", name)
		}
	}
	testutil.WaitForCondition(t, 10*time.Second, sched.IsLeader, "the scheduler runs and leads")
}

// Every answer of the server's engine carries the CORS headers, a preflight request included.
func TestCORS_AppliedByProductionEngine(t *testing.T) {
	router := testEngine(t, config.ObservabilityConfig{})
	registerHealthRoutes(router, health.Checks{})

	for method, want := range map[string]int{http.MethodGet: http.StatusOK, http.MethodOptions: http.StatusNoContent} {
		request := httptest.NewRequest(method, "/health", nil)
		request.Header.Set("Origin", "https://app.example.com")
		answer := httptest.NewRecorder()
		router.ServeHTTP(answer, request)
		if got := answer.Header().Get("Access-Control-Allow-Origin"); answer.Code != want || got != "https://app.example.com" {
			t.Fatalf("%s: status %d, allowed origin %q", method, answer.Code, got)
		}
	}
}

// brokenTier answers every call with "unavailable" and counts them.
func brokenTier(t *testing.T, calls *atomic.Int32) (host string, port int) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer(grpc.UnknownServiceHandler(func(any, grpc.ServerStream) error {
		calls.Add(1)
		return status.Error(codes.Unavailable, "down")
	}))
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)
	return "127.0.0.1", listener.Addr().(*net.TCPAddr).Port
}

// The clients the layers get retry a failing tier, then stop calling it.
func TestInterLayerClients_RetryAndOpenTheCircuit(t *testing.T) {
	t.Setenv("GRPC_SHARED_SECRET", "test-secret-that-is-at-least-32-characters")
	layer := func(l config.DeploymentLayer) *config.DeploymentConfig {
		return &config.DeploymentConfig{Mode: config.DeploymentLayered, Layer: l, Protocol: config.ProtocolGRPC}
	}
	clients := map[string]func(*GRPCClientConfigs, *ClientPolicies) (pb.UserServiceClient, error){
		"service to repository": func(c *GRPCClientConfigs, p *ClientPolicies) (pb.UserServiceClient, error) {
			client, err := provideRepositoryGRPCClient(c, &config.GRPCConfig{}, layer(config.LayerService), p, zap.NewNop())
			if err != nil {
				return nil, err
			}
			return client.Client.UserServiceClient(), nil
		},
		"controller to service": func(c *GRPCClientConfigs, p *ClientPolicies) (pb.UserServiceClient, error) {
			client, err := provideServiceGRPCClient(c, &config.GRPCConfig{}, layer(config.LayerController), p, zap.NewNop())
			if err != nil {
				return nil, err
			}
			return client.Client.UserServiceClient(), nil
		},
	}
	for name, connect := range clients {
		t.Run(name, func(t *testing.T) {
			var calls atomic.Int32
			host, port := brokenTier(t, &calls)
			policies := provideClientPolicies(resilienceCfg(true, true), &config.AppConfig{Name: "t"}, nil, zap.NewNop())
			users, err := connect(&GRPCClientConfigs{RepositoryHost: host, RepositoryPort: port, ServiceHost: host, ServicePort: port}, policies)
			if err != nil {
				t.Fatal(err)
			}
			call := func() {
				if _, err := users.GetUser(t.Context(), &pb.GetUserRequest{Id: 1}); err == nil {
					t.Fatal("a broken tier answered")
				}
			}
			call()
			if got := calls.Load(); got != 3 {
				t.Fatalf("one call reached the tier %d times, want 3 (retry)", got)
			}
			// The circuit opens after 4 failed calls of 3 attempts each; later calls stay here.
			for range 10 {
				call()
			}
			if got := calls.Load(); got != 12 {
				t.Fatalf("11 calls reached the tier %d times, want 12 (open circuit)", got)
			}
		})
	}
}
