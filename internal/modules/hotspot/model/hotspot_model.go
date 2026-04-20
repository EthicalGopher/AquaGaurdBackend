package model

import "time"

// HotspotModel represents a community hotspot in the database.
type HotspotModel struct {
	ID                uint64    `gorm:"primarykey" json:"id"`
	Title             string    `json:"title"`
	LocationName      string    `json:"location_name"`
	ImageURL          string    `json:"image_url"`
	WaterQualityIndex string    `json:"water_quality_index"`
	StatusColorCode   string    `json:"status_color_code"`
	Latitude          float64   `json:"latitude"`
	Longitude         float64   `json:"longitude"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// TableName returns the table name for the hotspot model.
func (*HotspotModel) TableName() string {
	return "hotspots"
}
