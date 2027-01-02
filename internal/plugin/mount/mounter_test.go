package mount

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/jrjohn/arcana-cloud-go/internal/config"
	"github.com/jrjohn/arcana-cloud-go/internal/domain/entity"
	"github.com/jrjohn/arcana-cloud-go/internal/middleware"
	pluginapi "github.com/jrjohn/arcana-cloud-go/internal/plugin/api"
	"github.com/jrjohn/arcana-cloud-go/internal/security"
	"github.com/jrjohn/arcana-cloud-go/internal/testutil/mocks"
)

type basePlugin struct{}

func (basePlugin) Info() pluginapi.PluginInfo                 { return pluginapi.PluginInfo{} }
func (basePlugin) Init(context.Context, map[string]any) error { return nil }
func (basePlugin) Start(context.Context) error                { return nil }
func (basePlugin) Stop(context.Context) error                 { return nil }
func (basePlugin) Health(context.Context) (pluginapi.HealthStatus, error) {
	return pluginapi.HealthStatus{}, nil
}

type routesPlugin struct {
	basePlugin
	routes []pluginapi.Route
}

func (p routesPlugin) Routes() []pluginapi.Route { return p.routes }

type mwPlugin struct {
	basePlugin
	priority int
	mw       func(http.Handler) http.Handler
}

func (p mwPlugin) Middleware() func(http.Handler) http.Handler { return p.mw }
func (p mwPlugin) Priority() int                               { return p.priority }

type fixture struct {
	t       *testing.T
	router  *gin.Engine
	mounter *Mounter
	jwt     *security.JWTProvider
	stopped map[string]bool
}

func newFixture(t *testing.T) *fixture {
	gin.SetMode(gin.TestMode)
	jwt := security.NewJWTProvider(&config.JWTConfig{Secret: "s", AccessTokenDuration: time.Hour, Issuer: "test"})
	sec := security.NewSecurityService(jwt)
	auth := middleware.NewAuthMiddleware(security.NewAccessTokenVerifier(jwt, mocks.EverySessionActive), sec)
	f := &fixture{t: t, router: gin.New(), jwt: jwt, stopped: map[string]bool{}}
	f.router.Use(middleware.Recovery(zap.NewNop()))
	f.mounter = New(auth, sec, func(key string) bool { return !f.stopped[key] }, zap.NewNop())
	api := f.router.Group("/api")
	api.Use(f.mounter.Middleware())
	f.mounter.Attach(api)
	api.GET("/core", func(c *gin.Context) { c.String(http.StatusOK, "core") })
	api.GET("/corepanic", func(*gin.Context) { panic("core") })
	api.GET("/protected", auth.Authenticate(), func(c *gin.Context) { c.String(http.StatusOK, "secret") })
	return f
}

func (f *fixture) mount(key string, p pluginapi.Plugin) {
	f.t.Helper()
	commit, err := f.mounter.Prepare(pluginapi.PluginInfo{Key: key}, p)
	if err != nil {
		f.t.Fatal(err)
	}
	commit()
}

func (f *fixture) get(path string, role entity.UserRole) *httptest.ResponseRecorder {
	f.t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if role != "" {
		token, err := f.jwt.GenerateAccessToken(&entity.User{ID: 3, Username: "u", Role: role}, "session")
		if err != nil {
			f.t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	f.router.ServeHTTP(rec, req)
	return rec
}

func text(s string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, s) }
}

