package config

import (
	"log"

	hotspot "github.com/AquaGaurdBackend/internal/modules/hotspot/model"
	report "github.com/AquaGaurdBackend/internal/modules/report/model"
	user "github.com/AquaGaurdBackend/internal/modules/user/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// SetupTestDB initializes an in-memory SQLite database for testing.
func SetupTestDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to test database:", err)
	}

	// AutoMigrate all models
	err = DB.AutoMigrate(
		&user.UserModel{},
		&user.RefreshTokenModel{},
		&report.WaterReportModel{},
		&report.CommentModel{},
		&hotspot.HotspotModel{},
	)
	if err != nil {
		log.Fatal("Failed to run test auto-migrations:", err)
	}
}
