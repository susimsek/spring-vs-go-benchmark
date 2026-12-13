package entity

import (
	"time"

	"github.com/susimsek/todo-api/internal/audit"
	"gorm.io/gorm"
)

type Auditable struct {
	CreatedAt time.Time `gorm:"column:created_at;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null"`
	CreatedBy string    `gorm:"column:created_by;size:64;not null;<-:create"`
	UpdatedBy string    `gorm:"column:updated_by;size:64;not null"`
}

func (a *Auditable) BeforeCreate(tx *gorm.DB) error {
	actor := audit.Actor(tx.Statement.Context)
	a.CreatedBy = actor
	a.UpdatedBy = actor
	return nil
}

func (a *Auditable) BeforeUpdate(tx *gorm.DB) error {
	tx.Statement.SetColumn("UpdatedBy", audit.Actor(tx.Statement.Context))
	return nil
}
