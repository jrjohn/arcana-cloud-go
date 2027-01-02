package di

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/jrjohn/arcana-cloud-go/internal/dto/response"
)

// Signing in, refreshing and signing out through the running server: the whole
// application over HTTP, with SQLite in the place of MySQL.

const sessionTestPassword = "Session-test-1!"

func (s *testServer) send(method, path, token string, body any) (int, response.AuthResponse) {
	s.t.Helper()
	resp, raw := s.request(method, path, token, body)
	var reply struct {
		Data response.AuthResponse `json:"data"`
	}
	_ = json.Unmarshal([]byte(raw), &reply) // replies without tokens leave it empty
	return resp.StatusCode, reply.Data
}

func (s *testServer) register(username string) {
	s.t.Helper()
	status, _ := s.send(http.MethodPost, "/api/v1/auth/register", "", map[string]string{
		"username": username, "email": username + "@example.com", "password": sessionTestPassword})
	s.wantCode("registering", status, http.StatusCreated)
}

func (s *testServer) login(username string) response.AuthResponse {
	s.t.Helper()
	status, tokens := s.send(http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"username_or_email": username, "password": sessionTestPassword})
	s.wantCode("signing in", status, http.StatusOK)
	return tokens
}

func (s *testServer) me(accessToken string) int {
	s.t.Helper()
	status, _ := s.send(http.MethodGet, "/api/v1/users/me", accessToken, nil)
	return status
}

func (s *testServer) refresh(refreshToken string) (int, response.AuthResponse) {
	s.t.Helper()
	return s.send(http.MethodPost, "/api/v1/auth/refresh", "", map[string]string{"refresh_token": refreshToken})
}

func (s *testServer) logout(accessToken string) int {
	s.t.Helper()
	status, _ := s.send(http.MethodPost, "/api/v1/auth/logout", accessToken, nil)
	return status
}

func (s *testServer) wantCode(what string, got, want int) {
	s.t.Helper()
	if got != want {
		s.t.Errorf("%s: status %d, want %d", what, got, want)
	}
}

func (s *testServer) wantRefused(what string, tokens response.AuthResponse) {
	s.t.Helper()
	s.wantCode("access token of "+what, s.me(tokens.AccessToken), http.StatusUnauthorized)
	status, _ := s.refresh(tokens.RefreshToken)
	s.wantCode("refresh token of "+what, status, http.StatusUnauthorized)
}

func (s *testServer) wantAccepted(what string, tokens response.AuthResponse) {
	s.t.Helper()
	s.wantCode("access token of "+what, s.me(tokens.AccessToken), http.StatusOK)
	status, _ := s.refresh(tokens.RefreshToken)
	s.wantCode("refresh token of "+what, status, http.StatusOK)
}

func TestLogout_EndsTheSessionOfThisDeviceOnly(t *testing.T) {
	s := bootServer(t, nil)
	s.start()
	s.register("alice")
	phone, laptop := s.login("alice"), s.login("alice")
	s.wantCode("phone before signing out", s.me(phone.AccessToken), http.StatusOK)

	s.wantCode("signing out", s.logout(phone.AccessToken), http.StatusOK)

	s.wantRefused("the phone", phone)
	s.wantAccepted("the laptop", laptop)
}

func TestLogoutAll_EndsEverySessionOfTheUser(t *testing.T) {
	s := bootServer(t, nil)
	s.start()
	s.register("alice")
	s.register("bob")
	phone, laptop, other := s.login("alice"), s.login("alice"), s.login("bob")
	s.wantCode("laptop before signing out", s.me(laptop.AccessToken), http.StatusOK)

	status, _ := s.send(http.MethodPost, "/api/v1/auth/logout-all", phone.AccessToken, nil)
	s.wantCode("signing out everywhere", status, http.StatusOK)

	s.wantRefused("the phone", phone)
	s.wantRefused("the laptop", laptop)
	s.wantAccepted("another user", other)
}

func TestLogout_AfterARefreshEndsTheWholeSession(t *testing.T) {
	s := bootServer(t, nil)
	s.start()
	s.register("alice")
	first := s.login("alice")
	status, second := s.refresh(first.RefreshToken)
	s.wantCode("refreshing", status, http.StatusOK)
	s.wantCode("access token from before the refresh", s.me(first.AccessToken), http.StatusOK)

	s.wantCode("signing out", s.logout(second.AccessToken), http.StatusOK)

	s.wantRefused("the session before the refresh", first)
	s.wantRefused("the session after the refresh", second)
}

func TestSessions_DatabaseGone_RefusesInsteadOfLettingIn(t *testing.T) {
	s := bootServer(t, nil)
	s.start()
	s.register("alice")
	tokens := s.login("alice")
	db, err := s.db.DB()
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	s.wantCode("access token without a database", s.me(tokens.AccessToken), http.StatusServiceUnavailable)
	s.wantCode("signing out without a database", s.logout(tokens.AccessToken), http.StatusInternalServerError)
}
