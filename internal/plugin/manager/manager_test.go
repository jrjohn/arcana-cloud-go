package manager

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	pluginapi "github.com/jrjohn/arcana-cloud-go/internal/plugin/api"
)

// fakePlugin's hooks default to doing nothing successfully.
type fakePlugin struct {
	key         string
	init, start func(context.Context) error
	stop        func(context.Context) error
	config      map[string]any
}

func (p *fakePlugin) Info() pluginapi.PluginInfo { return pluginapi.PluginInfo{Key: p.key} }
func (p *fakePlugin) Init(ctx context.Context, config map[string]any) error {
	p.config = config
	return hook(ctx, p.init)
}
func (p *fakePlugin) Start(ctx context.Context) error { return hook(ctx, p.start) }
func (p *fakePlugin) Stop(ctx context.Context) error  { return hook(ctx, p.stop) }
func (p *fakePlugin) Health(context.Context) (pluginapi.HealthStatus, error) {
	return pluginapi.HealthStatus{}, nil
}

func hook(ctx context.Context, fn func(context.Context) error) error {
	if fn == nil {
		return nil
	}
	return fn(ctx)
}

type listenerPlugin struct {
	fakePlugin
	events []string
	handle func(context.Context, pluginapi.Event) error
}

func (p *listenerPlugin) Events() []string { return p.events }
func (p *listenerPlugin) HandleEvent(ctx context.Context, e pluginapi.Event) error {
	return p.handle(ctx, e)
}

type mounterFunc func(pluginapi.PluginInfo) (func(), error)

func (f mounterFunc) Prepare(info pluginapi.PluginInfo, _ pluginapi.Plugin) (func(), error) {
	return f(info)
}

var (
	noMount  = mounterFunc(func(pluginapi.PluginInfo) (func(), error) { return func() {}, nil })
	allowAll = Gate(func(context.Context, string) (Decision, error) { return Decision{Run: true}, nil })
)

// newTestManager puts one file per plugin (0.so, 1.so, ...) in the directory
// and opens them as the given fakes.
func newTestManager(t *testing.T, timeout time.Duration, plugins ...pluginapi.Plugin) (*Manager, *observer.ObservedLogs) {
	t.Helper()
	dir := t.TempDir()
	var digests []string
	byName := map[string]pluginapi.Plugin{}
	for i, p := range plugins {
		name := string(rune('0'+i)) + ".so"
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256([]byte(name))
		digests = append(digests, hex.EncodeToString(sum[:]))
		byName[name] = p
	}
	core, logs := observer.New(zap.DebugLevel)
	m := NewManager(Config{Dir: dir, AllowedSHA256: digests, CallTimeout: timeout}, zap.New(core))
	m.native = true // the fakes need no cgo
	m.open = func(path string) (pluginapi.Plugin, error) {
		if p := byName[filepath.Base(path)]; p != nil {
			return p, nil
		}
		return nil, errors.New("cannot open")
	}
	return m, logs
}

func ctxErr(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

func hasLog(logs *observer.ObservedLogs, fragment string) bool {
	return slices.ContainsFunc(logs.All(), func(e observer.LoggedEntry) bool {
		text := e.Message
		for _, v := range e.ContextMap() {
			if s, ok := v.(string); ok {
				text += " " + s
			}
		}
		return strings.Contains(text, fragment)
	})
}

func TestBoot_OneBrokenPluginDoesNotAffectOthers(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	fails := func(context.Context) error { return errors.New("no database") }

	for name, tc := range map[string]struct {
		broken  pluginapi.Plugin
		wantLog string
	}{
		"init error":              {&fakePlugin{key: "broken", init: fails}, "init failed: no database"},
		"start error":             {&fakePlugin{key: "broken", start: fails}, "start failed: no database"},
		"init panic":              {&fakePlugin{key: "broken", init: func(context.Context) error { panic("boom") }}, "init failed: panic: boom"},
		"start hangs":             {&fakePlugin{key: "broken", start: func(context.Context) error { <-release; return nil }}, "start did not finish in time"},
		"invalid key":             {&fakePlugin{key: "../users"}, "invalid plugin key"},
		"key in use":              {&fakePlugin{key: "good"}, "already used by"},
		"cannot open":             {nil, "cannot open"},
		"listener without events": {&listenerPlugin{fakePlugin: fakePlugin{key: "broken"}, events: nil}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			good := &fakePlugin{key: "good"}
			m, logs := newTestManager(t, 500*time.Millisecond, good, tc.broken)
			want := 1
			if tc.wantLog == "" { // a listener without events is fine
				want = 2
			}
			if got := m.Boot(t.Context(), allowAll, noMount); got != want {
				t.Fatalf("Boot = %d, want %d", got, want)
			}
			if !m.IsStarted("good") {
				t.Error("good plugin is not running")
			}
			if !hasLog(logs, tc.wantLog) {
				t.Errorf("no log entry %q", tc.wantLog)
			}
		})
	}
}

