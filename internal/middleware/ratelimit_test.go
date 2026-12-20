package middleware

import (
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func rateLimitedEngine(rl *RateLimiter) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(rl.Handler())
	r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })
	return r
}

func hit(r http.Handler, ip string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.RemoteAddr = ip + ":1234"
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestRateLimit_Returns429OverQuotaPerClientIP(t *testing.T) {
	r := rateLimitedEngine(NewRateLimiter(RateLimitConfig{Rate: 1, Period: time.Hour, Burst: 2}))

	for i := range 2 {
		if rec := hit(r, "10.0.0.1"); rec.Code != http.StatusOK {
			t.Fatalf("request %d within burst: status %d, want 200", i+1, rec.Code)
		}
	}
	rec := hit(r, "10.0.0.1")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("over quota: status %d, want 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("429 without Retry-After header")
	}
	if rec := hit(r, "10.0.0.2"); rec.Code != http.StatusOK {
		t.Fatalf("other client: status %d, want 200", rec.Code)
	}
}

func TestRateLimit_RefillsOverTime(t *testing.T) {
	r := rateLimitedEngine(NewRateLimiter(RateLimitConfig{Rate: 1, Period: 20 * time.Millisecond, Burst: 1}))
	if rec := hit(r, "10.0.0.3"); rec.Code != http.StatusOK {
		t.Fatalf("first: %d", rec.Code)
	}
	if rec := hit(r, "10.0.0.3"); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("second: %d, want 429", rec.Code)
	}
	time.Sleep(40 * time.Millisecond)
	if rec := hit(r, "10.0.0.3"); rec.Code != http.StatusOK {
		t.Fatalf("after refill: %d, want 200", rec.Code)
	}
}

// fakeClock lets the test move time without sleeping.
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fakeClock) now() time.Time      { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *fakeClock) add(d time.Duration) { c.mu.Lock(); c.t = c.t.Add(d); c.mu.Unlock() }

func TestRateLimit_SweepEvictsIdleKeepsActive(t *testing.T) {
	clk := &fakeClock{t: time.Unix(1_700_000_000, 0)}
	rl := NewRateLimiter(RateLimitConfig{Rate: 1, Period: time.Hour, Burst: 1, IdleTTL: 10 * time.Minute})
	rl.now = clk.now
	r := rateLimitedEngine(rl)

	hit(r, "10.0.0.10") // will go idle
	hit(r, "10.0.0.11") // stays active
	clk.add(6 * time.Minute)
	hit(r, "10.0.0.11")
	clk.add(6 * time.Minute) // .10 idle 12m, .11 idle 6m

	if n := rl.Sweep(); n != 1 {
		t.Fatalf("Sweep removed %d, want 1", n)
	}
	if _, ok := rl.buckets.Load("10.0.0.10"); ok {
		t.Fatal("idle IP not evicted")
	}
	if _, ok := rl.buckets.Load("10.0.0.11"); !ok {
		t.Fatal("active IP evicted")
	}
	// Active IP keeps its (exhausted) bucket: eviction did not reset its quota.
	if rec := hit(r, "10.0.0.11"); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("active IP quota reset by sweep: %d", rec.Code)
	}
}

// Control: before the TTL nothing is evicted.
func TestRateLimit_SweepKeepsWithinTTL(t *testing.T) {
	clk := &fakeClock{t: time.Unix(1_700_000_000, 0)}
	rl := NewRateLimiter(RateLimitConfig{Rate: 1, Period: time.Hour, Burst: 1, IdleTTL: 10 * time.Minute})
	rl.now = clk.now
	hit(rateLimitedEngine(rl), "10.0.0.12")
	clk.add(9 * time.Minute)
	if n := rl.Sweep(); n != 0 || rl.Len() != 1 {
		t.Fatalf("removed %d, len %d; want 0, 1", n, rl.Len())
	}
}

func TestRateLimit_BackgroundSweeperEvictsAndStops(t *testing.T) {
	before := runtime.NumGoroutine()
	rl := NewRateLimiter(RateLimitConfig{Rate: 1, Period: time.Hour, Burst: 1, IdleTTL: 20 * time.Millisecond, SweepInterval: 5 * time.Millisecond})
	hit(rateLimitedEngine(rl), "10.0.0.13")
	rl.Start()

	deadline := time.Now().Add(2 * time.Second)
	for rl.Len() != 0 {
		if time.Now().After(deadline) {
			t.Fatal("background sweeper never evicted the idle IP")
		}
		time.Sleep(5 * time.Millisecond)
	}
	rl.Stop()
	rl.Stop() // idempotent

	deadline = time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before {
		if time.Now().After(deadline) {
			t.Fatalf("goroutines %d > %d after Stop: sweeper leaked", runtime.NumGoroutine(), before)
		}
		time.Sleep(5 * time.Millisecond)
	}
}
