package model

import (
	"time"
)

// RefreshTokenModel represents a refresh token stored in the database.
type RefreshTokenModel struct {
	ID        uint64    `gorm:"primarykey" json:"id"`
	UserID    uint64    `gorm:"index" json:"user_id"`
	Token     string    `gorm:"uniqueIndex;not null" json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName returns the table name for the refresh token model.
func (*RefreshTokenModel) TableName() string {
	return "refresh_tokens"
}
