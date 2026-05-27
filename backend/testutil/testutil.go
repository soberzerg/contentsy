package testutil

import (
	"fmt"
	"os"
	"testing"

	"contentsy/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// JWTSecret is defined in helpers.go

func envOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

// SetupTestDB connects to the contentsy_test database and migrates schemas.
func SetupTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	host := envOrDefault("TEST_DB_HOST", "172.18.0.2")
	port := envOrDefault("TEST_DB_PORT", "5432")
	user := envOrDefault("TEST_DB_USER", "me")
	password := envOrDefault("TEST_DB_PASSWORD", "password")
	dbName := envOrDefault("TEST_DB_NAME", "contentsy_test")
	sslMode := envOrDefault("TEST_DB_SSLMODE", "disable")

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbName, sslMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to connect to test database: %v", err)
	}

	err = db.AutoMigrate(
		&models.User{},
		&models.Post{},
		&models.Attachment{},
		&models.Platform{},
		&models.PlatformAccount{},
		&models.Publication{},
	)
	if err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	CleanDB(t, db)
	return db
}

// CleanDB truncates all tables in correct order (respecting FK constraints).
func CleanDB(t *testing.T, db *gorm.DB) {
	t.Helper()
	// Disable FK checks temporarily
	db.Exec("SET CONSTRAINTS ALL DEFERRED")
	tables := []string{
		"publications",
		"attachments",
		"platform_accounts",
		"platforms",
		"posts",
		"users",
	}
	for _, table := range tables {
		db.Exec("DELETE FROM " + table)
	}
}