func TestRoutes(t *testing.T) {
	f := newFixture(t)
	tag := func(s string) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.WriteString(w, s)
				next.ServeHTTP(w, r)
			})
		}
	}
	f.mount("p", routesPlugin{routes: []pluginapi.Route{
		{Method: http.MethodGet, Path: "/", Handler: text("root")},
		{Method: http.MethodGet, Path: "/admin", AdminOnly: true, Handler: text("admin")},
		{Method: http.MethodGet, Path: "/panic", Handler: func(http.ResponseWriter, *http.Request) { panic("x") }},
		{Method: http.MethodGet, Path: "/late-panic", Handler: func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusAccepted)
			_, _ = io.WriteString(w, "partial")
			panic("x")
		}},
		{Method: http.MethodGet, Path: "/item/:id", Middlewares: []func(http.Handler) http.Handler{tag("1"), tag("2")},
			Handler: func(w http.ResponseWriter, r *http.Request) {
				caller, _ := pluginapi.CallerFromContext(r.Context())
				_, _ = io.WriteString(w, r.PathValue("id")+caller.Username)
			}},
	}})

	for _, tc := range []struct {
		path string
		role entity.UserRole
		code int
		body string
	}{
		{"/api/ext/p", entity.RoleUser, 200, "root"},
		{"/api/ext/p", "", 401, ""},
		{"/api/ext/p/admin", entity.RoleUser, 403, ""},
		{"/api/ext/p/admin", entity.RoleAdmin, 200, "admin"},
		{"/api/ext/p/item/9", entity.RoleUser, 200, "129u"},
		{"/api/ext/p/panic", entity.RoleUser, 500, ""},
		{"/api/ext/p/late-panic", entity.RoleUser, 202, "partial"},
		{"/api/core", "", 200, "core"},
	} {
		rec := f.get(tc.path, tc.role)
		if rec.Code != tc.code || (tc.body != "" && rec.Body.String() != tc.body) {
			t.Errorf("%s as %q = %d %q, want %d %q", tc.path, tc.role, rec.Code, rec.Body, tc.code, tc.body)
		}
	}

	f.stopped["p"] = true
	if rec := f.get("/api/ext/p", entity.RoleUser); rec.Code != http.StatusNotFound {
		t.Errorf("stopped plugin answers %d, want 404", rec.Code)
	}
}

// A rejected plugin mounts nothing, not even its valid routes.
func TestPrepare_Rejects(t *testing.T) {
	ok := pluginapi.Route{Method: http.MethodGet, Path: "/ok", Handler: text("ok")}
	route := func(method, path string) pluginapi.Plugin {
		return routesPlugin{routes: []pluginapi.Route{ok, {Method: method, Path: path, Handler: text("x")}}}
	}
	nilHandler := func(http.Handler) http.Handler { return nil }
	for name, p := range map[string]pluginapi.Plugin{
		"path climbs out":         route(http.MethodGet, "/../../users"),
		"path not absolute":       route(http.MethodGet, "users"),
		"path not clean":          route(http.MethodGet, "//x"),
		"path with escape":        route(http.MethodGet, `/a\:b`),
		"unknown method":          route("CONNECT", "/x"),
		"duplicate":               route(http.MethodGet, "/ok"),
		"conflicting parameters":  routesPlugin{routes: []pluginapi.Route{{Method: "GET", Path: "/:a", Handler: text("")}, {Method: "GET", Path: "/:b/c", Handler: text("")}}},
		"no handler":              routesPlugin{routes: []pluginapi.Route{ok, {Method: http.MethodGet, Path: "/x"}}},
		"route middleware is nil": routesPlugin{routes: []pluginapi.Route{ok, {Method: http.MethodGet, Path: "/x", Handler: text(""), Middlewares: []func(http.Handler) http.Handler{nilHandler}}}},
		"no middleware":           mwPlugin{},
		"middleware gives nil":    mwPlugin{mw: nilHandler},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			before := len(f.router.Routes())
			if _, err := f.mounter.Prepare(pluginapi.PluginInfo{Key: "p"}, p); err == nil {
				t.Fatal("accepted")
			}
			if len(f.router.Routes()) != before || len(f.mounter.chain) != 0 {
				t.Error("something was mounted")
			}
		})
	}
	if _, err := New(nil, nil, nil, zap.NewNop()).Prepare(pluginapi.PluginInfo{}, basePlugin{}); err == nil {
		t.Error("accepted without a router")
	}
}

