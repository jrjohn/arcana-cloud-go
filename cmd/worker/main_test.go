package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"github.com/jrjohn/arcana-cloud-go/internal/health"
	"github.com/jrjohn/arcana-cloud-go/internal/jobs/queue"
)

// The worker is ready only while what its jobs need answers. The server's tests cover its handlers,
// scheduled jobs and connections: both use the same ones (package di).
func TestWorkerProbes(t *testing.T) {
	client := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1})
	defer func() { _ = client.Close() }()
	log := zap.NewNop()
	var down error
	mux := newMux(setupScheduler(client, queue.NewRedisQueue(client), log), setupLockManager(client, log),
		health.Checks{"database": func(context.Context) error { return down }})

	status := func() int {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ready", nil))
		return rec.Code
	}
	if got := status(); got != http.StatusOK {
		t.Errorf("ready = %d, want 200", got)
	}
	down = errors.New("down")
	if got := status(); got != http.StatusServiceUnavailable {
		t.Errorf("ready without the database = %d, want 503", got)
	}
}
