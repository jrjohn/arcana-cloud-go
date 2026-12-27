package di

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"github.com/jrjohn/arcana-cloud-go/internal/health"
)

// provideReadinessChecks lists what this process needs to serve requests. Every layer opens its
// own connections; the next layer is not checked, or one outage would take all layers out.
func provideReadinessChecks(sqlDB *SQLDatabase, mongoDB *MongoDatabase, redisClient *redis.Client) health.Checks {
	checks := health.Checks{
		"redis": func(ctx context.Context) error { return redisClient.Ping(ctx).Err() },
	}
	if mongoDB.Client != nil {
		checks["database"] = func(ctx context.Context) error { return mongoDB.Client.Ping(ctx, nil) }
		return checks
	}
	checks["database"] = func(ctx context.Context) error {
		db, err := sqlDB.DB.DB()
		if err != nil {
			return err
		}
		return db.PingContext(ctx)
	}
	return checks
}

// registerHealthRoutes mounts the probes used by the Kubernetes manifests and docker-compose
// healthchecks: liveness (/health, /health/live) looks at the process only, readiness (/ready)
// also at the database and Redis.
func registerHealthRoutes(router *gin.Engine, ready health.Checks) {
	live := func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	}
	router.GET("/health", live)
	router.GET("/health/live", live)
	router.GET("/ready", gin.WrapF(ready.Handler()))
}
