package di

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/jrjohn/arcana-cloud-go/internal/domain/entity"
	"github.com/jrjohn/arcana-cloud-go/internal/domain/service"
	"github.com/jrjohn/arcana-cloud-go/internal/dto/response"
	"github.com/jrjohn/arcana-cloud-go/internal/plugin/manager"
	"github.com/jrjohn/arcana-cloud-go/internal/security"
)

// buildPlugin compiles a plugin from source with the toolchain and flags of this
// test binary and returns the SHA-256 digest of the .so. The Go runtime opens a
// given plugin only once per process: only one test may get it to load, and
// -count above 1 does not work.
func buildPlugin(t *testing.T, source, output string) string {
	t.Helper()
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skipf("Go plugins are not supported on %s", runtime.GOOS)
	}
	// -w: current macOS versions refuse to load a plugin with DWARF data in it.
	args := []string{"build", "-buildmode=plugin", "-ldflags=-w", "-o", output}
	if raceEnabled {
		args = append(args, "-race")
	}
	cmd := exec.CommandContext(t.Context(), "go", append(args, source)...)
	cmd.Env = append(os.Environ(), "CGO_ENABLED=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("building %s: %v\n%s", source, err, out)
	}
	content, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(content)
	return hex.EncodeToString(digest[:])
}

type testServer struct {
	t      *testing.T
	app    *fx.App
	url    string
	db     *gorm.DB
	jwt    *security.JWTProvider
	pm     *manager.Manager
	logs   *observer.ObservedLogs
	client *http.Client
}

// bootServer starts the application the way cmd/server does: AppModule,
// configuration from the environment, HTTP over TCP. Only the external
// services are replaced: SQLite for MySQL, and a Redis client without a server.
func bootServer(t *testing.T, env map[string]string) *testServer {
	t.Helper()
	return bootServerWith(t, redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1}), env)
}

func bootServerWith(t *testing.T, redisClient *redis.Client, env map[string]string) *testServer {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()

	t.Setenv("ARCANA_SERVER_HOST", "127.0.0.1")
	t.Setenv("ARCANA_SERVER_PORT", fmt.Sprint(port))
	t.Setenv("ARCANA_JWT_SECRET", "plugin-test-value-0123456789abcdef")
	t.Setenv("ARCANA_DEPLOYMENT_PROTOCOL", "http")
	// Opening a fresh library, and bcrypt under -race, are slow on a busy machine.
	t.Setenv("ARCANA_PLUGIN_CALL_TIMEOUT", "30s")
	t.Setenv("ARCANA_SERVER_WRITE_TIMEOUT", "2m")
	for k, v := range env {
		t.Setenv(k, v)
	}

	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "test.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&entity.Plugin{}); err != nil { // tests seed the registry before boot
		t.Fatal(err)
	}
	core, logs := observer.New(zap.DebugLevel)
	s := &testServer{t: t, url: fmt.Sprintf("http://127.0.0.1:%d", port), db: db, logs: logs,
		client: &http.Client{Timeout: 2 * time.Minute}}
	s.app = fx.New(
		AppModule,
		fx.NopLogger,
		fx.Replace(
			zap.New(core),
			&SQLDatabase{DB: db},
			redisClient,
		),
		fx.Populate(&s.jwt, &s.pm),
	)
	return s
}

func (s *testServer) start() {
	s.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := s.app.Start(ctx); err != nil {
		s.t.Fatalf("server did not start: %v", err)
	}
	t := s.t
	t.Cleanup(func() {
		s.stop()
		if t.Failed() {
			for _, e := range s.logs.FilterFieldKey("path").All() {
				t.Log(e.Message, e.ContextMap())
			}
		}
	})
	s.eventually("server to listen", func() bool {
		resp, err := s.client.Get(s.url + "/health")
		if err != nil {
			return false
		}
		_ = resp.Body.Close()
		return resp.StatusCode == http.StatusOK
	})
}

func (s *testServer) stop() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := s.app.Stop(ctx); err != nil {
		s.t.Errorf("stop: %v", err)
	}
}

func (s *testServer) eventually(what string, ok func() bool) {
	s.t.Helper()
	for deadline := time.Now().Add(time.Minute); !ok(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			s.t.Fatalf("timed out waiting for %s", what)
		}
	}
}

func (s *testServer) token(role entity.UserRole) string {
	s.t.Helper()
	session := &entity.RefreshToken{UserID: 7, Token: uuid.NewString(), SessionID: uuid.NewString(), ExpiresAt: time.Now().Add(time.Hour)}
	if err := s.db.Omit("User").Create(session).Error; err != nil {
		s.t.Fatal(err)
	}
	token, err := s.jwt.GenerateAccessToken(&entity.User{ID: 7, Username: "tester", Role: role}, session.SessionID)
	if err != nil {
		s.t.Fatal(err)
	}
	return token
}

