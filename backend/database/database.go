package database

import (
	"fmt"
	"log"

	"contentsy/config"
	"contentsy/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// SetDB sets the global database.DB for use by middleware and other packages.
func SetDB(db *gorm.DB) {
	DB = db
}

func Connect(cfg *config.Config) error {
	var err error
	DB, err = gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("Connected to database")

	err = DB.AutoMigrate(
		&models.User{},
		&models.Post{},
		&models.Attachment{},
		&models.Publication{},
		&models.Platform{},
		&models.PlatformAccount{},
	)
	if err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	// Seed default platforms
	seedPlatforms()

	log.Println("Database migrated")
	return nil
}

func seedPlatforms() {
	platforms := []models.Platform{
		{Code: "facebook", Name: "Facebook", IconURL: "", Color: "#1877F2"},
		{Code: "instagram", Name: "Instagram", IconURL: "", Color: "#E4405F"},
		{Code: "twitter", Name: "Twitter/X", IconURL: "", Color: "#000000"},
		{Code: "linkedin", Name: "LinkedIn", IconURL: "", Color: "#0A66C2"},
		{Code: "youtube", Name: "YouTube", IconURL: "", Color: "#FF0000"},
		{Code: "tiktok", Name: "TikTok", IconURL: "", Color: "#000000"},
		{Code: "wordpress", Name: "WordPress", IconURL: "", Color: "#21759B"},
		{Code: "telegram", Name: "Telegram", IconURL: "", Color: "#26A5E4"},
	}

	for _, p := range platforms {
		DB.FirstOrCreate(&p, models.Platform{Code: p.Code})
	}
}