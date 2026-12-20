package di

import (
	"context"

	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/jrjohn/arcana-cloud-go/internal/config"
	"github.com/jrjohn/arcana-cloud-go/internal/observability"
)

// ObservabilityModule provides Prometheus metrics and OpenTelemetry tracing.
var ObservabilityModule = fx.Module("observability",
	fx.Provide(provideObservabilityConfig),
	fx.Provide(provideMetricsProvider),
	fx.Provide(provideTracingProvider),
)

func provideObservabilityConfig(cfg *config.Config) *config.ObservabilityConfig {
	return &cfg.Observability
}

func provideMetricsProvider(lc fx.Lifecycle, app *config.AppConfig, cfg *config.ObservabilityConfig, logger *zap.Logger) (*observability.MetricsProvider, error) {
	mp, err := observability.NewMetricsProvider(&observability.MetricsConfig{
		Enabled:        cfg.MetricsEnabled,
		ServiceName:    app.Name,
		PrometheusPath: cfg.MetricsPath,
	}, logger)
	if err != nil {
		return nil, err
	}
	lc.Append(fx.Hook{OnStop: func(ctx context.Context) error { return mp.Shutdown(ctx) }})
	return mp, nil
}

func provideTracingProvider(lc fx.Lifecycle, app *config.AppConfig, cfg *config.ObservabilityConfig, logger *zap.Logger) (*observability.TracingProvider, error) {
	tc := observability.DefaultTracingConfig()
	tc.Enabled = cfg.TracingEnabled
	tc.ServiceName = app.Name
	tc.ServiceVersion = app.Version
	tc.Environment = app.Environment
	tc.ExporterType = cfg.TraceExporter
	tc.OTLPEndpoint = cfg.OTLPEndpoint
	tc.SamplingRate = cfg.SamplingRate
	tp, err := observability.NewTracingProvider(tc, logger)
	if err != nil {
		return nil, err
	}
	lc.Append(fx.Hook{OnStop: func(ctx context.Context) error { return tp.Shutdown(ctx) }})
	return tp, nil
}
