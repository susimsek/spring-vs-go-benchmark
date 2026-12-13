package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/susimsek/todo-api/internal/entity"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (s *Postgres) ListTodos(ctx context.Context, userID uuid.UUID, page, size int64, completed *bool) ([]entity.Todo, int64, error) {
	query := s.db.WithContext(ctx).
		Model(&entity.Todo{}).
		Where("user_id = ?", userID)
	if completed != nil {
		query = query.Where("completed = ?", *completed)
	}
	query = query.Session(&gorm.Session{})

	items := make([]entity.Todo, 0)
	err := query.
		Select("id", "user_id", "title", "completed", "created_at", "updated_at").
		Clauses(clause.OrderBy{Columns: []clause.OrderByColumn{
			{Column: clause.Column{Name: "created_at"}, Desc: true},
			{Column: clause.Column{Name: "id"}, Desc: true},
		}}).
		Limit(int(size)).
		Offset(int(page * size)).
		Find(&items).Error
	if err != nil {
		return nil, 0, err
	}

	if total, inferred := inferPageTotal(page, size, len(items)); inferred {
		return items, total, nil
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func inferPageTotal(page, size int64, itemCount int) (int64, bool) {
	if int64(itemCount) < size && (page == 0 || itemCount > 0) {
		return page*size + int64(itemCount), true
	}
	return 0, false
}

func (s *Postgres) TodoByID(ctx context.Context, userID uuid.UUID, todoID int64) (entity.Todo, error) {
	var todo entity.Todo
	err := s.db.WithContext(ctx).
		Where(&entity.Todo{ID: todoID, UserID: userID}, "id", "user_id").
		First(&todo).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.Todo{}, entity.ErrNotFound
	}
	return todo, err
}

func (s *Postgres) CreateTodo(ctx context.Context, userID uuid.UUID, title string, completed bool) (entity.Todo, error) {
	todo := entity.Todo{UserID: userID, Title: title, Completed: completed}
	if err := s.db.WithContext(ctx).Create(&todo).Error; err != nil {
		return entity.Todo{}, err
	}
	return todo, nil
}

func (s *Postgres) PatchTodo(ctx context.Context, userID uuid.UUID, todoID int64, patchTitle *string, patchCompleted *bool) (entity.Todo, error) {
	var todo entity.Todo
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		ownedRow := entity.Todo{ID: todoID, UserID: userID}
		if err := tx.Where(&ownedRow, "id", "user_id").First(&todo).Error; err != nil {
			return err
		}

		columns := []string{"updated_by"}
		if patchTitle != nil {
			todo.Title = *patchTitle
			columns = append(columns, "title")
		}
		if patchCompleted != nil {
			todo.Completed = *patchCompleted
			columns = append(columns, "completed")
		}
		result := tx.Model(&todo).
			Where(&entity.Todo{UserID: userID}, "user_id").
			Select(columns).
			Updates(&todo)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return entity.ErrNotFound
		}
		return nil
	})
	if errors.Is(err, entity.ErrNotFound) || errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.Todo{}, entity.ErrNotFound
	}
	return todo, err
}

func (s *Postgres) DeleteTodo(ctx context.Context, userID uuid.UUID, todoID int64) error {
	result := s.db.WithContext(ctx).
		Where(&entity.Todo{ID: todoID, UserID: userID}, "id", "user_id").
		Delete(&entity.Todo{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return entity.ErrNotFound
	}
	return nil
}
