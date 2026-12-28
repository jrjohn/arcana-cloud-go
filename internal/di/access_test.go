package di

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/jrjohn/arcana-cloud-go/internal/domain/entity"
)

// Who may call which route of the running server. The controllers have tests of their own, but
// those call the handlers without the routes, so nothing else notices a missing check.
func TestServer_RoutesCheckTheCaller(t *testing.T) {
	s := bootServer(t, nil)
	s.start()
	user := s.token(entity.RoleUser)

	signedIn := [][2]string{
		{http.MethodPost, "/api/v1/auth/logout-all"},
		{http.MethodGet, "/api/v1/users/me"},
		{http.MethodPut, "/api/v1/users/me"},
		{http.MethodPut, "/api/v1/users/me/password"},
		{http.MethodGet, "/api/v1/users/1"},
		{http.MethodGet, "/api/v1/users/username/alice"},
		{http.MethodPost, "/api/v1/ssr/react/Page"},
		{http.MethodPost, "/api/v1/ssr/angular/Page"},
	}
	admin := [][2]string{
		{http.MethodGet, "/api/v1/users"},
		{http.MethodDelete, "/api/v1/users/1"},
		{http.MethodGet, "/api/v1/jobs/queues"},
		{http.MethodGet, "/api/v1/jobs/dashboard"},
		{http.MethodPost, "/api/v1/jobs"},
		{http.MethodGet, "/api/v1/jobs/1"},
		{http.MethodDelete, "/api/v1/jobs/1"},
		{http.MethodPost, "/api/v1/jobs/1/retry"},
		{http.MethodGet, "/api/v1/jobs/dlq"},
		{http.MethodPost, "/api/v1/jobs/dlq/1/retry"},
		{http.MethodDelete, "/api/v1/jobs/dlq"},
		{http.MethodGet, "/api/v1/jobs/scheduled"},
		{http.MethodPost, "/api/v1/ssr/cache/clear"},
		{http.MethodGet, "/api/v1/plugins"},
		{http.MethodGet, "/api/v1/plugins/key"},
		{http.MethodPost, "/api/v1/plugins/install"},
		{http.MethodPost, "/api/v1/plugins/key/enable"},
		{http.MethodPost, "/api/v1/plugins/key/disable"},
		{http.MethodDelete, "/api/v1/plugins/key"},
	}
	for _, route := range append(signedIn, admin...) {
		s.wantStatus(route[0], route[1], "", http.StatusUnauthorized)
	}
	for _, route := range admin {
		s.wantStatus(route[0], route[1], user, http.StatusForbidden)
	}
	// Control: the same routes let an administrator in.
	s.wantStatus(http.MethodPost, "/api/v1/ssr/cache/clear", s.token(entity.RoleAdmin), http.StatusOK)
	s.wantStatus(http.MethodGet, "/api/v1/users", s.token(entity.RoleAdmin), http.StatusOK)
	s.wantStatus(http.MethodGet, "/api/v1/jobs/scheduled", s.token(entity.RoleAdmin), http.StatusOK)
}

// The API of the running server is limited per client; probes are not.
func TestServer_LimitsTheAPI(t *testing.T) {
	s := bootServer(t, map[string]string{
		"ARCANA_RESILIENCE_RATE_LIMIT_RATE":   "1",
		"ARCANA_RESILIENCE_RATE_LIMIT_PERIOD": "1h",
		"ARCANA_RESILIENCE_RATE_LIMIT_BURST":  "2",
	})
	s.start()

	for range 2 {
		s.wantStatus(http.MethodPost, "/api/v1/auth/login", "", http.StatusBadRequest)
	}
	s.wantStatus(http.MethodPost, "/api/v1/auth/login", "", http.StatusTooManyRequests)
	s.wantStatus(http.MethodGet, "/health", "", http.StatusOK)
}

// "Log out everywhere" ends the sessions of the caller, not only the one it was called with.
func TestServer_LogoutAllEndsEverySession(t *testing.T) {
	s := bootServer(t, nil)
	s.start()

	type session struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	open := func(path string, body any) session {
		resp, text := s.request(http.MethodPost, path, "", body)
		var answer struct {
			Data session `json:"data"`
		}
		if err := json.Unmarshal([]byte(text), &answer); err != nil || answer.Data.RefreshToken == "" {
			t.Fatalf("%s = %d %s", path, resp.StatusCode, text)
		}
		return answer.Data
	}
	password := "Passw0rd!" + t.Name()
	phone := open("/api/v1/auth/register", map[string]string{"username": "ada", "email": "ada@example.com", "password": password})
	laptop := open("/api/v1/auth/login", map[string]string{"username_or_email": "ada", "password": password})
	other := open("/api/v1/auth/register", map[string]string{"username": "bob", "email": "bob@example.com", "password": password})

	s.wantStatus(http.MethodPost, "/api/v1/auth/logout-all", laptop.AccessToken, http.StatusOK)

	for name, want := range map[string]struct {
		session
		status int
	}{"phone": {phone, 401}, "laptop": {laptop, 401}, "another user": {other, 200}} {
		resp, text := s.request(http.MethodPost, "/api/v1/auth/refresh", "", map[string]string{"refresh_token": want.RefreshToken})
		if resp.StatusCode != want.status {
			t.Errorf("%s: refresh = %d %s, want %d", name, resp.StatusCode, text, want.status)
		}
	}
}
