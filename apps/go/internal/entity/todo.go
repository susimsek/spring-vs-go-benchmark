package entity

import "github.com/google/uuid"

type Todo struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement;default:nextval('public.todo_id_seq'::regclass)"`
	UserID    uuid.UUID `gorm:"column:user_id;type:uuid;not null"`
	Title     string    `gorm:"column:title;not null"`
	Completed bool      `gorm:"column:completed;not null"`
	Auditable
}

func (Todo) TableName() string { return "todo" }