func TestBoot_LeavesHalfOfTheStartupTime(t *testing.T) {
	hang := &fakePlugin{key: "slow", start: ctxErr}
	m, logs := newTestManager(t, time.Minute, hang, &fakePlugin{key: "late"})
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	if got := m.Boot(ctx, allowAll, noMount); got != 0 {
		t.Fatalf("Boot = %d, want 0", got)
	}
	if ctx.Err() != nil {
		t.Error("plugins used up the caller's whole startup time")
	}
	if !hasLog(logs, "time budget used up") {
		t.Error("the plugin that was not tried is not logged")
	}
}

func TestBoot_Gate(t *testing.T) {
	decisions := map[string]Decision{
		"0": {Run: true, Config: map[string]any{"a": 1}},
		"1": {Reason: "registry state is DISABLED"},
	}
	first, second, third := &fakePlugin{key: "first"}, &fakePlugin{key: "second"}, &fakePlugin{key: "third"}
	m, logs := newTestManager(t, time.Second, first, second, third)
	started := m.Boot(t.Context(), func(_ context.Context, fileKey string) (Decision, error) {
		if d, ok := decisions[fileKey]; ok {
			return d, nil
		}
		return Decision{Run: true}, errors.New("database down")
	}, noMount)

	if started != 1 || !m.IsStarted("first") || len(m.ListPlugins()) != 1 {
		t.Fatalf("started %d, plugins %v; want only first", started, m.ListPlugins())
	}
	if first.config["a"] != 1 {
		t.Errorf("config = %v", first.config)
	}
	for _, want := range []string{"registry state is DISABLED", "cannot check plugin registry: database down"} {
		if !hasLog(logs, want) {
			t.Errorf("no log entry %q", want)
		}
	}
}

func TestBoot_OnlyAllowedDigestsAreOpened(t *testing.T) {
	m, logs := newTestManager(t, time.Second, &fakePlugin{key: "good"})
	if err := os.WriteFile(filepath.Join(m.cfg.Dir, "0.so"), []byte("replaced"), 0o600); err != nil {
		t.Fatal(err)
	}
	opened := false
	m.open = func(string) (pluginapi.Plugin, error) { opened = true; return nil, errors.New("opened") }
	if m.Boot(t.Context(), allowAll, noMount) != 0 || opened {
		t.Error("a file with an unlisted digest was opened")
	}
	if !hasLog(logs, "is not listed in plugin.allowed_sha256") {
		t.Error("the rejection is not logged")
	}
}

// The bytes that are loaded are the ones that were hashed, not whatever is at
// the original path by then.
func TestLoad_OpensThePrivateVerifiedCopy(t *testing.T) {
	m, _ := newTestManager(t, time.Second, &fakePlugin{key: "good"})
	var copyPath string
	m.open = func(path string) (pluginapi.Plugin, error) {
		copyPath = path
		if err := os.WriteFile(filepath.Join(m.cfg.Dir, "0.so"), []byte("swapped"), 0o600); err != nil {
			t.Error(err)
		}
		if content, err := os.ReadFile(path); err != nil || string(content) != "0.so" {
			t.Errorf("opened content %q, %v", content, err)
		}
		if info, err := os.Stat(filepath.Dir(path)); err != nil || info.Mode().Perm() != 0o700 {
			t.Errorf("directory of the copy: %v, %v; want mode 0700", info, err)
		}
		return &fakePlugin{key: "good"}, nil
	}
	if m.Boot(t.Context(), allowAll, noMount) != 1 {
		t.Fatal("plugin not started")
	}
	if _, err := os.Stat(filepath.Dir(copyPath)); !os.IsNotExist(err) {
		t.Errorf("private copy left behind: %v", err)
	}
}

