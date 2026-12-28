package health

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestReady(t *testing.T) {
	up := func(context.Context) error { return nil }
	down := func(context.Context) error { return errors.New("dial tcp 10.0.0.1: refused") }
	release := make(chan struct{})
	defer close(release)
	hangs := func(context.Context) error { <-release; return nil }

	for name, c := range map[string]struct {
		checks Checks
		code   int
		body   string
	}{
		"all up":      {Checks{"database": up, "redis": up}, http.StatusOK, `{"status":"ready","checks":{"database":"up","redis":"up"}}`},
		"one is down": {Checks{"database": up, "redis": down}, http.StatusServiceUnavailable, `{"status":"not ready","checks":{"database":"up","redis":"down"}}`},
		"one hangs":   {Checks{"database": hangs, "redis": up}, http.StatusServiceUnavailable, `{"status":"not ready","checks":{"database":"down","redis":"up"}}`},
	} {
		t.Run(name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			start := time.Now()
			c.checks.handler(200*time.Millisecond)(rec, httptest.NewRequest(http.MethodGet, "/ready", nil))
			if rec.Code != c.code || rec.Body.String() != c.body+"\n" {
				t.Errorf("answer = %d %s, want %d %s", rec.Code, rec.Body, c.code, c.body)
			}
			if took := time.Since(start); took > 5*time.Second {
				t.Errorf("answer took %s", took)
			}
		})
	}
}
