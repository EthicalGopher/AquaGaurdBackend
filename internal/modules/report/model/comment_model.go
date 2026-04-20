package model

import "time"

// CommentModel represents a comment on a report.
type CommentModel struct {
	ID           uint64    `gorm:"primarykey" json:"id"`
	ReportID     uint64    `gorm:"index" json:"report_id"`
	AuthorID     uint64    `gorm:"index" json:"author_id"`
	AuthorName   string    `json:"author_name"`
	AuthorAvatar string    `json:"author_avatar"`
	Text         string    `json:"text"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TableName returns the table name for the comment model.
func (*CommentModel) TableName() string {
	return "comments"
}
