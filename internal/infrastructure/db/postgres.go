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
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		PrepareStmt: false,
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		return nil, err
	}
	
	// Get underlying sql.DB to configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	
	// Configure connection pool
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(0) // Connections don't expire
	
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
	
	// Close the connection after migration
	defer func() {
		if sqlDB, err := db.DB(); err == nil {
			sqlDB.Close()
		}
	}()
	
	return db.AutoMigrate(&domain.Customer{}, &domain.Transaction{}, &domain.Rating{}, &domain.User{}, &domain.Batch{}, &domain.ValidationResult{})
}
