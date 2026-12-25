package di

import (
	"context"
	"errors"

	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/jrjohn/arcana-cloud-go/internal/config"
	"github.com/jrjohn/arcana-cloud-go/internal/domain/entity"
	"github.com/jrjohn/arcana-cloud-go/internal/domain/service"
	"github.com/jrjohn/arcana-cloud-go/internal/middleware"
	"github.com/jrjohn/arcana-cloud-go/internal/plugin/manager"
	"github.com/jrjohn/arcana-cloud-go/internal/plugin/mount"
	"github.com/jrjohn/arcana-cloud-go/internal/security"
)

// PluginModule provides plugin system dependencies
var PluginModule = fx.Module("plugin",
	fx.Provide(
		providePluginManager,
		provideEventPublisher,
		providePluginMounter,
		providePluginRuntime,
	),
)

// PluginRuntime ties the native plugins to the application lifecycle. Depend on
// it to start after the plugins and stop before them.
type PluginRuntime struct{}

func providePluginManager(cfg *config.PluginConfig, logger *zap.Logger) *manager.Manager {
	return manager.NewManager(manager.Config{
		Dir:           cfg.PluginsDirectory,
		AllowedSHA256: cfg.AllowedSHA256,
		CallTimeout:   cfg.CallTimeout,
	}, logger.Named("plugin"))
}

func provideEventPublisher(pm *manager.Manager) service.EventPublisher {
	return pm
}

func providePluginMounter(auth *middleware.AuthMiddleware, sec *security.SecurityService, pm *manager.Manager, logger *zap.Logger) *mount.Mounter {
	return mount.New(auth, sec, pm.IsStarted, logger.Named("plugin"))
}

func providePluginRuntime(
	lc fx.Lifecycle,
	pm *manager.Manager,
	mounter *mount.Mounter,
	registry service.PluginService,
	cfg *config.PluginConfig,
	logger *zap.Logger,
) *PluginRuntime {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if cfg.HotReload {
				logger.Warn("plugin.hot_reload is not implemented and has no effect: Go cannot unload plugins")
			}
			if !cfg.Enabled || !cfg.AutoLoad {
				logger.Info("Native plugins are off (plugin.enabled and plugin.auto_load must both be true)")
				return nil
			}
			logger.Warn("Native plugins are on: they run in this process without a sandbox")
			started := pm.Boot(ctx, registryGate(registry), mounter)
			logger.Info("Native plugins started", zap.Int("count", started))
			return nil
		},
		OnStop: func(ctx context.Context) error {
			pm.Shutdown(ctx)
			return nil
		},
	})
	return &PluginRuntime{}
}

// registryGate makes the plugin registry decide about files installed through
// its API: only ENABLED ones run. A file the registry does not know was placed
// there by the operator and runs.
func registryGate(registry service.PluginService) manager.Gate {
	return func(ctx context.Context, fileKey string) (manager.Decision, error) {
		registered, err := registry.GetByKey(ctx, fileKey)
		if errors.Is(err, service.ErrPluginNotFound) {
			return manager.Decision{Run: true}, nil
		}
		if err != nil {
			return manager.Decision{}, err
		}
		return manager.Decision{
			Run:    registered.State == string(entity.PluginStateEnabled),
			Reason: "registry state is " + registered.State,
			Config: registered.Config,
		}, nil
	}
}
