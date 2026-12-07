package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// OpenAPIPath is the fixed, unauthenticated path of the generated OpenAPI document.
// Only the machine-readable JSON is served — no interactive UI.
const OpenAPIPath = "/api-docs/openapi.json"

// OpenAPIController serves the generated OpenAPI document.
type OpenAPIController struct {
	spec []byte
}

// NewOpenAPIController creates a new OpenAPIController serving the given document.
func NewOpenAPIController(spec []byte) *OpenAPIController {
	return &OpenAPIController{spec: spec}
}

// RegisterRoutes registers the OpenAPI document route on the root router.
func (c *OpenAPIController) RegisterRoutes(router gin.IRoutes) {
	router.GET(OpenAPIPath, c.GetSpec)
}

// GetSpec returns the OpenAPI document.
func (c *OpenAPIController) GetSpec(ctx *gin.Context) {
	ctx.Data(http.StatusOK, "application/json; charset=utf-8", c.spec)
}
