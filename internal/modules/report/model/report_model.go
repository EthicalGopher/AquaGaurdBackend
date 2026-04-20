package model

import (
	"time"

	"gorm.io/datatypes"
)

// WaterReportModel represents a water quality report in the database.
type WaterReportModel struct {
	ID           uint64         `gorm:"primarykey" json:"id"`
	AuthorID     uint64         `gorm:"index" json:"author_id"`
	AuthorName   string         `json:"author_name"`
	Title        string         `json:"title"`
	Description  string         `json:"description"`
	Location     datatypes.JSON `json:"location"`     // Stores JSON: { address, latitude, longitude }
	Metrics      datatypes.JSON `json:"metrics"`      // Stores JSON: { ph, turbidity, tds, etc. }
	Category     string         `json:"category"`
	ImpactLevel  string         `json:"impact_level"` // Values: ["Low", "Medium", "High", "Critical"]
	Status       string         `json:"status"`       // Values: ["Verified", "In Progress", "Action Taken", "Resolved"]
	Media        datatypes.JSON `json:"media"`        // Stores JSON array of media: [ { uri, type } ]
	SupportCount int64          `gorm:"default:0" json:"support_count"`
	CommentCount int64          `gorm:"default:0" json:"comment_count"`
	IsVerified   bool           `gorm:"default:false" json:"is_verified"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

// TableName returns the table name for the water report model.
func (*WaterReportModel) TableName() string {
	return "water_reports"
}