func TestMiddleware_OrderAndStoppedPlugins(t *testing.T) {
	f := newFixture(t)
	add := func(s string) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Add("X-Order", s)
				next.ServeHTTP(w, r)
			})
		}
	}
	f.mount("late", mwPlugin{priority: 9, mw: add("late")})
	f.mount("b", mwPlugin{priority: 1, mw: add("b")})
	f.mount("a", mwPlugin{priority: 1, mw: add("a")})

	order := func() string { return strings.Join(f.get("/api/core", "").Header().Values("X-Order"), ",") }
	if got := order(); got != "a,b,late" {
		t.Errorf("order %s", got)
	}
	f.stopped["b"] = true
	if got := order(); got != "a,late" {
		t.Errorf("order without b %s", got)
	}
}

func TestMiddleware_Behaviour(t *testing.T) {
	handler := func(fn func(next http.Handler, w http.ResponseWriter, r *http.Request)) mwPlugin {
		return mwPlugin{mw: func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fn(next, w, r) })
		}}
	}
	for name, tc := range map[string]struct {
		plugin mwPlugin
		path   string
		code   int
		body   string // "" = only check that the core answer is absent
	}{
		"answers itself instead of the protected handler": {
			handler(func(_ http.Handler, w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "mine") }),
			"/api/protected", 200, "mine"},
		"passing on does not skip authentication": {
			handler(func(next http.Handler, w http.ResponseWriter, r *http.Request) { next.ServeHTTP(w, r) }),
			"/api/protected", 401, ""},
		"panic rejects the request": {
			handler(func(http.Handler, http.ResponseWriter, *http.Request) { panic("x") }),
			"/api/core", 500, ""},
		"lost request context rejects the request": {
			handler(func(next http.Handler, w http.ResponseWriter, r *http.Request) {
				next.ServeHTTP(w, r.WithContext(context.Background()))
			}), "/api/core", 500, ""},
		"calling next twice runs the handler once": {
			handler(func(next http.Handler, w http.ResponseWriter, r *http.Request) {
				next.ServeHTTP(w, r)
				next.ServeHTTP(w, r)
			}), "/api/core", 200, "core"},
		"core panic goes to the server's recovery": {
			handler(func(next http.Handler, w http.ResponseWriter, r *http.Request) { next.ServeHTTP(w, r) }),
			"/api/corepanic", 500, ""},
		"replaced response writer sees the core answer": {
			handler(func(next http.Handler, w http.ResponseWriter, r *http.Request) {
				rec := httptest.NewRecorder()
				next.ServeHTTP(rec, r)
				w.WriteHeader(http.StatusTeapot)
				_, _ = io.WriteString(w, strings.ToUpper(rec.Body.String()))
			}), "/api/core", 418, "CORE"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.mount("p", tc.plugin)
			rec := f.get(tc.path, "")
			body := rec.Body.String()
			if rec.Code != tc.code || (tc.body != "" && body != tc.body) || body == "secret" || (tc.body == "" && body == "core") {
				t.Errorf("%d %q, want %d %q", rec.Code, body, tc.code, tc.body)
			}
		})
	}
}

type heldWriter struct {
	http.ResponseWriter
	code int
	body strings.Builder
}

func (w *heldWriter) WriteHeader(code int)        { w.code = code }
func (w *heldWriter) Write(b []byte) (int, error) { return w.body.Write(b) }

// A middleware that holds the response back must not swallow the server's error reply.
func TestMiddleware_CorePanicReachesClientPastBufferingPlugin(t *testing.T) {
	f := newFixture(t)
	f.mount("buffer", mwPlugin{mw: func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			held := &heldWriter{ResponseWriter: w, code: http.StatusOK}
			next.ServeHTTP(held, r)
			w.WriteHeader(held.code)
			_, _ = io.WriteString(w, held.body.String())
		})
	}})
	if rec := f.get("/api/core", ""); rec.Code != http.StatusOK || rec.Body.String() != "core" {
		t.Fatalf("normal reply: %d %q", rec.Code, rec.Body)
	}
	if rec := f.get("/api/corepanic", ""); rec.Code != http.StatusInternalServerError || rec.Body.Len() == 0 {
		t.Fatalf("panic reply: %d %q", rec.Code, rec.Body)
	}
}
