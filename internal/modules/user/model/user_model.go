package model

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// UserModel represents a user profile in the database.
type UserModel struct {
	ID        uint64         `gorm:"primarykey" json:"id"`
	Name      string         `json:"name"`
	Email     string         `gorm:"uniqueIndex;not null" json:"email"`
	Password  string         `gorm:"not null" json:"-"`
	AvatarURL string         `json:"avatar_url"`
	Stats     datatypes.JSON `json:"stats"`  // Stores JSON: { total_reports, verified_reports, etc. }
	Badges    datatypes.JSON `json:"badges"` // Stores JSON array of badges
	IsVerified bool           `gorm:"default:false" json:"is_verified"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// TableName returns the table name for the user model.
func (*UserModel) TableName() string {
	return "users"
}

// BeforeCreate is a GORM hook that hashes the password.
func (u *UserModel) BeforeCreate(tx *gorm.DB) (err error) {
	if u.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		u.Password = string(hashedPassword)
	}
	return nil
}

// CheckPassword compares the hashed password with the plain text password.
func (u *UserModel) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	return err == nil
}
