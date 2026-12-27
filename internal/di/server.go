package di

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/jrjohn/arcana-cloud-go/internal/config"
	grpcctrl "github.com/jrjohn/arcana-cloud-go/internal/controller/grpc"
	httpctrl "github.com/jrjohn/arcana-cloud-go/internal/controller/http"
	"github.com/jrjohn/arcana-cloud-go/internal/grpc/interlayer"
	"github.com/jrjohn/arcana-cloud-go/internal/middleware"
	"github.com/jrjohn/arcana-cloud-go/internal/observability"
	"github.com/jrjohn/arcana-cloud-go/internal/plugin/mount"
)

// HTTPServerModule provides HTTP server dependencies
var HTTPServerModule = fx.Module("http_server",
	fx.Provide(provideRateLimiter),
	fx.Provide(provideGinEngine),
	fx.Provide(provideHTTPServer),
	fx.Provide(provideReadinessChecks),
	fx.Invoke(registerHealthRoutes),
	fx.Invoke(registerHTTPRoutes),
	fx.Invoke(startHTTPServer),
)

// GRPCServerModule provides gRPC server dependencies
var GRPCServerModule = fx.Module("grpc_server",
	fx.Provide(provideGRPCServer),
	fx.Invoke(startGRPCServer),
)

// EngineDeps is what the HTTP engine is assembled from.
type EngineDeps struct {
	fx.In

	App        *config.AppConfig
	Server     *config.ServerConfig
	Resilience *config.ResilienceConfig
	Obs        *config.ObservabilityConfig
	Metrics    *observability.MetricsProvider
	Tracing    *observability.TracingProvider
	Logger     *zap.Logger
}

func provideGinEngine(d EngineDeps) *gin.Engine {
	cfg, logger := d.App, d.Logger
	if !cfg.Debug {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Global middleware
	router.Use(middleware.Recovery(logger))
	router.Use(middleware.RequestID())
	router.Use(middleware.Logger(logger))
	router.Use(middleware.CORS(middleware.DefaultCORSConfig(d.Server.CORSAllowedOrigins...)))
	// d.Tracing is injected so the global tracer provider exists before
	// the middleware is built; with tracing disabled it is a no-op tracer.
	router.Use(observability.TracingMiddleware(cfg.Name))
	if d.Obs.MetricsEnabled {
		router.Use(observability.MetricsMiddleware(d.Metrics))
		router.GET(d.Obs.MetricsPath, gin.WrapH(d.Metrics.Handler()))
	}

	return router
}

// provideRateLimiter returns nil when rate limiting is disabled. Its idle-IP
// sweeper runs for the lifetime of the fx app.
func provideRateLimiter(lc fx.Lifecycle, rcfg *config.ResilienceConfig) *middleware.RateLimiter {
	rl := rcfg.RateLimit
	if !rl.Enabled {
		return nil
	}
	limiter := middleware.NewRateLimiter(middleware.RateLimitConfig{
		Rate: rl.Rate, Period: rl.Period, Burst: rl.Burst, IdleTTL: rl.IdleTTL,
	})
	lc.Append(fx.StartStopHook(limiter.Start, limiter.Stop))
	return limiter
}

// apiMiddleware is applied to every /api/v1 route (not to probes or /metrics).
func apiMiddleware(rl *middleware.RateLimiter) []gin.HandlerFunc {
	if rl == nil {
		return nil
	}
	return []gin.HandlerFunc{rl.Handler()}
}

func provideHTTPServer(cfg *config.ServerConfig, router *gin.Engine) *http.Server {
	return &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Handler:      router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}
}

func provideGRPCServer(cfg *config.GRPCConfig, deployCfg *config.DeploymentConfig, app *config.AppConfig, _ *observability.TracingProvider, logger *zap.Logger) (*grpcctrl.Server, error) {
	// The gRPC port only carries inter-layer traffic. When gRPC is in use the
	// shared secret is mandatory: refuse to start without it.
	if deployCfg.IsGRPC() {
		secret, err := interlayer.LoadSecret()
		if err != nil {
			return nil, err
		}
		serverCfg := *cfg
		serverCfg.SharedSecret = secret
		cfg = &serverCfg
	}
	return grpcctrl.NewServer(cfg, logger, observability.UnaryServerInterceptor(app.Name))
}

// Controllers is a struct that holds all HTTP controllers for fx to inject
type Controllers struct {
	fx.In

	Auth   *httpctrl.AuthController
	User   *httpctrl.UserController
	Plugin *httpctrl.PluginController
	SSR    *httpctrl.SSRController
	Job    *httpctrl.JobController
	APIDoc *httpctrl.OpenAPIController
}

// newAPIGroup returns the /api/v1 group with the API-only middleware.
func newAPIGroup(router *gin.Engine, rl *middleware.RateLimiter) *gin.RouterGroup {
	return router.Group("/api/v1", apiMiddleware(rl)...)
}

func registerHTTPRoutes(router *gin.Engine, rl *middleware.RateLimiter, plugins *mount.Mounter, controllers Controllers) {
	// Generated OpenAPI document (unauthenticated, JSON only)
	controllers.APIDoc.RegisterRoutes(router)

	// API routes
	api := newAPIGroup(router, rl)
	api.Use(plugins.Middleware())
	plugins.Attach(api)

	controllers.Auth.RegisterRoutes(api)
	controllers.User.RegisterRoutes(api)
	controllers.Plugin.RegisterRoutes(api)
	controllers.SSR.RegisterRoutes(api)
	controllers.Job.RegisterRoutes(api)
}

// startHTTPServer takes the PluginRuntime so that its hooks are registered first:
// plugins are mounted before the server accepts requests (Gin routes must not
// change while serving) and stopped after it has drained them.
func startHTTPServer(lc fx.Lifecycle, _ *PluginRuntime, server *http.Server, cfg *config.DeploymentConfig, logger *zap.Logger) {
	// Always start HTTP server for health endpoints
	// In layered mode, non-controller layers only serve /health and /ready
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			logger.Info("Starting HTTP server", zap.String("address", server.Addr))
			go func() {
				if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					logger.Error("HTTP server error", zap.Error(err))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.Info("Stopping HTTP server")
			return server.Shutdown(ctx)
		},
	})
}

func startGRPCServer(lc fx.Lifecycle, server *grpcctrl.Server, cfg *config.DeploymentConfig, logger *zap.Logger) {
	if !cfg.IsServiceLayer() || !cfg.IsGRPC() {
		return
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				if err := server.Start(); err != nil {
					logger.Error("gRPC server error", zap.Error(err))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			server.Stop()
			return nil
		},
	})
}
