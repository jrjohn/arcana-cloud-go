// Package manager runs native Go plugins: it verifies and loads the shared
// objects, drives their lifecycle, and delivers application events to them.
//
// Native plugins run inside the server process, without a sandbox. The manager
// contains errors, panics and hangs on the calls it makes into a plugin; it
// cannot contain a panic in a goroutine the plugin starts, os.Exit, memory
// corruption or deliberate misuse.
package manager

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"

	pluginapi "github.com/jrjohn/arcana-cloud-go/internal/plugin/api"
)

// PluginState represents the state of a managed plugin
type PluginState string

const (
	StateLoaded  PluginState = "LOADED"
	StateStarted PluginState = "STARTED"
	StateStopped PluginState = "STOPPED"
	StateError   PluginState = "ERROR"
)

const (
	errFmtPluginNotFound = "plugin %s not found"
	defaultCallTimeout   = 5 * time.Second
	pluginExt            = ".so"
)

// keyPattern keeps plugin keys safe to use as a URL path segment.
var keyPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,99}$`)

// errMountClosed is returned when a plugin that never mounted its extension
// points is started after boot: the HTTP router is immutable while serving.
var errMountClosed = errors.New("extension points can only be mounted at server startup; restart the server")

// ManagedPlugin represents a loaded plugin
type ManagedPlugin struct {
	Info   pluginapi.PluginInfo
	Plugin pluginapi.Plugin
	State  PluginState
	Path   string
	Error  error
	Config map[string]any

	mounted bool
	sub     *subscription
}

// Config configures a Manager.
type Config struct {
	// Dir is scanned (not recursively) for *.so files.
	Dir string
	// AllowedSHA256 lists the hex digests of the files that may be loaded.
	// A file that is not listed is never opened; an empty list loads nothing.
	AllowedSHA256 []string
	// CallTimeout bounds each lifecycle call into a plugin.
	CallTimeout time.Duration
}

// Decision is the answer of a Gate for one plugin file.
type Decision struct {
	Run    bool
	Reason string // logged when Run is false
	Config map[string]any
}

// Gate decides whether the plugin file <fileKey>.so may run. A Gate error
// means "do not run".
type Gate func(ctx context.Context, fileKey string) (Decision, error)

// Mounter connects a started plugin to the server. Prepare only calls into the
// plugin and validates; the returned commit applies the result and must not
// fail, so a rejected plugin leaves nothing behind.
type Mounter interface {
	Prepare(info pluginapi.PluginInfo, p pluginapi.Plugin) (commit func(), err error)
}

// Manager manages plugin lifecycle
type Manager struct {
	cfg     Config
	allowed map[string]struct{}
	logger  *zap.Logger
	open    func(path string) (pluginapi.Plugin, error)
	native  bool // this binary can open shared objects

	lifecycle sync.Mutex // serializes load/start/stop; held while calling plugins
	mounter   Mounter    // guarded by lifecycle; nil outside Boot

	mu      sync.RWMutex // guards plugins, order and ManagedPlugin fields; never held while calling plugins
	plugins map[string]*ManagedPlugin
	order   []string // start order
}

// NewManager creates a new plugin manager
func NewManager(cfg Config, logger *zap.Logger) *Manager {
	if cfg.CallTimeout <= 0 {
		cfg.CallTimeout = defaultCallTimeout
	}
	m := &Manager{
		cfg:     cfg,
		allowed: make(map[string]struct{}, len(cfg.AllowedSHA256)),
		logger:  logger,
		open:    openNative,
		native:  nativeSupported,
		plugins: make(map[string]*ManagedPlugin),
	}
	for _, d := range cfg.AllowedSHA256 {
		d = strings.ToLower(strings.TrimSpace(d))
		if !digestPattern.MatchString(d) {
			logger.Error("ignoring malformed entry in plugin.allowed_sha256", zap.String("entry", d))
			continue
		}
		m.allowed[d] = struct{}{}
	}
	return m
}

// Boot loads, starts and mounts every permitted plugin in the directory and
// returns how many are running. It never fails: a plugin that cannot be run is
// logged and left out. It uses at most half of the time left in ctx so that
// slow plugins cannot use up the server's startup budget.
func (m *Manager) Boot(ctx context.Context, gate Gate, mounter Mounter) int {
	m.lifecycle.Lock()
	defer m.lifecycle.Unlock()

	if !m.native {
		m.logger.Error("this server binary cannot load native plugins: no plugin will run. " +
			"Build it with CGO_ENABLED=1 on Linux or macOS, or use the image from Dockerfile.plugins")
		return 0
	}
	m.logger.Info("this server binary can load native plugins", zap.String("dir", m.cfg.Dir))

	if deadline, ok := ctx.Deadline(); ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Until(deadline)/2)
		defer cancel()
	}
	m.mounter = mounter
	defer func() { m.mounter = nil }()

	entries, err := os.ReadDir(m.cfg.Dir)
	if err != nil {
		m.logger.Error("cannot read plugins directory", zap.String("dir", m.cfg.Dir), zap.Error(err))
		return 0
	}

	started := 0
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != pluginExt {
			continue
		}
		path := filepath.Join(m.cfg.Dir, entry.Name())
		if err := m.bootFile(ctx, path, gate); err != nil {
			m.logger.Error("plugin not running", zap.String("path", path), zap.Error(err))
			continue
		}
		if m.IsStarted(m.keyByPath(path)) {
			started++
		}
	}
	return started
}

func (m *Manager) bootFile(ctx context.Context, path string, gate Gate) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("plugin startup time budget used up: %w", err)
	}
	decision, err := gate(ctx, strings.TrimSuffix(filepath.Base(path), pluginExt))
	if err != nil {
		return fmt.Errorf("cannot check plugin registry: %w", err)
	}
	if !decision.Run {
		m.logger.Info("plugin skipped", zap.String("path", path), zap.String("reason", decision.Reason))
		return nil
	}
	key, err := m.load(ctx, path)
	if err != nil {
		return err
	}
	return m.start(ctx, key, decision.Config)
}

func (m *Manager) keyByPath(path string) string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for key, p := range m.plugins {
		if p.Path == path {
			return key
		}
	}
	return ""
}

// load verifies and opens the file and records the plugin under its own key.
func (m *Manager) load(ctx context.Context, path string) (string, error) {
	verified, cleanup, err := m.verifiedCopy(path)
	if err != nil {
		return "", err
	}
	defer cleanup()

	var (
		p    pluginapi.Plugin
		info pluginapi.PluginInfo
	)
	if err := m.call(ctx, "load", func(context.Context) error {
		opened, err := m.open(verified)
		if err != nil {
			return err
		}
		i := opened.Info()
		p, info = opened, i
		return nil
	}); err != nil {
		return "", err
	}

	if !keyPattern.MatchString(info.Key) {
		return "", fmt.Errorf("invalid plugin key %q: want %s", info.Key, keyPattern)
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if other, exists := m.plugins[info.Key]; exists {
		return "", fmt.Errorf("plugin key %s is already used by %s", info.Key, other.Path)
	}
	m.plugins[info.Key] = &ManagedPlugin{Info: info, Plugin: p, State: StateLoaded, Path: path}
	m.logger.Info("plugin loaded",
		zap.String("key", info.Key), zap.String("name", info.Name), zap.String("version", info.Version))
	return info.Key, nil
}

// StartPlugin starts a loaded plugin
func (m *Manager) StartPlugin(ctx context.Context, key string, config map[string]any) error {
	m.lifecycle.Lock()
	defer m.lifecycle.Unlock()
	return m.start(ctx, key, config)
}

func (m *Manager) start(ctx context.Context, key string, config map[string]any) error {
	managed, exists := m.GetPlugin(key)
	if !exists {
		return fmt.Errorf(errFmtPluginNotFound, key)
	}
	if managed.State == StateStarted {
		return nil
	}
	if !managed.mounted && m.mounter == nil {
		return errMountClosed
	}
	if config == nil {
		config = map[string]any{}
	}

	if err := m.call(ctx, "init", func(ctx context.Context) error { return managed.Plugin.Init(ctx, config) }); err != nil {
		return m.fail(key, err)
	}
	if err := m.call(ctx, "start", managed.Plugin.Start); err != nil {
		return m.fail(key, err)
	}

	commit, sub, err := m.prepare(ctx, managed)
	if err != nil {
		if stopErr := m.call(ctx, "stop", managed.Plugin.Stop); stopErr != nil {
			m.logger.Error("error stopping rejected plugin", zap.String("key", key), zap.Error(stopErr))
		}
		return m.fail(key, err)
	}
	commit()
	if sub != nil {
		go sub.run()
	}

	m.update(key, func(p *ManagedPlugin) {
		p.State, p.Error, p.Config, p.mounted, p.sub = StateStarted, nil, config, true, sub
		m.order = append(slices.DeleteFunc(m.order, func(k string) bool { return k == key }), key)
	})
	m.warnUnsupported(managed)
	m.logger.Info("plugin started", zap.String("key", key))
	return nil
}

// prepare collects the plugin's extension points. A plugin that is started
// again keeps the routes and middleware it mounted at boot.
func (m *Manager) prepare(ctx context.Context, managed *ManagedPlugin) (func(), *subscription, error) {
	type prepared struct {
		commit func()
		sub    *subscription
	}
	result := make(chan prepared, 1)
	mounter := m.mounter
	err := m.call(ctx, "mount", func(context.Context) error {
		out := prepared{commit: func() {}, sub: newSubscription(managed, m.cfg.CallTimeout, m.logger)}
		if !managed.mounted {
			commit, err := mounter.Prepare(managed.Info, managed.Plugin)
			if err != nil {
				return err
			}
			out.commit = commit
		}
		result <- out
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	out := <-result
	return out.commit, out.sub, nil
}

// warnUnsupported says so when a plugin offers an extension point the server
// does not consume, instead of dropping it silently.
func (m *Manager) warnUnsupported(managed *ManagedPlugin) {
	var unsupported []string
	if _, ok := managed.Plugin.(pluginapi.ServicePlugin); ok {
		unsupported = append(unsupported, "services")
	}
	if _, ok := managed.Plugin.(pluginapi.ScheduledJobPlugin); ok {
		unsupported = append(unsupported, "scheduled jobs")
	}
	if _, ok := managed.Plugin.(pluginapi.SSRViewPlugin); ok {
		unsupported = append(unsupported, "SSR views")
	}
	if len(unsupported) > 0 {
		m.logger.Warn("plugin extension points are not supported and will not be used",
			zap.String("key", managed.Info.Key), zap.Strings("extension_points", unsupported))
	}
}

// StopPlugin stops a running plugin. Its routes answer 404 and its middleware
// is skipped until it is started again.
func (m *Manager) StopPlugin(ctx context.Context, key string) error {
	m.lifecycle.Lock()
	defer m.lifecycle.Unlock()
	return m.stop(ctx, key)
}

func (m *Manager) stop(ctx context.Context, key string) error {
	managed, exists := m.GetPlugin(key)
	if !exists {
		return fmt.Errorf(errFmtPluginNotFound, key)
	}
	if managed.State != StateStarted {
		return nil
	}

	// Unmount first: no new request or event reaches a stopping plugin.
	m.update(key, func(p *ManagedPlugin) { p.State, p.sub = StateStopped, nil })
	if managed.sub != nil {
		managed.sub.close(ctx, m.cfg.CallTimeout)
	}
	if err := m.call(ctx, "stop", managed.Plugin.Stop); err != nil {
		return m.fail(key, err)
	}
	m.logger.Info("plugin stopped", zap.String("key", key))
	return nil
}

// Shutdown stops all running plugins in reverse start order. Failures are
// logged and do not keep the other plugins from being stopped.
func (m *Manager) Shutdown(ctx context.Context) {
	m.lifecycle.Lock()
	defer m.lifecycle.Unlock()

	m.mu.RLock()
	order := slices.Clone(m.order)
	m.mu.RUnlock()
	for _, key := range slices.Backward(order) {
		if err := m.stop(ctx, key); err != nil {
			m.logger.Error("error stopping plugin during shutdown", zap.String("key", key), zap.Error(err))
		}
	}
	m.logger.Info("plugin manager shutdown complete")
}

// IsStarted reports whether the plugin is running.
func (m *Manager) IsStarted(key string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.plugins[key]
	return ok && p.State == StateStarted
}

// GetPlugin returns a snapshot of a managed plugin by key
func (m *Manager) GetPlugin(key string) (*ManagedPlugin, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	managed, exists := m.plugins[key]
	if !exists {
		return nil, false
	}
	snapshot := *managed
	return &snapshot, true
}

// ListPlugins returns snapshots of all managed plugins, sorted by key
func (m *Manager) ListPlugins() []*ManagedPlugin {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]*ManagedPlugin, 0, len(m.plugins))
	for _, managed := range m.plugins {
		snapshot := *managed
		result = append(result, &snapshot)
	}
	slices.SortFunc(result, func(a, b *ManagedPlugin) int { return strings.Compare(a.Info.Key, b.Info.Key) })
	return result
}

func (m *Manager) update(key string, fn func(*ManagedPlugin)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.plugins[key]; ok {
		fn(p)
	}
}

func (m *Manager) fail(key string, err error) error {
	m.update(key, func(p *ManagedPlugin) { p.State, p.Error = StateError, err })
	return fmt.Errorf("plugin %s: %w", key, err)
}

// call runs one call into plugin code, turning a panic or a hang into an error.
// A call that ignores its context keeps its goroutine: Go cannot kill it.
func (m *Manager) call(ctx context.Context, op string, fn func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, m.cfg.CallTimeout)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				m.logger.Error("panic in plugin", zap.String("op", op), zap.Any("panic", r), zap.ByteString("stack", debug.Stack()))
				done <- fmt.Errorf("panic: %v", r)
			}
		}()
		done <- fn(ctx)
	}()

	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("%s failed: %w", op, err)
		}
		return nil
	case <-ctx.Done():
		return fmt.Errorf("%s did not finish in time: %w", op, ctx.Err())
	}
}
