package di

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// registerHealthRoutes mounts the liveness (/health) and readiness (/ready)
// probes used by the Kubernetes manifests and docker-compose healthchecks.
func registerHealthRoutes(router *gin.Engine) {
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})
	router.GET("/ready", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})
}
