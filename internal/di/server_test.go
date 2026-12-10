package di

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"

	"github.com/jrjohn/arcana-cloud-go/internal/config"
)

// The probes are served by the same engine the server builds at startup
// (provideGinEngine + registerHealthRoutes), so CORS/request-id middleware
// and the routes the k8s manifests hit are exercised together.
func TestHealthProbes_ServedByProductionEngine(t *testing.T) {
	router := provideGinEngine(&config.AppConfig{}, zap.NewNop())
	registerHealthRoutes(router)

	for path, want := range map[string]string{
		"/health": `{"status":"healthy"}`,
		"/ready":  `{"status":"ready"}`,
	} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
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
