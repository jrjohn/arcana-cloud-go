package impl

import (
	"context"
	"testing"
	"time"

	"github.com/jrjohn/arcana-cloud-go/internal/domain/entity"
	"github.com/jrjohn/arcana-cloud-go/internal/testutil/mocks"
)

func TestMaintenanceService_PurgeExpiredTokens(t *testing.T) {
	const day = 24 * time.Hour
	tests := []struct {
		name      string
		retention time.Duration
		dryRun    bool
		counted   int64
		left      []string
	}{
		{"default retention", 0, false, 1, []string{"recent", "valid"}},
		{"negative retention: the default", -day, false, 1, []string{"recent", "valid"}},
		{"shorter retention", 7 * day, false, 2, []string{"valid"}},
		{"dry run", 7 * day, true, 2, []string{"old", "recent", "valid"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			tokens := mocks.NewMockRefreshTokenRepository()
			for id, name := range []string{"old", "recent", "valid"} {
				age := []time.Duration{31 * day, 29 * day, -day}[id]
				tokens.AddToken(&entity.RefreshToken{ID: uint(id + 1), Token: name, ExpiresAt: time.Now().Add(-age)})
			}

			n, err := NewMaintenanceService(tokens).PurgeExpiredTokens(ctx, tt.retention, tt.dryRun)
			if err != nil || n != tt.counted {
				t.Errorf("PurgeExpiredTokens = %d, %v; want %d", n, err, tt.counted)
			}
			left, err := tokens.CountExpired(ctx, time.Now().Add(365*day))
			if err != nil || left != int64(len(tt.left)) {
				t.Errorf("%d tokens left (%v), want %d", left, err, len(tt.left))
			}
			for _, name := range tt.left {
				if found, err := tokens.GetByToken(ctx, name); err != nil || found == nil {
					t.Errorf("token %q is gone (%v)", name, err)
				}
			}
		})
	}
}
