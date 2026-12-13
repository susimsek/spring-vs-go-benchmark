package repository

import (
	"context"
	"errors"
	"time"

	"github.com/susimsek/todo-api/internal/entity"
	"gorm.io/gorm"
)

func (s *Postgres) CleanupRefreshTokens(ctx context.Context) error {
	return s.db.WithContext(ctx).Where("expires_at <= ?", time.Now().UTC()).Delete(&entity.RefreshToken{}).Error
}

func (s *Postgres) CreateRefreshToken(ctx context.Context, token entity.RefreshToken) error {
	return s.db.WithContext(ctx).Create(&token).Error
}

func (s *Postgres) RevokeRefreshToken(ctx context.Context, digest string) error {
	return s.db.WithContext(ctx).Where("token_hash = ?", digest).Delete(&entity.RefreshToken{}).Error
}

func (s *Postgres) RotateRefreshToken(ctx context.Context, oldHash, newHash string, ttl time.Duration) (entity.User, error) {
	var user entity.User
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var token entity.RefreshToken
		if err := tx.Where("token_hash = ? AND expires_at > ?", oldHash, time.Now().UTC()).First(&token).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return entity.ErrInvalidRefreshToken
			}
			return err
		}
		if err := tx.Preload("Authorities").First(&user, "id = ?", token.UserID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return entity.ErrInvalidRefreshToken
			}
			return err
		}
		now := time.Now().UTC()
		result := tx.Model(&entity.RefreshToken{}).Where("token_hash = ? AND expires_at > ?", oldHash, now).
			Updates(map[string]any{"token_hash": newHash, "created_at": now, "expires_at": now.Add(ttl)})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return entity.ErrInvalidRefreshToken
		}
		return nil
	})
	return user, err
}
