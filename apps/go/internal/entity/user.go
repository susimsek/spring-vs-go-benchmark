package entity

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID           uuid.UUID   `gorm:"column:id;type:uuid;primaryKey"`
	Username     string      `gorm:"column:username"`
	PasswordHash string      `gorm:"column:password_hash"`
	Authorities  []Authority `gorm:"many2many:app_user_authority;foreignKey:ID;joinForeignKey:UserID;references:Name;joinReferences:AuthorityName"`
	Auditable
}

func (User) TableName() string { return "app_user" }

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		id, err := uuid.NewRandom()
		if err != nil {
			return err
		}
		u.ID = id
	}
	return u.Auditable.BeforeCreate(tx)
}

type Authority struct {
	Name string `gorm:"column:name;primaryKey;size:50"`
}

func (Authority) TableName() string { return "authority" }
