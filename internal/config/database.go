package config

import (
	"fmt"
	"log"
	"os"

	hotspot "github.com/AquaGaurdBackend/internal/modules/hotspot/model"
	report "github.com/AquaGaurdBackend/internal/modules/report/model"
	user "github.com/AquaGaurdBackend/internal/modules/user/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

// InitDB initializes the database connection using SQLite and runs auto-migrations.
func InitDB() {
	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "aquagaurd.db"
	}

	var err error
	// Using SQLite for local development
	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	fmt.Printf("Database connection established (SQLite: %s).\n", dbPath)

	// AutoMigrate all models
	err = DB.AutoMigrate(
		&user.UserModel{},
		&user.RefreshTokenModel{},
		&report.WaterReportModel{},
		&report.CommentModel{},
		&hotspot.HotspotModel{},
	)
	if err != nil {
		log.Fatal("Failed to run auto-migrations:", err)
	}

	fmt.Println("Database migrations completed.")
}
