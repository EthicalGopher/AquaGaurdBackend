package model

import (
	"time"

	"gorm.io/datatypes"
)

// WaterReportModel represents a water quality report in the database.
type WaterReportModel struct {
	ID           uint64         `gorm:"primarykey"`
	AuthorID     uint64         `gorm:"index"`
	AuthorName   string
	Title        string
	Description  string
	Location     datatypes.JSON // Stores JSON: { address, latitude, longitude }
	Metrics      datatypes.JSON // Stores JSON: { ph, turbidity, tds, etc. }
	Category     string
	ImpactLevel  string         // Values: ["Low", "Medium", "High", "Critical"]
	Status       string         // Values: ["Verified", "In Progress", "Action Taken", "Resolved"]
	Media        datatypes.JSON // Stores JSON array of media: [ { uri, type } ]
	SupportCount int64          `gorm:"default:0"`
	CommentCount int64          `gorm:"default:0"`
	IsVerified   bool           `gorm:"default:false"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// TableName returns the table name for the water report model.
func (*WaterReportModel) TableName() string {
	return "water_reports"
}
