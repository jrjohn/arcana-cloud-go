package di

import (
	"net/http"
	"strings"
	"testing"

	"github.com/redis/go-redis/v9"

	"github.com/jrjohn/arcana-cloud-go/internal/testutil"
)

// The readiness of the running server follows its database and Redis; its liveness does not.
func TestServer_ReadyWhileDatabaseAndRedisAnswer(t *testing.T) {
	testutil.SkipIfNoRedis(t)
	client := redis.NewClient(&redis.Options{Addr: testutil.DefaultTestConfig().RedisAddr, DB: 8})
	s := bootServerWith(t, client, nil)
	s.start()

	want := func(status int, database, redis string) {
		t.Helper()
		body := s.wantStatus(http.MethodGet, "/ready", "", status)
		if !strings.Contains(body, `"checks":{"database":"`+database+`","redis":"`+redis+`"}`) {
			t.Errorf("/ready = %s, want database %s and redis %s", body, database, redis)
		}
		s.wantStatus(http.MethodGet, "/health", "", http.StatusOK)
		s.wantStatus(http.MethodGet, "/health/live", "", http.StatusOK)
	}

	want(http.StatusOK, "up", "up")

	db, err := s.db.DB()
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	want(http.StatusServiceUnavailable, "down", "up")
}

func TestServer_NotReadyWithoutRedis(t *testing.T) {
	s := bootServer(t, nil) // its Redis does not answer
	s.start()
	if body := s.wantStatus(http.MethodGet, "/ready", "", http.StatusServiceUnavailable); !strings.Contains(body, `"database":"up","redis":"down"`) {
		t.Errorf("/ready = %s", body)
	}
	s.wantStatus(http.MethodGet, "/health/live", "", http.StatusOK)
}