func TestNewManager_RejectsMalformedDigests(t *testing.T) {
	core, logs := observer.New(zap.DebugLevel)
	upper := strings.Repeat("AB", 32)
	m := NewManager(Config{AllowedSHA256: []string{"nope", " " + upper + " "}}, zap.New(core))
	if len(m.allowed) != 1 || !hasLog(logs, "malformed") {
		t.Errorf("allowed = %v", m.allowed)
	}
}

// Without cgo the server starts, runs no plugin and says why, even when the
// plugins directory is empty.
func TestBoot_SaysWhetherTheBinaryCanLoadPlugins(t *testing.T) {
	const can, cannot = "this server binary can load native plugins", "this server binary cannot load native plugins"
	for name, tc := range map[string]struct {
		native  bool
		plugins []pluginapi.Plugin
		started int
		want    string
	}{
		"supported":                    {true, []pluginapi.Plugin{&fakePlugin{key: "good"}}, 1, can},
		"unsupported":                  {false, []pluginapi.Plugin{&fakePlugin{key: "good"}}, 0, cannot},
		"unsupported, empty directory": {false, nil, 0, cannot},
	} {
		t.Run(name, func(t *testing.T) {
			m, logs := newTestManager(t, time.Second, tc.plugins...)
			m.native = tc.native
			if got := m.Boot(t.Context(), allowAll, noMount); got != tc.started {
				t.Errorf("Boot = %d, want %d", got, tc.started)
			}
			if !hasLog(logs, tc.want) {
				t.Errorf("no log entry %q", tc.want)
			}
		})
	}
}

func TestBoot_MissingDirectory(t *testing.T) {
	core, logs := observer.New(zap.DebugLevel)
	m := NewManager(Config{Dir: filepath.Join(t.TempDir(), "missing")}, zap.New(core))
	m.native = true
	if m.Boot(t.Context(), allowAll, noMount) != 0 || !hasLog(logs, "cannot read plugins directory") {
		t.Error("want 0 plugins and a log entry")
	}
}

func TestBoot_RejectedMountStopsThePlugin(t *testing.T) {
	stopped := false
	p := &fakePlugin{key: "p", stop: func(context.Context) error { stopped = true; return errors.New("also broken") }}
	m, logs := newTestManager(t, time.Second, p)
	m.Boot(t.Context(), allowAll, mounterFunc(func(pluginapi.PluginInfo) (func(), error) {
		return nil, errors.New("bad route")
	}))
	got, _ := m.GetPlugin("p")
	if !stopped || got.State != StateError || !hasLog(logs, "mount failed: bad route") || !hasLog(logs, "error stopping rejected plugin") {
		t.Errorf("stopped %v, state %s", stopped, got.State)
	}
	// The router cannot change any more once the server is up.
	if err := m.StartPlugin(t.Context(), "p", nil); !errors.Is(err, errMountClosed) {
		t.Errorf("StartPlugin after boot = %v, want errMountClosed", err)
	}
}

func TestStopAndRestart_MountsOnce(t *testing.T) {
	mounts := 0
	m, _ := newTestManager(t, time.Second, &fakePlugin{key: "p"})
	m.Boot(t.Context(), allowAll, mounterFunc(func(pluginapi.PluginInfo) (func(), error) {
		return func() { mounts++ }, nil
	}))
	for range 2 { // the second call finds nothing to do
		if err := m.StopPlugin(t.Context(), "p"); err != nil || m.IsStarted("p") {
			t.Fatalf("stop: %v", err)
		}
	}
	for range 2 {
		if err := m.StartPlugin(t.Context(), "p", nil); err != nil || !m.IsStarted("p") {
			t.Fatalf("start: %v", err)
		}
	}
	if mounts != 1 {
		t.Errorf("mounted %d times", mounts)
	}
	if m.StartPlugin(t.Context(), "x", nil) == nil || m.StopPlugin(t.Context(), "x") == nil {
		t.Error("unknown plugin accepted")
	}
}

