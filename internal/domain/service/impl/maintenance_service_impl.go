package impl

import (
	"context"
	"time"

	"github.com/jrjohn/arcana-cloud-go/internal/domain/repository"
	"github.com/jrjohn/arcana-cloud-go/internal/domain/service"
)

// maintenanceService implements service.MaintenanceService
type maintenanceService struct {
	refreshTokenRepo repository.RefreshTokenRepository
}

// NewMaintenanceService creates a new MaintenanceService instance
func NewMaintenanceService(refreshTokenRepo repository.RefreshTokenRepository) service.MaintenanceService {
	return &maintenanceService{refreshTokenRepo: refreshTokenRepo}
}

func (s *maintenanceService) PurgeExpiredTokens(ctx context.Context, retention time.Duration, dryRun bool) (int64, error) {
	if retention <= 0 {
		retention = service.DefaultTokenRetention
	}
	before := time.Now().Add(-retention)
	if dryRun {
		return s.refreshTokenRepo.CountExpired(ctx, before)
	}
	return s.refreshTokenRepo.DeleteExpired(ctx, before)
}
