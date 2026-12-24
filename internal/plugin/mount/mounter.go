// Package mount connects the HTTP extension points of native plugins (routes
// and middleware) to the server's Gin router.
package mount

import (
	"fmt"
	"net/http"
	"path"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/jrjohn/arcana-cloud-go/internal/dto/response"
	"github.com/jrjohn/arcana-cloud-go/internal/middleware"
	pluginapi "github.com/jrjohn/arcana-cloud-go/internal/plugin/api"
	"github.com/jrjohn/arcana-cloud-go/internal/security"
)

// RoutePrefix is where plugin routes live inside the API group. The plugin key
// follows it, so a plugin can reach neither core routes nor another plugin's.
const RoutePrefix = "/ext"

var allowedMethods = []string{
	http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete,
}

// Mounter mounts plugin routes and middleware. Attach and every commit
// returned by Prepare must run before the HTTP server starts serving.
type Mounter struct {
	auth     *middleware.AuthMiddleware
	security *security.SecurityService
	active   func(key string) bool
	logger   *zap.Logger

	routes *gin.RouterGroup
	chain  []*middlewareEntry // sorted by priority, then key
}

// New creates a Mounter. active reports whether a plugin is running; routes and
// middleware of a plugin that is not running are inert.
func New(auth *middleware.AuthMiddleware, sec *security.SecurityService, active func(string) bool, logger *zap.Logger) *Mounter {
	return &Mounter{auth: auth, security: sec, active: active, logger: logger}
}

// Attach creates the authenticated group that plugin routes are mounted in.
func (m *Mounter) Attach(api *gin.RouterGroup) {
	m.routes = api.Group(RoutePrefix, m.auth.Authenticate())
}

// Prepare collects and validates the plugin's routes and middleware. Nothing is
// mounted until the returned commit runs.
func (m *Mounter) Prepare(info pluginapi.PluginInfo, p pluginapi.Plugin) (func(), error) {
	if m.routes == nil {
		return nil, fmt.Errorf("no router attached")
	}

	var routes []mountedRoute
	if rest, ok := p.(pluginapi.RESTEndpointPlugin); ok {
		var err error
		if routes, err = m.prepareRoutes(info.Key, rest.Routes()); err != nil {
			return nil, err
		}
	}

	var entry *middlewareEntry
	if mw, ok := p.(pluginapi.MiddlewarePlugin); ok {
		var err error
		if entry, err = m.prepareMiddleware(info.Key, mw); err != nil {
			return nil, err
		}
	}

	return func() {
		for _, r := range routes {
			m.routes.Handle(r.method, r.path, r.handlers...)
			m.logger.Info("plugin route mounted", zap.String("key", info.Key),
				zap.String("method", r.method), zap.String("path", m.routes.BasePath()+r.path))
		}
		if entry != nil {
			m.insert(entry)
			m.logger.Info("plugin middleware mounted", zap.String("key", info.Key), zap.Int("priority", entry.priority))
		}
	}, nil
}

type mountedRoute struct {
	method, path string
	handlers     []gin.HandlerFunc
}

func (m *Mounter) prepareRoutes(key string, routes []pluginapi.Route) (out []mountedRoute, err error) {
	// Gin panics on a conflicting or malformed pattern. A plugin has its own
	// path prefix, so registering on an empty router finds every conflict.
	defer func() {
		if r := recover(); r != nil {
			out, err = nil, fmt.Errorf("invalid routes: %v", r)
		}
	}()
	scratch := &gin.New().RouterGroup

	for _, route := range routes {
		if err := validateRoute(route); err != nil {
			return nil, err
		}
		handler := http.Handler(route.Handler)
		for _, mw := range slices.Backward(route.Middlewares) {
			if handler = mw(handler); handler == nil {
				return nil, fmt.Errorf("route %s %s: middleware returned a nil handler", route.Method, route.Path)
			}
		}

		handlers := []gin.HandlerFunc{m.requireRunning(key)}
		if route.AdminOnly {
			handlers = append(handlers, m.auth.RequireAdmin())
		}
		handlers = append(handlers, m.serveRoute(key, handler))

		r := mountedRoute{method: route.Method, path: "/" + key + strings.TrimSuffix(route.Path, "/"), handlers: handlers}
		scratch.Handle(r.method, r.path, handlers...)
		out = append(out, r)
	}
	return out, nil
}

func validateRoute(route pluginapi.Route) error {
	if !slices.Contains(allowedMethods, route.Method) {
		return fmt.Errorf("route %q %q: method not allowed", route.Method, route.Path)
	}
	if route.Handler == nil {
		return fmt.Errorf("route %s %s: no handler", route.Method, route.Path)
	}
	// Gin joins paths with path.Join, so ".." would climb out of the prefix.
	clean := path.Clean(route.Path)
	if !strings.HasPrefix(route.Path, "/") || strings.ContainsAny(route.Path, `\?#`) ||
		(route.Path != clean && route.Path != clean+"/") {
		return fmt.Errorf("route %s %q: path must be absolute and clean", route.Method, route.Path)
	}
	return nil
}

func (m *Mounter) requireRunning(key string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !m.active(key) {
			c.AbortWithStatusJSON(http.StatusNotFound, response.NewError[any]("plugin is not running"))
		}
	}
}

// serveRoute runs a plugin handler. Path parameters are available through
// http.Request.PathValue and the authenticated user through CallerFromContext.
func (m *Mounter) serveRoute(key string, handler http.Handler) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer m.recoverPlugin(c, key)
		req := c.Request
		if claims := m.security.GetCurrentClaims(c); claims != nil {
			req = req.WithContext(pluginapi.WithCaller(req.Context(), pluginapi.Caller{
				UserID: claims.UserID, Username: claims.Username, Role: string(claims.Role),
			}))
		}
		for _, p := range c.Params {
			req.SetPathValue(p.Key, p.Value)
		}
		handler.ServeHTTP(c.Writer, req)
	}
}

// recoverPlugin must be deferred directly.
func (m *Mounter) recoverPlugin(c *gin.Context, key string) {
	if r := recover(); r != nil {
		m.logPanic(c, key, r)
	}
}

func (m *Mounter) logPanic(c *gin.Context, key string, r any) {
	m.logger.Error("panic in plugin request handling", zap.String("key", key),
		zap.String("method", c.Request.Method), zap.String("path", c.Request.URL.Path),
		zap.Any("panic", r), zap.ByteString("stack", debug.Stack()))
	c.Abort()
	if !c.Writer.Written() {
		c.JSON(http.StatusInternalServerError, response.NewError[any]("internal server error"))
	}
}
