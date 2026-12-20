package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jrjohn/arcana-cloud-go/internal/resilience"
)

// RateLimitConfig configures the per-client-IP token bucket.
type RateLimitConfig struct {
	Rate   int
	Period time.Duration
	Burst  int
}

// RateLimit rejects requests with 429 once a client IP exhausts its token
// bucket. Each client IP gets its own resilience.TokenBucketLimiter.
func RateLimit(cfg RateLimitConfig) gin.HandlerFunc {
	var limiters sync.Map // client IP -> *resilience.TokenBucketLimiter
	retryAfter := cfg.Period / time.Duration(max(cfg.Rate, 1))
	retryAfterSecs := max(int(retryAfter.Seconds()+0.999), 1)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		l, ok := limiters.Load(ip)
		if !ok {
			l, _ = limiters.LoadOrStore(ip, resilience.NewTokenBucketLimiter(&resilience.RateLimiterConfig{
				Name:      "http:" + ip,
				Rate:      cfg.Rate,
				Period:    cfg.Period,
				BurstSize: cfg.Burst,
			}))
		}
		if !l.(*resilience.TokenBucketLimiter).Allow() {
			c.Header("Retry-After", strconv.Itoa(retryAfterSecs))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"message": "rate limit exceeded",
			})
			return
		}
		c.Next()
	}
}