func (s *testServer) request(method, path, token string, body any) (*http.Response, string) {
	s.t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		s.t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(s.t.Context(), method, s.url+path, bytes.NewReader(payload))
	if err != nil {
		s.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		s.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	out, err := io.ReadAll(resp.Body)
	if err != nil {
		s.t.Fatal(err)
	}
	return resp, string(out)
}

func (s *testServer) wantStatus(method, path, token string, want int) string {
	s.t.Helper()
	resp, body := s.request(method, path, token, nil)
	if resp.StatusCode != want {
		s.t.Fatalf("%s %s = %d %s, want %d", method, path, resp.StatusCode, body, want)
	}
	return body
}

// run runs a subtest that owns the failures reported by the helpers above.
func (s *testServer) run(name string, fn func(t *testing.T)) {
	parent := s.t
	defer func() { s.t = parent }()
	parent.Run(name, func(t *testing.T) {
		s.t = t
		fn(t)
	})
}

func (s *testServer) logged(fragment string) bool {
	return slices.ContainsFunc(s.logs.All(), func(e observer.LoggedEntry) bool {
		return strings.Contains(fmt.Sprint(e.Message, e.ContextMap()), fragment)
	})
}

// A plugin built from source runs in the real server: its route, middleware and
// event listener are live, broken neighbours do not matter, and it is stopped
// with the server.
func TestNativePlugin_RunsInServer(t *testing.T) {
	dir := t.TempDir()
	digests := []string{
		buildPlugin(t, "../plugin/example/hello", filepath.Join(dir, "hello.so")),
		buildPlugin(t, "../plugin/testdata/startpanic", filepath.Join(dir, "a-startpanic.so")),
		buildPlugin(t, "../plugin/testdata/initpanic", filepath.Join(dir, "b-initpanic.so")),
	}
	if err := os.WriteFile(filepath.Join(dir, "c-garbage.so"), []byte("not a library"), 0o600); err != nil {
		t.Fatal(err)
	}
	garbage := sha256.Sum256([]byte("not a library"))
	digests = append(digests, hex.EncodeToString(garbage[:]))

	s := bootServer(t, map[string]string{
		"ARCANA_PLUGIN_AUTO_LOAD":         "true",
		"ARCANA_PLUGIN_PLUGINS_DIRECTORY": dir,
		"ARCANA_PLUGIN_ALLOWED_SHA256":    strings.Join(digests, ","),
	})
	// Installed through the registry API and enabled, with a configuration.
	if err := s.db.Create(&entity.Plugin{Key: "hello", Name: "Hello", Version: "1", Type: entity.PluginTypeRestEndpoint,
		State: entity.PluginStateEnabled, Config: `{"greeting":"Good day"}`}).Error; err != nil {
		t.Fatal(err)
	}
	s.start()

	const greet = "/api/v1/ext/hello/greet/Ada"
	user, admin := s.token(entity.RoleUser), s.token(entity.RoleAdmin)

	s.run("route needs a token", func(t *testing.T) {
		if body := s.wantStatus(http.MethodGet, greet, "", http.StatusUnauthorized); strings.Contains(body, "Ada") {
			t.Fatalf("handler ran without a token: %s", body)
		}
	})
	s.run("route answers with parameters, configuration and caller", func(t *testing.T) {
		body := s.wantStatus(http.MethodGet, greet, user, http.StatusOK)
		if want := `{"caller":"tester","message":"Good day, Ada"}`; strings.TrimSpace(body) != want {
			t.Fatalf("body %s, want %s", body, want)
		}
	})
	s.run("middleware runs on core routes and does not replace authentication", func(t *testing.T) {
		resp, _ := s.request(http.MethodGet, "/api/v1/users/me", "", nil)
		if resp.Header.Get("X-Hello-Plugin") != "1.0.0" {
			t.Error("plugin middleware did not run")
		}
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("status %d, want 401", resp.StatusCode)
		}
		if resp, _ := s.request(http.MethodGet, "/health", "", nil); resp.Header.Get("X-Hello-Plugin") != "" {
			t.Error("plugin middleware runs on health probes")
		}
	})
	s.run("registration reaches the event listener; admin route needs the role", func(t *testing.T) {
		resp, body := s.request(http.MethodPost, "/api/v1/auth/register", "",
			map[string]string{"username": "grace", "email": "grace@example.com", "password": "Passw0rd!x"})
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("register = %d %s", resp.StatusCode, body)
		}
		const registered = "/api/v1/ext/hello/registered"
		s.wantStatus(http.MethodGet, registered, user, http.StatusForbidden)
		s.eventually("the event", func() bool {
			return strings.Contains(s.wantStatus(http.MethodGet, registered, admin, http.StatusOK), "grace")
		})
	})
	s.run("broken plugins are logged and left out", func(t *testing.T) {
		for _, want := range []string{"start failed", "package init failed", "c-garbage.so"} {
			if !s.logged(want) {
				t.Errorf("no log entry about %q", want)
			}
		}
		if !s.pm.IsStarted("hello") || s.pm.IsStarted("startpanic") || s.pm.IsStarted("initpanic") {
			t.Error("want only hello running")
		}
	})
	s.run("management needs the admin role", func(t *testing.T) {
		for _, r := range [][2]string{
			{http.MethodGet, "/api/v1/plugins"}, {http.MethodGet, "/api/v1/plugins/hello"},
			{http.MethodPost, "/api/v1/plugins/install"}, {http.MethodPost, "/api/v1/plugins/hello/enable"},
			{http.MethodPost, "/api/v1/plugins/hello/disable"}, {http.MethodDelete, "/api/v1/plugins/hello"},
		} {
			s.wantStatus(r[0], r[1], user, http.StatusForbidden)
		}
		s.wantStatus(http.MethodGet, "/api/v1/plugins", admin, http.StatusOK)
	})
	s.run("graceful shutdown stops the plugin after the HTTP server", func(t *testing.T) {
		hello, _ := s.pm.GetPlugin("hello")
		s.stop()
		health, err := hello.Plugin.Health(context.Background())
		if err != nil || health.Status != "unhealthy" {
			t.Errorf("health after shutdown = %+v, %v; want Stop to have run", health, err)
		}
		if s.logs.FilterMessage("plugin stopped").Len() != 1 {
			t.Error("want one 'plugin stopped' entry")
		}
		var order []string
		for _, e := range s.logs.All() {
			if e.Message == "Stopping HTTP server" || e.Message == "plugin stopped" {
				order = append(order, e.Message)
			}
		}
		if !slices.Equal(order, []string{"Stopping HTTP server", "plugin stopped"}) {
			t.Errorf("shutdown order %v", order)
		}
	})
}

