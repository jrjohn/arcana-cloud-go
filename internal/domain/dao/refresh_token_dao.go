package dao

import (
	"context"
	"time"

	"github.com/jrjohn/arcana-cloud-go/internal/domain/entity"
)

// RefreshTokenDAO extends BaseDAO with refresh token-specific data access operations.
type RefreshTokenDAO interface {
	BaseDAO[entity.RefreshToken, uint]

	// FindByToken retrieves a refresh token by its value.
	// Only returns non-revoked tokens.
	// Returns nil, nil if the token is not found or is revoked.
	FindByToken(ctx context.Context, token string) (*entity.RefreshToken, error)

	// RevokeByToken revokes a specific refresh token by setting its revoked flag. It reports
	// whether this call did it: false when the token was revoked before or does not exist.
	RevokeByToken(ctx context.Context, token string) (bool, error)

	// RevokeBySessionID revokes every refresh token of a session.
	RevokeBySessionID(ctx context.Context, sessionID string) error

	// IsSessionActive reports whether the session has a token that is not revoked and not expired.
	IsSessionActive(ctx context.Context, sessionID string) (bool, error)

	// RevokeAllByUserID revokes all refresh tokens for a specific user.
	// This is useful for logout-from-all-devices functionality.
	RevokeAllByUserID(ctx context.Context, userID uint) error

	// DeleteExpired removes the tokens that expired before the given time, for good, and returns
	// how many. The daily cleanup job calls it.
	DeleteExpired(ctx context.Context, before time.Time) (int64, error)

	// CountExpired returns how many tokens DeleteExpired would remove.
	CountExpired(ctx context.Context, before time.Time) (int64, error)
}
