package gorm

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/jrjohn/arcana-cloud-go/internal/domain/dao"
	"github.com/jrjohn/arcana-cloud-go/internal/domain/entity"
)

// refreshTokenDAO implements dao.RefreshTokenDAO using GORM for SQL databases.
type refreshTokenDAO struct {
	*baseGormDAO[entity.RefreshToken]
}

// NewRefreshTokenDAO creates a new GORM-based RefreshTokenDAO.
func NewRefreshTokenDAO(db *gorm.DB) dao.RefreshTokenDAO {
	return &refreshTokenDAO{
		baseGormDAO: newBaseGormDAO[entity.RefreshToken](db),
	}
}

// FindByToken retrieves a refresh token by its value.
// Only returns non-revoked tokens with preloaded User data.
func (d *refreshTokenDAO) FindByToken(ctx context.Context, token string) (*entity.RefreshToken, error) {
	var refreshToken entity.RefreshToken
	err := d.getDB().WithContext(ctx).
		Preload("User").
		Where("token = ? AND revoked = ?", token, false).
		First(&refreshToken).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &refreshToken, nil
}

// RevokeByToken revokes a specific refresh token and reports whether this call did it.
func (d *refreshTokenDAO) RevokeByToken(ctx context.Context, token string) (bool, error) {
	result := d.getDB().WithContext(ctx).
		Model(&entity.RefreshToken{}).
		Where("token = ? AND revoked = ?", token, false).
		Update("revoked", true)
	return result.RowsAffected > 0, result.Error
}

// RevokeBySessionID revokes every refresh token of a session.
func (d *refreshTokenDAO) RevokeBySessionID(ctx context.Context, sessionID string) error {
	return d.getDB().WithContext(ctx).
		Model(&entity.RefreshToken{}).
		Where("session_id = ?", sessionID).
		Update("revoked", true).Error
}

// IsSessionActive reports whether the session has a token that is not revoked and not expired.
func (d *refreshTokenDAO) IsSessionActive(ctx context.Context, sessionID string) (bool, error) {
	var ids []uint
	err := d.getDB().WithContext(ctx).
		Model(&entity.RefreshToken{}).
		Where("session_id = ? AND revoked = ? AND expires_at > ?", sessionID, false, time.Now()).
		Limit(1).
		Pluck("id", &ids).Error
	return len(ids) > 0, err
}

// RevokeAllByUserID revokes all refresh tokens for a specific user.
func (d *refreshTokenDAO) RevokeAllByUserID(ctx context.Context, userID uint) error {
	return d.getDB().WithContext(ctx).
		Model(&entity.RefreshToken{}).
		Where("user_id = ?", userID).
		Update("revoked", true).Error
}

// expired selects the tokens that expired before the given time. Unscoped: deleting really
// removes the rows, also those that are only marked as deleted.
func (d *refreshTokenDAO) expired(ctx context.Context, before time.Time) *gorm.DB {
	return d.getDB().WithContext(ctx).Unscoped().Model(&entity.RefreshToken{}).Where("expires_at < ?", before)
}

// DeleteExpired removes the tokens that expired before the given time.
func (d *refreshTokenDAO) DeleteExpired(ctx context.Context, before time.Time) (int64, error) {
	result := d.expired(ctx, before).Delete(&entity.RefreshToken{})
	return result.RowsAffected, result.Error
}

// CountExpired returns how many tokens DeleteExpired would remove.
func (d *refreshTokenDAO) CountExpired(ctx context.Context, before time.Time) (int64, error) {
	var count int64
	err := d.expired(ctx, before).Count(&count).Error
	return count, err
}

// FindAll retrieves refresh tokens with pagination, ordered by created_at descending.
func (d *refreshTokenDAO) FindAll(ctx context.Context, page, size int) ([]*entity.RefreshToken, int64, error) {
	var tokens []*entity.RefreshToken
	var total int64
	offset := (page - 1) * size

	if err := d.getDB().WithContext(ctx).Model(&entity.RefreshToken{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := d.getDB().WithContext(ctx).
		Preload("User").
		Offset(offset).
		Limit(size).
		Order("created_at DESC").
		Find(&tokens).Error

	return tokens, total, err
}
