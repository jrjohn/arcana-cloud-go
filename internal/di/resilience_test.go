package di

import (
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/jrjohn/arcana-cloud-go/internal/config"
	grpcclient "github.com/jrjohn/arcana-cloud-go/internal/grpc/client"
)

func resilienceCfg(cb, retry bool) *config.ResilienceConfig {
	return &config.ResilienceConfig{
		CircuitBreaker: config.CircuitBreakerConfig{Enabled: cb, FailureThreshold: 4, SuccessThreshold: 2, OpenTimeout: time.Second},
		Retry:          config.RetryConfig{Enabled: retry, MaxAttempts: 3, InitialInterval: time.Millisecond, MaxInterval: time.Millisecond},
	}
}

// The policies built from config are what the inter-layer clients get.
func TestClientPolicies_AttachedToInterLayerClient(t *testing.T) {
	p := provideClientPolicies(resilienceCfg(true, true), &config.AppConfig{Name: "t"}, nil, zap.NewNop())
	cc := grpcclient.DefaultClientConfig("localhost", 1)
	attachClientPolicies(cc, p, "repo")

	if cc.CircuitBreaker == nil || cc.Retry == nil || cc.Retry.MaxAttempts != 3 || len(cc.UnaryInterceptors) != 1 {
		t.Fatalf("policies not attached: cb=%v retry=%+v interceptors=%d", cc.CircuitBreaker, cc.Retry, len(cc.UnaryInterceptors))
	}
}

// Control: disabled in config → client has no breaker / retry.
func TestClientPolicies_DisabledByConfig(t *testing.T) {
	p := provideClientPolicies(resilienceCfg(false, false), &config.AppConfig{Name: "t"}, nil, zap.NewNop())
	cc := grpcclient.DefaultClientConfig("localhost", 1)
	attachClientPolicies(cc, p, "repo")
	if cc.CircuitBreaker != nil || cc.Retry != nil {
		t.Fatalf("disabled policies still attached: cb=%v retry=%v", cc.CircuitBreaker, cc.Retry)
	}
}
