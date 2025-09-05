package main

import (
	"context"
	"time"

	"github.com/samObot19/salary-advance-loan-service/internal/infrastructure/logger"
)

func main() {
	// Initialize logger with custom configuration
	logger.InitLoggerWithConfig(&logger.LogConfig{
		Level:      logger.DebugLevel,
		Format:     "json",
		Output:     "stdout",
		FilePath:   "logs/example.log",
		MaxSize:    50,
		MaxBackups: 3,
		MaxAge:     7,
		Compress:   true,
		Caller:     true,
		Pretty:     true, // Pretty print for development
	})

	// Basic logging
	logger.Log.Info("Application started")
	logger.Log.Debug("Debug information")
	logger.Log.Warn("Warning message")
	logger.Log.Error("Error message")

	// Structured logging with fields
	logger.Log.WithFields(logger.Log.Fields{
		"user_id":    "12345",
		"action":     "create_customer",
		"component":  "customer_handler",
		"duration":   time.Millisecond * 150,
	}).Info("Customer created successfully")

	// Logging with context
	ctx := context.WithValue(context.Background(), logger.RequestIDKey, "req-123")
	ctx = context.WithValue(ctx, logger.UserIDKey, "user-456")
	ctx = context.WithValue(ctx, logger.UsernameKey, "admin")
	ctx = context.WithValue(ctx, logger.RoleKey, "admin")

	logger.Log.WithContext(ctx).Info("Processing request with context")

	// Convenience functions for common patterns
	logger.LogRequest("POST", "/api/customers", 201, time.Millisecond*200, "user-123")
	logger.LogError(nil, "Database connection failed", logger.Log.Fields{
		"database": "postgres",
		"host":     "localhost:5432",
	})
	logger.LogSecurity("failed_login", "user-123", logger.Log.Fields{
		"ip_address": "192.168.1.100",
		"attempts":   5,
	})
	logger.LogBusiness("customer_created", "customer", "cust-789", logger.Log.Fields{
		"account_number": "1234567890123",
		"balance":        1000.50,
	})
	logger.LogPerformance("database_query", time.Millisecond*50, logger.Log.Fields{
		"table":        "customers",
		"rows_returned": 25,
	})
	logger.LogDatabase("SELECT", "customers", time.Millisecond*30, 25)
	logger.LogValidation("customer", "cust-123", true, []string{})
	logger.LogBatchProcessing("batch-456", 1, 100, 95, 5, time.Second*2)
	logger.LogAuthentication("login", "admin", true, "192.168.1.100")
	logger.LogRateLimit("192.168.1.100", "/login", 6, 5)

	// Dynamic log level changes
	logger.SetLevel(logger.WarnLevel)
	logger.Log.Info("This won't be logged") // Won't be logged because level is WARN
	logger.Log.Warn("This will be logged")  // Will be logged

	// Check if level is enabled
	if logger.IsLevelEnabled(logger.DebugLevel) {
		logger.Log.Debug("Debug level is enabled")
	} else {
		logger.Log.Info("Debug level is disabled")
	}

	// Get current log level
	currentLevel := logger.GetLevel()
	logger.Log.WithField("current_level", currentLevel).Info("Current log level")

	// Example of logging in different scenarios
	logger.Log.WithFields(logger.Log.Fields{
		"component": "batch_processor",
		"batch_id":  "batch-789",
		"status":    "processing",
		"records":   1000,
	}).Info("Starting batch processing")

	// Simulate processing
	time.Sleep(time.Millisecond * 100)

	logger.Log.WithFields(logger.Log.Fields{
		"component": "batch_processor",
		"batch_id":  "batch-789",
		"status":    "completed",
		"duration":  time.Millisecond * 100,
		"success":   true,
	}).Info("Batch processing completed")

	// Error logging with stack trace
	logger.Log.WithError(nil).WithFields(logger.Log.Fields{
		"component": "payment_processor",
		"payment_id": "pay-123",
		"amount":     500.00,
	}).Error("Payment processing failed")

	// Performance logging
	start := time.Now()
	// Simulate some work
	time.Sleep(time.Millisecond * 75)
	duration := time.Since(start)

	logger.LogPerformance("customer_validation", duration, logger.Log.Fields{
		"customer_id": "cust-456",
		"validations": 5,
		"success":     true,
	})

	logger.Log.Info("Logger example completed")
}
