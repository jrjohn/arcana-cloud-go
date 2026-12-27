// Package health answers the readiness probe.
package health

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

// Timeout bounds one readiness answer, so a probe with timeoutSeconds: 3 gets one even when a
// dependency hangs.
const Timeout = 2 * time.Second

// Checks maps a dependency to a function that returns nil while it answers.
type Checks map[string]func(ctx context.Context) error

type answer struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks"`
}

// Handler answers 200 while every dependency answers, otherwise 503 with the ones that are down.
// The reason is not part of the answer: the probe needs no login.
func (c Checks) Handler() http.HandlerFunc {
	return c.handler(Timeout)
}

func (c Checks) handler(timeout time.Duration) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		result, code := answer{Status: "ready", Checks: map[string]string{}}, http.StatusOK
		for name, err := range c.run(r.Context(), timeout) {
			result.Checks[name] = "up"
			if err != nil {
				result.Checks[name] = "down"
				result.Status, code = "not ready", http.StatusServiceUnavailable
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(result)
	}
}

var errNoAnswer = errors.New("no answer in time")

// run runs all checks at once. One that ignores its context counts as down after the timeout.
func (c Checks) run(ctx context.Context, timeout time.Duration) map[string]error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	type outcome struct {
		name string
		err  error
	}
	outcomes := make(chan outcome, len(c))
	results := make(map[string]error, len(c))
	for name, check := range c {
		results[name] = errNoAnswer
		go func() { outcomes <- outcome{name, check(ctx)} }()
	}
	for range c {
		select {
		case o := <-outcomes:
			results[o.name] = o.err
		case <-ctx.Done():
			return results
		}
	}
	return results
}
