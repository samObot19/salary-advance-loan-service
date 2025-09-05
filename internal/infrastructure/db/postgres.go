package db

import (
	"os"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"github.com/joho/godotenv"
	"github.com/samObot19/salary-advance-loan-service/internal/domain"
)

// NewPostgresDBFromEnv initializes a GORM DB connection using DATABASE_URL from environment variables.
func NewPostgresDBFromEnv() (*gorm.DB, error) {
	// Load .env file if present
	_ = godotenv.Load()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, ErrMissingDatabaseURL
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{PrepareStmt: false,})
	if err != nil {
		return nil, err
	}
	return db, nil
}

// ErrMissingDatabaseURL is returned when DATABASE_URL is not set.
var ErrMissingDatabaseURL = gorm.ErrInvalidDB

// MigrateDB runs GORM automigration for all models.
func MigrateDB() error {
	db, err := NewPostgresDBFromEnv()
	if err != nil {
		return err
	}
	return db.AutoMigrate(&domain.Customer{}, &domain.Transaction{}, &domain.Rating{}, &domain.User{}, &domain.Batch{}, &domain.ValidationResult{})
}
