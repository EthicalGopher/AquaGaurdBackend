package model

import "time"

// CommentModel represents a comment on a report.
type CommentModel struct {
	ID           uint64    `gorm:"primarykey"`
	ReportID     uint64    `gorm:"index"`
	AuthorName   string
	AuthorAvatar string
	Text         string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// TableName returns the table name for the comment model.
func (*CommentModel) TableName() string {
	return "comments"
}