func TestShutdown_ReverseOrderAndSurvivesFailures(t *testing.T) {
	var order []string
	stop := func(key string, then func()) func(context.Context) error {
		return func(context.Context) error { order = append(order, key); then(); return nil }
	}
	m, logs := newTestManager(t, time.Second,
		&fakePlugin{key: "a", stop: stop("a", func() {})},
		&fakePlugin{key: "b", stop: stop("b", func() { panic("cannot stop") })},
		&fakePlugin{key: "c", stop: stop("c", func() {})})
	m.Boot(t.Context(), allowAll, noMount)
	m.Shutdown(t.Context())
	m.Shutdown(t.Context()) // nothing left to stop
	if !slices.Equal(order, []string{"c", "b", "a"}) {
		t.Errorf("stop order %v", order)
	}
	if !hasLog(logs, "stop failed: panic: cannot stop") {
		t.Error("failure not logged")
	}
}

func TestPublish_DeliversInOrderAndSurvivesFailures(t *testing.T) {
	var mu sync.Mutex
	var got []string
	record := func(_ context.Context, e pluginapi.Event) error {
		mu.Lock()
		defer mu.Unlock()
		name := e.Payload["n"].(string)
		got = append(got, name)
		e.Payload["n"] = "changed" // must not reach the other listener
		switch name {
		case "1":
			panic("handler panic")
		case "2":
			return errors.New("handler error")
		}
		return nil
	}
	m, logs := newTestManager(t, time.Second,
		&listenerPlugin{fakePlugin: fakePlugin{key: "exact"}, events: []string{"tick"}, handle: record},
		&listenerPlugin{fakePlugin: fakePlugin{key: "all"}, events: []string{"*"}, handle: record})
	m.Boot(t.Context(), allowAll, noMount)
	for _, n := range []string{"1", "2", "3"} {
		m.Publish("tick", map[string]any{"n": n})
	}
	m.Publish("other", map[string]any{"n": "4"})
	m.Shutdown(t.Context()) // handles what is queued
	m.Publish("tick", map[string]any{"n": "after stop"})

	mu.Lock()
	defer mu.Unlock()
	slices.Sort(got)
	if want := []string{"1", "1", "2", "2", "3", "3", "4"}; !slices.Equal(got, want) {
		t.Errorf("handled %v, want %v", got, want)
	}
	if !hasLog(logs, "plugin event handler failed") {
		t.Error("handler failures not logged")
	}
}

func TestPublish_StuckListenerDoesNotBlock(t *testing.T) {
	m, logs := newTestManager(t, 500*time.Millisecond, &listenerPlugin{
		fakePlugin: fakePlugin{key: "stuck"}, events: []string{"*"},
		handle: func(ctx context.Context, _ pluginapi.Event) error { return ctxErr(ctx) },
	})
	m.Boot(t.Context(), allowAll, noMount)
	for range eventQueueSize + 10 {
		m.Publish("tick", nil)
	}
	if !hasLog(logs, "event dropped") {
		t.Error("dropped events not logged")
	}
	m.Shutdown(t.Context())
	if !hasLog(logs, "did not finish its queued events") {
		t.Error("undelivered events not logged")
	}
}

type jobPlugin struct{ fakePlugin }

func (*jobPlugin) Jobs() []pluginapi.Job                { return nil }
func (*jobPlugin) Services() map[string]any             { return nil }
func (*jobPlugin) Components() []pluginapi.SSRComponent { return nil }

func TestStart_WarnsAboutUnsupportedExtensionPoints(t *testing.T) {
	m, logs := newTestManager(t, time.Second, &jobPlugin{fakePlugin{key: "jobs"}})
	m.Boot(t.Context(), allowAll, noMount)
	if !hasLog(logs, "not supported") {
		t.Error("no warning")
	}
}
