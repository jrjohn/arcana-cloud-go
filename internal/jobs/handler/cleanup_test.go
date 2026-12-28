package handler

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/jrjohn/arcana-cloud-go/internal/domain/entity"
	serviceimpl "github.com/jrjohn/arcana-cloud-go/internal/domain/service/impl"
	"github.com/jrjohn/arcana-cloud-go/internal/testutil/mocks"
)

func TestCleanup(t *testing.T) {
	day := 24 * time.Hour
	for name, c := range map[string]struct {
		payload CleanupJobPayload
		fails   bool
		kept    []string
	}{
		"older than a week":              {CleanupJobPayload{Type: CleanupExpiredTokens, OlderThan: 7}, false, []string{"1 day", "valid"}},
		"no age given: the safe default": {CleanupJobPayload{Type: CleanupExpiredTokens}, false, []string{"1 day", "10 days", "valid"}},
		"dry run":                        {CleanupJobPayload{Type: CleanupExpiredTokens, OlderThan: 7, DryRun: true}, false, []string{"1 day", "10 days", "40 days", "valid"}},
		"negative age":                   {CleanupJobPayload{Type: CleanupExpiredTokens, OlderThan: -1}, true, []string{"1 day", "10 days", "40 days", "valid"}},
		"unknown type":                   {CleanupJobPayload{Type: "old_logs", OlderThan: 7}, true, []string{"1 day", "10 days", "40 days", "valid"}},
	} {
		t.Run(name, func(t *testing.T) {
			tokens := mocks.NewMockRefreshTokenRepository()
			for token, expired := range map[string]time.Duration{"valid": -day, "1 day": day, "10 days": 10 * day, "40 days": 40 * day} {
				tokens.AddToken(&entity.RefreshToken{Token: token, ExpiresAt: time.Now().Add(-expired)})
			}
			err := Cleanup(serviceimpl.NewMaintenanceService(tokens), zap.NewNop())(context.Background(), c.payload)
			if (err != nil) != c.fails {
				t.Errorf("error = %v, want one: %t", err, c.fails)
			}
			for _, token := range []string{"1 day", "10 days", "40 days", "valid"} {
				found, _ := tokens.GetByToken(context.Background(), token)
				if want := slices.Contains(c.kept, token); (found != nil) != want {
					t.Errorf("token %q kept = %t, want %t", token, found != nil, want)
				}
			}
		})
	}
}

func TestCleanup_ReportsAFailure(t *testing.T) {
	tokens := mocks.NewMockRefreshTokenRepository()
	tokens.DeleteExpiredErr = errors.New("database is down")
	err := Cleanup(serviceimpl.NewMaintenanceService(tokens), zap.NewNop())(context.Background(), CleanupJobPayload{Type: CleanupExpiredTokens})
	if !errors.Is(err, tokens.DeleteExpiredErr) {
		t.Errorf("error = %v, want the database error", err)
	}
}
