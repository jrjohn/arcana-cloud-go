package di

import (
	"context"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.uber.org/fx/fxtest"
	"go.uber.org/zap"

	"github.com/jrjohn/arcana-cloud-go/internal/config"
	"github.com/jrjohn/arcana-cloud-go/internal/health"
	"github.com/jrjohn/arcana-cloud-go/internal/observability"
)

func testEngine(t *testing.T, obs config.ObservabilityConfig) *gin.Engine {
	t.Helper()
	mp, err := observability.NewMetricsProvider(&observability.MetricsConfig{
		Enabled: obs.MetricsEnabled, ServiceName: "test", PrometheusPath: obs.MetricsPath,
	}, zap.NewNop())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = mp.Shutdown(context.Background()) })
	return provideGinEngine(EngineDeps{
		App:        &config.AppConfig{Name: "test"},
		Server:     &config.ServerConfig{CORSAllowedOrigins: []string{"https://app.example.com"}},
		Resilience: &config.ResilienceConfig{},
		Obs:        &obs,
		Metrics:    mp,
		Tracing:    &observability.TracingProvider{},
		Logger:     zap.NewNop(),
	})
}

func get(r http.Handler, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

// The probes are served by the same engine the server builds at startup
// (provideGinEngine + registerHealthRoutes), so CORS/request-id middleware
// and the routes the k8s manifests hit are exercised together.
func TestHealthProbes_ServedByProductionEngine(t *testing.T) {
	router := testEngine(t, config.ObservabilityConfig{})
	registerHealthRoutes(router, health.Checks{})

	for path, want := range map[string]string{
		"/health":      `{"status":"healthy"}`,
		"/health/live": `{"status":"healthy"}`,
		"/ready":       `{"status":"ready","checks":{}}` + "\n",
	} {
		rec := get(router, path)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d, want 200", path, rec.Code)
		}
		if rec.Body.String() != want {
			t.Fatalf("%s: body %q, want %q", path, rec.Body.String(), want)
		}
		if rec.Header().Get("X-Request-ID") == "" {
			t.Fatalf("%s: request-id middleware not applied", path)
		}
	}
}

// The configured origins reach the CORS middleware of the production engine.
func TestCORS_ConfiguredOriginsOnly(t *testing.T) {
	router := testEngine(t, config.ObservabilityConfig{})
	registerHealthRoutes(router, health.Checks{})

	for origin, want := range map[string]string{
		"https://app.example.com":  "https://app.example.com",
		"https://evil.example.net": "",
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		req.Header.Set("Origin", origin)
		router.ServeHTTP(rec, req)
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != want {
			t.Errorf("origin %s: Allow-Origin = %q, want %q", origin, got, want)
		}
	}
}

// A request through the production engine increments http_requests_total
// on /metrics for that route.
func TestMetrics_RequestIncrementsCounter(t *testing.T) {
	router := testEngine(t, config.ObservabilityConfig{MetricsEnabled: true, MetricsPath: "/metrics"})
	registerHealthRoutes(router, health.Checks{})

	want := `http_route="/health"`
	if body := get(router, "/metrics").Body.String(); strings.Contains(body, want) {
		t.Fatalf("counter for /health present before any request")
	}
	for range 3 {
		get(router, "/health")
	}
	body := get(router, "/metrics").Body.String()
	var line string
	for l := range strings.SplitSeq(body, "\n") {
		if strings.HasPrefix(l, "http_requests_total{") && strings.Contains(l, want) {
			line = l
		}
	}
	if !strings.HasSuffix(line, " 3") {
		t.Fatalf("http_requests_total for /health = %q, want 3\n%s", line, body)
	}
	if !strings.Contains(body, "http_request_duration_seconds_bucket{") {
		t.Fatal("http_request_duration_seconds histogram missing")
	}
}

// Control: metrics disabled → no /metrics route.
func TestMetrics_DisabledHasNoEndpoint(t *testing.T) {
	router := testEngine(t, config.ObservabilityConfig{MetricsEnabled: false, MetricsPath: "/metrics"})
	if rec := get(router, "/metrics"); rec.Code != http.StatusNotFound {
		t.Fatalf("/metrics with metrics disabled: %d, want 404", rec.Code)
	}
}

// A request through the production engine produces a server span.
func TestTracing_RequestProducesSpan(t *testing.T) {
	rec := tracetest.NewSpanRecorder()
	prev := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec)))
	t.Cleanup(func() { otel.SetTracerProvider(prev) })

	router := testEngine(t, config.ObservabilityConfig{})
	registerHealthRoutes(router, health.Checks{})
	get(router, "/health")

	spans := rec.Ended()
	if len(spans) != 1 || spans[0].Name() != "/health" {
		names := make([]string, 0, len(spans))
		for _, s := range spans {
			names = append(names, s.Name())
		}
		t.Fatalf("spans = %v, want one span /health", names)
	}
}

func rateLimitedAPI(t *testing.T, rl config.RateLimitConfig) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	lc := fxtest.NewLifecycle(t)
	api := newAPIGroup(router, provideRateLimiter(lc, &config.ResilienceConfig{RateLimit: rl}))
	lc.RequireStart()
	t.Cleanup(lc.RequireStop)
	api.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })
	return router
}

// /api/v1 is rate limited with the configured quota.
func TestAPIGroup_RateLimited(t *testing.T) {
	router := rateLimitedAPI(t, config.RateLimitConfig{Enabled: true, Rate: 1, Period: time.Hour, Burst: 2})
	codes := []int{get(router, "/api/v1/ping").Code, get(router, "/api/v1/ping").Code, get(router, "/api/v1/ping").Code}
	if codes[0] != 200 || codes[1] != 200 || codes[2] != http.StatusTooManyRequests {
		t.Fatalf("codes = %v, want [200 200 429]", codes)
	}
}

// Control: rate limiting disabled → never 429.
func TestAPIGroup_RateLimitDisabled(t *testing.T) {
	router := rateLimitedAPI(t, config.RateLimitConfig{Enabled: false, Rate: 1, Period: time.Hour, Burst: 2})
	for i := range 5 {
		if c := get(router, "/api/v1/ping").Code; c != http.StatusOK {
			t.Fatalf("request %d: %d, want 200", i+1, c)
		}
	}
}

// The sweeper goroutine starts and stops with the fx lifecycle.
func TestRateLimiter_SweeperStopsWithLifecycle(t *testing.T) {
	before := runtime.NumGoroutine()
	lc := fxtest.NewLifecycle(t)
	rl := provideRateLimiter(lc, &config.ResilienceConfig{RateLimit: config.RateLimitConfig{
		Enabled: true, Rate: 1, Period: time.Second, Burst: 1, IdleTTL: time.Minute,
	}})
	if rl == nil {
		t.Fatal("limiter not provided")
	}
	lc.RequireStart()
	if runtime.NumGoroutine() <= before {
		t.Fatal("sweeper goroutine not started")
	}
	lc.RequireStop()
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before {
		if time.Now().After(deadline) {
			t.Fatalf("goroutines %d > %d after stop: sweeper leaked", runtime.NumGoroutine(), before)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// Control: disabled → no limiter, no goroutine.
func TestRateLimiter_DisabledProvidesNil(t *testing.T) {
	lc := fxtest.NewLifecycle(t)
	if rl := provideRateLimiter(lc, &config.ResilienceConfig{}); rl != nil {
		t.Fatal("limiter provided while disabled")
	}
}
