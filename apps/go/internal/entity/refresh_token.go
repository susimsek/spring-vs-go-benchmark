package entity

import (
	"time"

	"github.com/google/uuid"
)

// RefreshToken stores only a token digest, never the bearer secret.
type RefreshToken struct {
	TokenHash string    `gorm:"column:token_hash;primaryKey"`
	UserID    uuid.UUID `gorm:"column:user_id;type:uuid"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime:false"`
	ExpiresAt time.Time `gorm:"column:expires_at"`
}

func (RefreshToken) TableName() string { return "refresh_token" }
