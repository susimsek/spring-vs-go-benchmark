package repository

import (
	"context"
	"errors"

	"github.com/susimsek/todo-api/internal/entity"
	"gorm.io/gorm"
)

func (s *Postgres) UserByUsername(ctx context.Context, username string) (entity.User, error) {
	var user entity.User
	err := s.db.WithContext(ctx).
		Select("id", "password_hash").
		Preload("Authorities").
		Where(&entity.User{Username: username}, "username").
		First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.User{}, entity.ErrNotFound
	}
	return user, err
}

func (s *Postgres) ListUsers(ctx context.Context, page, size int64) ([]entity.User, int64, error) {
	users := make([]entity.User, 0)
	query := s.db.WithContext(ctx).Model(&entity.User{})
	if err := query.Select("id", "username").Order("id ASC").Limit(int(size)).Offset(int(page * size)).Find(&users).Error; err != nil {
		return nil, 0, err
	}
	if total, inferred := inferPageTotal(page, size, len(users)); inferred {
		return users, total, nil
	}
	var total int64
	if err := s.db.WithContext(ctx).Model(&entity.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	return users, total, nil
}
