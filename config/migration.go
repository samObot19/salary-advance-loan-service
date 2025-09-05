package config

import (
    "log"
    "github.com/samObot19/salary-advance-loan-service/internal/infrastructure/db"
)


func InitMigration() {
    if err := db.MigrateDB(); err != nil {
        log.Fatalf("Database migration failed: %v", err)
    }
}
