package model

import "time"

// HotspotModel represents a community hotspot in the database.
type HotspotModel struct {
	ID                uint64    `gorm:"primarykey"`
	Title             string
	LocationName      string
	ImageURL          string
	WaterQualityIndex string
	StatusColorCode   string
	Latitude          float64
	Longitude         float64
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// TableName returns the table name for the hotspot model.
func (*HotspotModel) TableName() string {
	return "hotspots"
}
