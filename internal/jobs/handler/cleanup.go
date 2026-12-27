package handler

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/jrjohn/arcana-cloud-go/internal/domain/service"
)

// CleanupExpiredTokens is the only CleanupJobPayload.Type there is.
const CleanupExpiredTokens = "expired_tokens"

// Cleanup returns the handler of "cleanup" jobs. A type it does not know fails the job, so that a
// job that cleans nothing is not reported as completed.
func Cleanup(maintenance service.MaintenanceService, logger *zap.Logger) func(context.Context, CleanupJobPayload) error {
	return func(ctx context.Context, payload CleanupJobPayload) error {
		if payload.Type != CleanupExpiredTokens {
			return fmt.Errorf("unknown cleanup type %q", payload.Type)
		}
		if payload.OlderThan < 0 {
			return fmt.Errorf("older_than_days must not be negative: %d", payload.OlderThan)
		}
		count, err := maintenance.PurgeExpiredTokens(ctx, time.Duration(payload.OlderThan)*24*time.Hour, payload.DryRun)
		if err != nil {
			return fmt.Errorf("clean up expired tokens: %w", err)
		}
		logger.Info("Cleaned up expired refresh tokens", zap.Int64("count", count), zap.Bool("dry_run", payload.DryRun))
		return nil
	}
}
