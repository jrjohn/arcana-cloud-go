package di

import (
	"go.uber.org/fx"
	"go.uber.org/zap"
	"google.golang.org/grpc"

	"github.com/jrjohn/arcana-cloud-go/internal/config"
	grpcclient "github.com/jrjohn/arcana-cloud-go/internal/grpc/client"
	"github.com/jrjohn/arcana-cloud-go/internal/observability"
	"github.com/jrjohn/arcana-cloud-go/internal/resilience"
)

// ResilienceModule provides the policies applied to outbound inter-layer
// gRPC clients (circuit breaker, retry, client tracing).
var ResilienceModule = fx.Module("resilience",
	fx.Provide(provideResilienceConfig),
	fx.Provide(provideClientPolicies),
)

// ClientPolicies is what every inter-layer gRPC client is built with.
type ClientPolicies struct {
	Breaker      *config.CircuitBreakerConfig
	Retry        *resilience.RetryConfig
	Interceptors []grpc.UnaryClientInterceptor
	logger       *zap.Logger
}

func provideResilienceConfig(cfg *config.Config) *config.ResilienceConfig {
	return &cfg.Resilience
}

// The tracing provider is a dependency so the global tracer provider is
// installed before client interceptors are built.
func provideClientPolicies(cfg *config.ResilienceConfig, app *config.AppConfig, _ *observability.TracingProvider, logger *zap.Logger) *ClientPolicies {
	p := &ClientPolicies{
		Interceptors: []grpc.UnaryClientInterceptor{observability.UnaryClientInterceptor(app.Name)},
		logger:       logger,
	}
	if cfg.CircuitBreaker.Enabled {
		cb := cfg.CircuitBreaker
		p.Breaker = &cb
	}
	if cfg.Retry.Enabled && cfg.Retry.MaxAttempts > 1 {
		rc := resilience.DefaultRetryConfig()
		rc.MaxAttempts = cfg.Retry.MaxAttempts
		rc.InitialInterval = cfg.Retry.InitialInterval
		rc.MaxInterval = cfg.Retry.MaxInterval
		rc.ShouldRetry = grpcclient.IsTransient
		p.Retry = rc
	}
	return p
}

// attachClientPolicies gives one client its own breaker (named after the
// target layer) plus the shared retry policy and interceptors.
func attachClientPolicies(clientConfig *grpcclient.GRPCClientConfig, p *ClientPolicies, name string) {
	if p == nil {
		return
	}
	clientConfig.UnaryInterceptors = p.Interceptors
	clientConfig.Retry = p.Retry
	if p.Breaker != nil {
		bc := resilience.DefaultCircuitBreakerConfig("grpc-client:" + name)
		bc.FailureThreshold = p.Breaker.FailureThreshold
		bc.SuccessThreshold = p.Breaker.SuccessThreshold
		bc.Timeout = p.Breaker.OpenTimeout
		bc.MaxHalfOpenRequests = max(bc.SuccessThreshold, 1)
		clientConfig.CircuitBreaker = resilience.NewCircuitBreaker(bc, p.logger)
	}
}
