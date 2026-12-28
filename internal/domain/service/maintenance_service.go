package service

import (
	"context"
	"time"
)

// DefaultTokenRetention is how long an expired refresh token is kept when nothing else is asked for.
const DefaultTokenRetention = 30 * 24 * time.Hour

// MaintenanceService removes data that is no longer needed.
type MaintenanceService interface {
	// PurgeExpiredTokens deletes the refresh tokens that expired longer than retention ago and
	// returns how many. A retention of zero or less means DefaultTokenRetention. A dry run only counts.
	PurgeExpiredTokens(ctx context.Context, retention time.Duration, dryRun bool) (int64, error)
}
