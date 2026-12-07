package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/jrjohn/arcana-cloud-go/api/openapi"
)

func TestOpenAPIController_ServesSpecWithMainRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	NewOpenAPIController(openapi.Spec).RegisterRoutes(router)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, OpenAPIPath, nil))

	if w.Code != http.StatusOK {
		t.Fatalf("GET %s = %d, want 200", OpenAPIPath, w.Code)
	}
	var doc struct {
		OpenAPI string                            `json:"openapi"`
		Paths   map[string]map[string]interface{} `json:"paths"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &doc); err != nil {
		t.Fatalf("spec is not JSON: %v", err)
	}
	if len(doc.OpenAPI) == 0 || doc.OpenAPI[0] != '3' {
		t.Fatalf("openapi version = %q, want 3.x", doc.OpenAPI)
	}
	want := map[string][]string{
		"/api/v1/auth/register":     {"post"},
		"/api/v1/auth/login":        {"post"},
		"/api/v1/auth/refresh":      {"post"},
		"/api/v1/users":             {"get"},
		"/api/v1/users/me":          {"get", "put"},
		"/api/v1/users/me/password": {"put"},
		"/api/v1/users/{id}":        {"get", "delete"},
		"/api/v1/plugins":           {"get"},
		"/api/v1/jobs":              {"post"},
		"/api/v1/ssr/status":        {"get"},
	}
	for path, methods := range want {
		ops, ok := doc.Paths[path]
		if !ok {
			t.Errorf("spec missing path %s", path)
			continue
		}
		for _, m := range methods {
			if _, ok := ops[m]; !ok {
				t.Errorf("spec missing %s %s", m, path)
			}
		}
	}
	// Request bodies must be described for write endpoints.
	if _, ok := doc.Paths["/api/v1/auth/register"]["post"].(map[string]interface{})["requestBody"]; !ok {
		t.Error("register has no requestBody")
	}
}
