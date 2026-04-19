package model

import (
	"time"

	"gorm.io/datatypes"
)

// UserModel represents a user profile in the database.
type UserModel struct {
	ID        uint64         `gorm:"primarykey"`
	Name      string
	Email     string         `gorm:"uniqueIndex"`
	AvatarURL string
	Stats     datatypes.JSON // Stores JSON: { total_reports, verified_reports, etc. }
	Badges    datatypes.JSON // Stores JSON array of badges
	CreatedAt time.Time
	UpdatedAt time.Time
}

// TableName returns the table name for the user model.
func (*UserModel) TableName() string {
	return "users"
}