// Nothing runs unless it was switched on, its digest is listed and the registry
// does not say otherwise. The server starts either way.
func TestNativePlugin_NotRunUnlessPermitted(t *testing.T) {
	dir := t.TempDir()
	digest := buildPlugin(t, "../plugin/example/hello", filepath.Join(dir, "hello.so"))

	for name, tc := range map[string]struct {
		env     map[string]string
		state   entity.PluginState
		wantLog string
	}{
		"off by default":     {env: map[string]string{"ARCANA_PLUGIN_ALLOWED_SHA256": digest}, wantLog: "Native plugins are off"},
		"system disabled":    {env: map[string]string{"ARCANA_PLUGIN_ALLOWED_SHA256": digest, "ARCANA_PLUGIN_AUTO_LOAD": "true", "ARCANA_PLUGIN_ENABLED": "false"}, wantLog: "Native plugins are off"},
		"empty allow-list":   {env: map[string]string{"ARCANA_PLUGIN_AUTO_LOAD": "true"}, wantLog: "is not listed in plugin.allowed_sha256"},
		"other digest":       {env: map[string]string{"ARCANA_PLUGIN_AUTO_LOAD": "true", "ARCANA_PLUGIN_ALLOWED_SHA256": strings.Repeat("0", 64)}, wantLog: "is not listed in plugin.allowed_sha256"},
		"disabled by admin":  {env: map[string]string{"ARCANA_PLUGIN_AUTO_LOAD": "true", "ARCANA_PLUGIN_ALLOWED_SHA256": digest}, state: entity.PluginStateDisabled, wantLog: "registry state is DISABLED"},
		"hot reload ignored": {env: map[string]string{"ARCANA_PLUGIN_HOT_RELOAD": "true"}, wantLog: "hot_reload is not implemented"},
	} {
		t.Run(name, func(t *testing.T) {
			env := map[string]string{"ARCANA_PLUGIN_PLUGINS_DIRECTORY": dir}
			for k, v := range tc.env {
				env[k] = v
			}
			s := bootServer(t, env)
			if tc.state != "" {
				if err := s.db.Create(&entity.Plugin{Key: "hello", Name: "Hello", Version: "1",
					Type: entity.PluginTypeRestEndpoint, State: tc.state}).Error; err != nil {
					t.Fatal(err)
				}
			}
			s.start()
			s.wantStatus(http.MethodGet, "/api/v1/ext/hello/greet/Ada", s.token(entity.RoleUser), http.StatusNotFound)
			if len(s.pm.ListPlugins()) != 0 {
				t.Error("plugin was loaded")
			}
			if !s.logged(tc.wantLog) {
				t.Errorf("no log entry %q", tc.wantLog)
			}
		})
	}
}

type registryStub struct {
	service.PluginService
	err error
}

func (r registryStub) GetByKey(context.Context, string) (*response.PluginDetailResponse, error) {
	return nil, r.err
}

func TestRegistryGate(t *testing.T) {
	if d, err := registryGate(registryStub{err: service.ErrPluginNotFound})(t.Context(), "x"); err != nil || !d.Run {
		t.Errorf("unregistered file: %+v, %v; want run", d, err)
	}
	if d, err := registryGate(registryStub{err: errors.New("db down")})(t.Context(), "x"); err == nil || d.Run {
		t.Errorf("registry unavailable: %+v, %v; want an error and no run", d, err)
	}
}
