package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func rateLimitedEngine(cfg RateLimitConfig) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RateLimit(cfg))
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
	r := rateLimitedEngine(RateLimitConfig{Rate: 1, Period: time.Hour, Burst: 2})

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
	// Another client has its own bucket.
	if rec := hit(r, "10.0.0.2"); rec.Code != http.StatusOK {
		t.Fatalf("other client: status %d, want 200", rec.Code)
	}
}

func TestRateLimit_RefillsOverTime(t *testing.T) {
	r := rateLimitedEngine(RateLimitConfig{Rate: 1, Period: 20 * time.Millisecond, Burst: 1})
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
