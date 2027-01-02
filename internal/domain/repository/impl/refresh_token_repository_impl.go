package impl

import (
	"context"
	"time"

	"github.com/jrjohn/arcana-cloud-go/internal/domain/dao"
	"github.com/jrjohn/arcana-cloud-go/internal/domain/entity"
	"github.com/jrjohn/arcana-cloud-go/internal/domain/repository"
)

// refreshTokenRepository implements repository.RefreshTokenRepository by delegating to RefreshTokenDAO.
type refreshTokenRepository struct {
	dao dao.RefreshTokenDAO
}

// NewRefreshTokenRepository creates a new RefreshTokenRepository instance.
func NewRefreshTokenRepository(refreshTokenDAO dao.RefreshTokenDAO) repository.RefreshTokenRepository {
	return &refreshTokenRepository{dao: refreshTokenDAO}
}

// Create inserts a new refresh token.
func (r *refreshTokenRepository) Create(ctx context.Context, token *entity.RefreshToken) error {
	return r.dao.Create(ctx, token)
}

// GetByToken retrieves a refresh token by its value.
func (r *refreshTokenRepository) GetByToken(ctx context.Context, token string) (*entity.RefreshToken, error) {
	return r.dao.FindByToken(ctx, token)
}

// RevokeByToken revokes a specific refresh token and reports whether this call did it.
func (r *refreshTokenRepository) RevokeByToken(ctx context.Context, token string) (bool, error) {
	return r.dao.RevokeByToken(ctx, token)
}

// RevokeBySessionID revokes every refresh token of a session.
func (r *refreshTokenRepository) RevokeBySessionID(ctx context.Context, sessionID string) error {
	return r.dao.RevokeBySessionID(ctx, sessionID)
}

// IsSessionActive reports whether the session was not ended and has not expired.
func (r *refreshTokenRepository) IsSessionActive(ctx context.Context, sessionID string) (bool, error) {
	return r.dao.IsSessionActive(ctx, sessionID)
}

// RevokeAllByUserID revokes all refresh tokens for a specific user.
func (r *refreshTokenRepository) RevokeAllByUserID(ctx context.Context, userID uint) error {
	return r.dao.RevokeAllByUserID(ctx, userID)
}

// DeleteExpired removes the tokens that expired before the given time.
func (r *refreshTokenRepository) DeleteExpired(ctx context.Context, before time.Time) (int64, error) {
	return r.dao.DeleteExpired(ctx, before)
}

// CountExpired returns how many tokens DeleteExpired would remove.
func (r *refreshTokenRepository) CountExpired(ctx context.Context, before time.Time) (int64, error) {
	return r.dao.CountExpired(ctx, before)
}
