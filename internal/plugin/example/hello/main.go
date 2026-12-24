// Command hello is a sample native plugin with a route, a middleware and an
// event listener. Build it with the server's Go version and flags:
//
//	go build -buildmode=plugin -ldflags=-w -o plugins/hello.so ./internal/plugin/example/hello
package main

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"

	"github.com/jrjohn/arcana-cloud-go/internal/plugin/api"
)

// ArcanaPlugin is the symbol the server looks up.
var ArcanaPlugin api.Plugin

// The plugin is allocated here, not in the declaration, so that it lives on the
// heap: the race detector does not see locks stored in a plugin's own global
// data and would report false races.
func init() { ArcanaPlugin = &helloPlugin{} }

type helloPlugin struct {
	mu         sync.Mutex
	greeting   string
	running    bool
	registered []string
}

func (p *helloPlugin) Info() api.PluginInfo {
	return api.PluginInfo{
		Key: "hello", Name: "Hello", Description: "Sample plugin", Version: "1.0.0", Author: "Arcana",
		Type: api.TypeRESTEndpoint,
	}
}

func (p *helloPlugin) Init(_ context.Context, config map[string]any) error {
	p.greeting = "Hello"
	if g, ok := config["greeting"].(string); ok {
		p.greeting = g
	}
	return nil
}

func (p *helloPlugin) Start(context.Context) error { p.setRunning(true); return nil }
func (p *helloPlugin) Stop(context.Context) error  { p.setRunning(false); return nil }

func (p *helloPlugin) setRunning(running bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.running = running
}

func (p *helloPlugin) Health(context.Context) (api.HealthStatus, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.running {
		return api.HealthStatus{Status: "unhealthy", Message: "not running"}, nil
	}
	return api.HealthStatus{Status: "healthy"}, nil
}

// Routes are mounted under /api/v1/ext/hello and require an access token.
func (p *helloPlugin) Routes() []api.Route {
	return []api.Route{
		{Method: http.MethodGet, Path: "/greet/:name", Handler: p.greet},
		{Method: http.MethodGet, Path: "/registered", AdminOnly: true, Handler: p.listRegistered},
	}
}

func (p *helloPlugin) greet(w http.ResponseWriter, r *http.Request) {
	caller, _ := api.CallerFromContext(r.Context())
	writeJSON(w, map[string]any{"message": p.greeting + ", " + r.PathValue("name"), "caller": caller.Username})
}

func (p *helloPlugin) listRegistered(w http.ResponseWriter, _ *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	writeJSON(w, map[string]any{"registered": p.registered})
}

func writeJSON(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}

// Middleware marks every /api/v1 response.
func (p *helloPlugin) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Hello-Plugin", "1.0.0")
			next.ServeHTTP(w, r)
		})
	}
}

func (p *helloPlugin) Priority() int { return 100 }

func (p *helloPlugin) Events() []string { return []string{"user.registered"} }

func (p *helloPlugin) HandleEvent(_ context.Context, event api.Event) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if name, ok := event.Payload["username"].(string); ok {
		p.registered = append(p.registered, name)
	}
	return nil
}

func main() {} // required by the compiler, never called in a plugin
