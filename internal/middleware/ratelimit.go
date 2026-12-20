package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jrjohn/arcana-cloud-go/internal/resilience"
)

// RateLimitConfig configures the per-client-IP token bucket.
type RateLimitConfig struct {
	Rate   int
	Period time.Duration
	Burst  int
	// IdleTTL evicts a client IP's bucket after this long without requests
	// (default 10m). SweepInterval is how often eviction runs (default IdleTTL/2).
	IdleTTL       time.Duration
	SweepInterval time.Duration
}

type clientBucket struct {
	limiter  *resilience.TokenBucketLimiter
	lastSeen atomic.Int64 // unix nanos
}

// RateLimiter holds one token bucket per client IP and evicts idle ones so
// memory stays bounded by the number of recently active clients.
type RateLimiter struct {
	cfg     RateLimitConfig
	buckets sync.Map // client IP -> *clientBucket
	now     func() time.Time

	stopOnce sync.Once
	stop     chan struct{}
	done     chan struct{}
}

// NewRateLimiter builds a limiter; call Start to run idle eviction and Stop to end it.
func NewRateLimiter(cfg RateLimitConfig) *RateLimiter {
	if cfg.IdleTTL <= 0 {
		cfg.IdleTTL = 10 * time.Minute
	}
	if cfg.SweepInterval <= 0 {
		cfg.SweepInterval = cfg.IdleTTL / 2
	}
	return &RateLimiter{cfg: cfg, now: time.Now, stop: make(chan struct{}), done: make(chan struct{})}
}

// Handler rejects requests with 429 once a client IP exhausts its bucket.
func (rl *RateLimiter) Handler() gin.HandlerFunc {
	retryAfter := rl.cfg.Period / time.Duration(max(rl.cfg.Rate, 1))
	retryAfterSecs := strconv.Itoa(max(int(retryAfter.Seconds()+0.999), 1))

	return func(c *gin.Context) {
		if !rl.allow(c.ClientIP()) {
			c.Header("Retry-After", retryAfterSecs)
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"message": "rate limit exceeded",
			})
			return
		}
		c.Next()
	}
}

func (rl *RateLimiter) allow(ip string) bool {
	b, ok := rl.buckets.Load(ip)
	if !ok {
		b, _ = rl.buckets.LoadOrStore(ip, &clientBucket{limiter: resilience.NewTokenBucketLimiter(&resilience.RateLimiterConfig{
			Name:      "http:" + ip,
			Rate:      rl.cfg.Rate,
			Period:    rl.cfg.Period,
			BurstSize: rl.cfg.Burst,
		})})
	}
	cb := b.(*clientBucket)
	cb.lastSeen.Store(rl.now().UnixNano())
	return cb.limiter.Allow()
}

// Sweep evicts buckets idle for longer than IdleTTL and returns how many were removed.
func (rl *RateLimiter) Sweep() int {
	cutoff := rl.now().Add(-rl.cfg.IdleTTL).UnixNano()
	removed := 0
	rl.buckets.Range(func(k, v any) bool {
		if v.(*clientBucket).lastSeen.Load() < cutoff {
			rl.buckets.CompareAndDelete(k, v)
			removed++
		}
		return true
	})
	return removed
}

// Len returns the number of tracked client IPs.
func (rl *RateLimiter) Len() int {
	n := 0
	rl.buckets.Range(func(_, _ any) bool { n++; return true })
	return n
}

// Start runs Sweep every SweepInterval until Stop is called.
func (rl *RateLimiter) Start() {
	go func() {
		defer close(rl.done)
		t := time.NewTicker(rl.cfg.SweepInterval)
		defer t.Stop()
		for {
			select {
			case <-rl.stop:
				return
			case <-t.C:
				rl.Sweep()
			}
		}
	}()
}

// Stop ends the sweeper and waits for it to exit. Safe to call more than once;
// must only be called after Start.
func (rl *RateLimiter) Stop() {
	rl.stopOnce.Do(func() { close(rl.stop) })
	<-rl.done
}
